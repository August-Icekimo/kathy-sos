package library

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func configure(t *testing.T, dir string, sources ...Source) {
	t.Helper()
	data, err := json.Marshal(config{Sources: sources})
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(dir, "sources.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
}

func generate(t *testing.T, path string, args ...string) {
	t.Helper()
	cmd := exec.Command("ffmpeg", append(append([]string{"-v", "error", "-nostdin", "-f", "lavfi", "-i", "sine=frequency=401:duration=0.25"}, args...), path)...)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(b))
	}
}

func TestMultiSource(t *testing.T) {
	a, b, dir := t.TempDir(), t.TempDir(), t.TempDir()
	for _, root := range []string{a, b} {
		if err := os.Mkdir(filepath.Join(root, "nested"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	generate(t, filepath.Join(a, "nested", "test.MP3"), "-metadata", "title=Tone", "-metadata", "artist=Generator", "-metadata", "album=Demo")
	generate(t, filepath.Join(b, "pair.mp4"), "-map", "0:a", "-map", "0:a", "-c:a", "aac")
	generate(t, filepath.Join(b, "nested", "ignored.flac"))
	if err := os.Symlink(filepath.Join(b, "pair.mp4"), filepath.Join(a, "link.mp4")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(a, "broken.mp3"), []byte("invalid"), 0400); err != nil {
		t.Fatal(err)
	}
	no := false
	configure(t, dir, Source{ID: "first", Path: a}, Source{ID: "second", Path: b, Recursive: &no})
	ctx := t.Context()
	c, err := Refresh(ctx, dir, Options{})
	if err != nil || c.Ready != 2 || c.Skipped != 1 || c.Probed != 3 {
		t.Fatal(c, err)
	}
	info, err := os.Stat(filepath.Join(dir, "library.sqlite"))
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatal(info, err)
	}
	db, err := openStore(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	expect(t, db, "PRAGMA journal_mode", "wal")
	expect(t, db, "PRAGMA integrity_check", "ok")
	expect(t, db, "SELECT count(*) FROM available_files", 2)
	expect(t, db, "SELECT count(*) FROM audio_streams", 3)
	expect(t, db, "SELECT count(*) FROM audio_streams WHERE stream_index=1 AND codec='aac'", 1)
	expect(t, db, "SELECT path FROM available_files WHERE source='first' AND title='Tone' AND artist='Generator' AND album='Demo' AND duration<>''", "nested/test.MP3")
	expect(t, db, "SELECT count(*) FROM audio_streams WHERE codec='mp3'", 1)
	c, err = Refresh(ctx, dir, Options{})
	if err != nil || c.Probed != 0 || c.Reused != 3 || c.Skipped != 1 {
		t.Fatal(c, err)
	}
	// Preserve cached metadata through a missing directory and an empty mount.
	offline := filepath.Join(t.TempDir(), "unavailable")
	configure(t, dir, Source{ID: "first", Path: a}, Source{ID: "second", Path: offline})
	for i := 0; i < 2; i++ {
		if i == 1 {
			if err := os.Mkdir(offline, 0700); err != nil {
				t.Fatal(err)
			}
		}
		c, err = Refresh(ctx, dir, Options{})
		if err == nil || c.Offline != 1 || c.Ready != 1 {
			t.Fatal(c, err)
		}
		expect(t, db, "SELECT count(*) FROM available_files", 1)
		expect(t, db, "SELECT count(*) FROM audio_streams", 3)
		expect(t, db, "SELECT status FROM sources WHERE id='second'", "offline")
	}
	configure(t, dir, Source{ID: "first", Path: a}, Source{ID: "second", Path: b, Recursive: &no})
	c, err = Refresh(ctx, dir, Options{})
	if err != nil || c.Ready != 2 || c.Probed != 0 {
		t.Fatal(c, err)
	}
	expect(t, db, "SELECT count(*) FROM available_files", 2)
	configure(t, dir, Source{ID: "first", Path: a})
	if _, err = Refresh(ctx, dir, Options{}); err != nil {
		t.Fatal(err)
	}
	expect(t, db, "SELECT status FROM sources WHERE id='second'", "removed")
	expect(t, db, "SELECT count(*) FROM available_files", 1)
}

func expect[T comparable](t *testing.T, db *sql.DB, query string, want T) {
	t.Helper()
	var got T
	if err := db.QueryRow(query).Scan(&got); err != nil || got != want {
		t.Fatalf("%s: got %v, want %v (%v)", query, got, want, err)
	}
}

func TestIncremental(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	ctx := t.Context()
	configure(t, dir, Source{ID: "main", Path: root})
	path := filepath.Join(root, "one.mp3")
	generate(t, path)
	run := func(force bool, probed, reused, missing int) {
		t.Helper()
		c, err := Refresh(ctx, dir, Options{Force: force})
		if err != nil || c.Probed != probed || c.Reused != reused || c.Missing != missing {
			t.Fatal(c, err)
		}
	}
	run(false, 1, 0, 0)
	run(false, 0, 1, 0)
	generate(t, filepath.Join(root, "two.mp3"))
	run(false, 1, 1, 0)
	later := time.Now().Add(time.Hour)
	if err := os.Chtimes(path, later, later); err != nil {
		t.Fatal(err)
	}
	run(false, 1, 1, 0)
	run(true, 2, 0, 0)
	if err := os.Rename(path, filepath.Join(root, "renamed.mp3")); err != nil {
		t.Fatal(err)
	}
	run(false, 1, 1, 1)
	db, err := openStore(ctx, dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	expect(t, db, "SELECT state FROM files WHERE path='one.mp3'", "missing")
	expect(t, db, "SELECT count(*) FROM available_files", 2)
	// A failed update cannot discard the previously committed streams.
	bad := change{path: "two.mp3", fingerprint: fingerprint{state: "ready"}, Metadata: Metadata{Streams: []Audio{{Index: 0}, {Index: 0}}}}
	if err = save(ctx, db, Source{ID: "main", Path: root}, []change{bad}, nil); err == nil {
		t.Fatal("expected rollback")
	}
	expect(t, db, "SELECT count(*) FROM audio_streams WHERE codec='mp3'", 3)
}

func TestInterruptedUpdate(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	configure(t, dir, Source{ID: "main", Path: root})
	path := filepath.Join(root, "song.mp3")
	generate(t, path)
	generate(t, filepath.Join(root, "other.mp3"))
	if _, err := Refresh(t.Context(), dir, Options{}); err != nil {
		t.Fatal(err)
	}
	db, err := openStore(t.Context(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err = os.WriteFile(path, []byte("interrupted"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Refresh(t.Context(), dir, Options{}); err == nil {
		t.Fatal("incomplete source accepted")
	}
	expect(t, db, "SELECT count(*) FROM audio_streams", 2)
	expect(t, db, "SELECT status FROM sources", "offline")
	// The source can recover at the same path and keep the existing track IDs.
	generate(t, path, "-y", "-metadata", "title=Restored")
	result, err := Refresh(t.Context(), dir, Options{})
	if err != nil || result.Probed != 1 || result.Reused != 1 {
		t.Fatal(result, err)
	}
	expect(t, db, "SELECT count(*) FROM available_files", 2)
	expect(t, db, "SELECT title FROM available_files WHERE path='song.mp3'", "Restored")
}

func TestConfig(t *testing.T) {
	dir, root := t.TempDir(), t.TempDir()
	if c, err := Refresh(t.Context(), dir, Options{}); c != nil || err != nil {
		t.Fatal(c, err)
	}
	for _, sources := range [][]Source{
		{}, {{ID: "music", Path: "relative"}}, {{ID: "", Path: root}},
		{{ID: "a", Path: root}, {ID: "b", Path: root}},
		{{ID: "a", Path: root}, {ID: "a", Path: dir}},
	} {
		configure(t, dir, sources...)
		if _, err := load(dir); err == nil {
			t.Fatal("accepted invalid sources")
		}
	}
	configure(t, dir, Source{ID: "music", Path: root})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Refresh(ctx, dir, Options{}); err == nil {
		t.Fatal("ignored cancellation")
	}
}
