package library

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
)

type Source struct {
	ID        string `json:"id"`
	Path      string `json:"path"`
	Recursive *bool  `json:"recursive,omitempty"` // omitted means recursive
}

type config struct {
	Sources []Source `json:"sources"`
}

// Keep NAS paths in the configuration, not the catalog.
func (s Source) key() []byte {
	sum := sha256.Sum256([]byte(s.Path))
	return sum[:]
}

type Stats struct {
	Ready, Probed, Reused, Missing, Skipped, Offline int
}

type change struct {
	path string
	fingerprint
	Metadata
}

func overlaps(a, b string) bool {
	return strings.HasPrefix(a+"/", b+"/") || strings.HasPrefix(b+"/", a+"/")
}

func load(dir string) ([]Source, error) {
	file, err := os.Open(filepath.Join(dir, "sources.json"))
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var cfg config
	dec := json.NewDecoder(file)
	dec.DisallowUnknownFields()
	if dec.Decode(&cfg) != nil || dec.Decode(new(any)) != io.EOF || len(cfg.Sources) == 0 {
		return nil, errors.New("invalid sources.json")
	}
	ids := map[string]bool{}
	local, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	local, err = filepath.EvalSymlinks(local)
	if err != nil {
		return nil, err
	}
	for i, s := range cfg.Sources {
		if strings.TrimSpace(s.ID) == "" || ids[s.ID] || !filepath.IsAbs(s.Path) {
			return nil, fmt.Errorf("invalid or duplicate source %d", i+1)
		}
		root := filepath.Clean(s.Path)
		if root == "/" || overlaps(root, local) {
			return nil, fmt.Errorf("unavailable or duplicate source %d", i+1)
		}
		for _, earlier := range cfg.Sources[:i] {
			if overlaps(root, earlier.Path) {
				return nil, fmt.Errorf("overlapping sources at %d", i+1)
			}
		}
		cfg.Sources[i].Path = root
		ids[s.ID] = true
	}
	return cfg.Sources, nil
}

func scan(ctx context.Context, db *sql.DB, bin string, s Source, force bool, progress func(), probeSlot chan struct{}) (Stats, error) {
	var stats Stats
	resolved, err := filepath.EvalSymlinks(s.Path)
	if err != nil || resolved != s.Path {
		return stats, errors.New("source unavailable or noncanonical")
	}
	old, err := previous(ctx, db, s)
	if err != nil {
		return stats, err
	}
	root, err := os.OpenRoot(s.Path)
	if err != nil {
		return stats, err
	}
	defer root.Close()
	original, err := root.Stat(".")
	if err != nil {
		return stats, err
	}
	var changes []change
	err = fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		progress()
		if d.IsDir() {
			if path != "." && s.Recursive != nil && !*s.Recursive {
				return fs.SkipDir
			}
			return nil
		}
		format := demuxer(filepath.Ext(path))
		if format == "" || !d.Type().IsRegular() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		prior, found := old[path]
		delete(old, path)
		if !force && found && prior.size == info.Size() && prior.mtime == info.ModTime().UnixNano() {
			stats.Reused++
			if prior.state == "ready" {
				stats.Ready++
			} else {
				stats.Skipped++
			}
			return nil
		}
		f, err := root.Open(path)
		if err != nil {
			return err
		}
		select {
		case probeSlot <- struct{}{}:
		case <-ctx.Done():
			f.Close()
			return ctx.Err()
		}
		// A stalled NFS read may outlive cancellation. Do not strand other
		// sources behind a cancelled worker while waiting for the kernel.
		release := sync.OnceFunc(func() { <-probeSlot })
		stopRelease := context.AfterFunc(ctx, release)
		stats.Probed++
		meta, probeErr := probe(ctx, bin, f, format)
		stopRelease()
		release()
		after, err := f.Stat()
		f.Close()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil || !os.SameFile(info, after) || after.Size() != info.Size() || !after.ModTime().Equal(info.ModTime()) {
			return errors.New("file changed during probe")
		}
		var exit *exec.ExitError
		if probeErr != nil && (!errors.As(probeErr, &exit) || exit.ExitCode() != 1) {
			return probeErr
		}
		// A read failure during maintenance must not erase previously
		// playable metadata or turn it into a cached negative result.
		if probeErr != nil && prior.state == "ready" {
			return errors.New("previously indexed file unreadable")
		}
		item := change{path, fingerprint{info.Size(), info.ModTime().UnixNano(), "ready"}, meta}
		if probeErr != nil || len(meta.Streams) == 0 {
			item.state = "skipped"
			stats.Skipped++
		} else {
			stats.Ready++
		}
		changes = append(changes, item)
		return nil
	})
	if err != nil {
		return stats, err
	}
	if stats.Ready == 0 {
		return stats, errors.New("empty or unavailable source")
	}
	// Do not publish a walk that crossed a mount replacement.
	current, err := os.Stat(s.Path)
	if err != nil || !os.SameFile(original, current) {
		return stats, errors.New("source changed during scan")
	}
	stats.Missing = len(old)
	return stats, save(ctx, db, s, changes, old)
}

// Refresh serializes scanners, without keeping a SQLite write transaction
// open while waiting on the NAS or FFprobe.
func Refresh(ctx context.Context, dir string, opts Options) (*Stats, error) {
	sources, err := load(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	lock, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return nil, err
	}
	bin, err := exec.LookPath("ffprobe")
	if err != nil {
		return nil, errors.New("ffprobe unavailable")
	}
	db, err := openStore(ctx, dir)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	ids := make([]any, len(sources))
	for i, s := range sources {
		ids[i] = s.ID
	}
	marks := strings.Repeat("?,", len(ids)-1) + "?"
	if _, err = db.ExecContext(ctx, "UPDATE sources SET status='removed' WHERE status!='removed' AND id NOT IN ("+marks+")", ids...); err != nil {
		return nil, err
	}
	type outcome struct {
		stats Stats
		err   error
	}
	probeSlot := make(chan struct{}, 1)
	results := make(chan outcome, len(sources))
	for i, source := range sources {
		go func() {
			var stats Stats
			attempt := func(job context.Context, progress func()) error {
				var err error
				stats, err = scan(job, db, bin, source, opts.Force, progress, probeSlot)
				return err
			}
			offline := func() error {
				_, err := db.ExecContext(ctx, `INSERT INTO sources(id,root_key,status) VALUES(?,?,'offline')
     ON CONFLICT(id) DO UPDATE SET status='offline'`, source.ID, source.key())
				if opts.Retry {
					log.Printf("Music source %d unavailable. Keeping previous index.", i+1)
				}
				return err
			}
			err := monitor(ctx, opts.Retry, attempt, offline)
			if err != nil {
				results <- outcome{Stats{Offline: 1}, fmt.Errorf("refresh source %d: %w", i+1, err)}
				return
			}
			results <- outcome{stats, nil}
		}()
	}
	var total Stats
	var failures []error
	for range sources {
		result := <-results
		if result.err != nil {
			failures = append(failures, result.err)
		}
		stats := result.stats
		total.Ready += stats.Ready
		total.Probed += stats.Probed
		total.Reused += stats.Reused
		total.Missing += stats.Missing
		total.Skipped += stats.Skipped
		total.Offline += stats.Offline
	}
	return &total, errors.Join(failures...)
}
