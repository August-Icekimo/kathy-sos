package library

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"syscall"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS sources (
 id TEXT PRIMARY KEY NOT NULL,
 root_key BLOB NOT NULL,
 status TEXT NOT NULL CHECK (status IN ('online','offline','removed')),
 last_success INTEGER
);
CREATE TABLE IF NOT EXISTS files (
 id INTEGER PRIMARY KEY,
 source TEXT NOT NULL REFERENCES sources(id),
 path TEXT NOT NULL,
 size INTEGER NOT NULL,
 modified_ns INTEGER NOT NULL,
 state TEXT NOT NULL CHECK (state IN ('ready','missing','skipped')),
 title TEXT NOT NULL, artist TEXT NOT NULL, album TEXT NOT NULL, duration TEXT NOT NULL,
 UNIQUE(source,path)
);
CREATE INDEX IF NOT EXISTS by_title ON files(title COLLATE NOCASE) WHERE state='ready';
CREATE INDEX IF NOT EXISTS by_album ON files(artist,album,title) WHERE state='ready';
CREATE TABLE IF NOT EXISTS audio_streams (
 file_id INTEGER NOT NULL REFERENCES files(id) ON DELETE CASCADE,
 stream_index INTEGER NOT NULL,
 codec TEXT NOT NULL, sample_rate INTEGER NOT NULL, channels INTEGER NOT NULL,
 duration TEXT NOT NULL, title TEXT NOT NULL, artist TEXT NOT NULL, album TEXT NOT NULL,
 PRIMARY KEY(file_id,stream_index)
);
CREATE VIEW IF NOT EXISTS available_files AS
 SELECT f.* FROM files f JOIN sources s ON s.id=f.source
 WHERE s.status='online' AND f.state='ready';
PRAGMA user_version=1;`

func openStore(ctx context.Context, dir string) (*sql.DB, error) {
	path, err := filepath.Abs(filepath.Join(dir, "library.sqlite"))
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR|syscall.O_NOFOLLOW, 0600)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	f.Close()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("expected a private database file")
	}
	u := url.URL{Scheme: "file", Path: path}
	db, err := sql.Open("sqlite", u.String()+"?_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	var version int
	var mode string
	if err = db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err == nil && version > 1 {
		err = errors.New("unsupported library schema")
	}
	if err == nil {
		err = db.QueryRowContext(ctx, "PRAGMA journal_mode=WAL").Scan(&mode)
		if err == nil && mode != "wal" {
			err = errors.New("WAL unavailable")
		}
	}
	if err == nil && version == 0 {
		_, err = db.ExecContext(ctx, "BEGIN;"+schema+"COMMIT;")
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

type fingerprint struct {
	size, mtime int64
	state       string
}

func previous(ctx context.Context, db *sql.DB, s Source) (map[string]fingerprint, error) {
	rows, err := db.QueryContext(ctx, `SELECT path,size,modified_ns,state FROM files
 JOIN sources ON sources.id=files.source WHERE source=? AND root_key=? AND state!='missing'`, s.ID, s.key())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	old := make(map[string]fingerprint)
	for rows.Next() {
		var path string
		var value fingerprint
		if err := rows.Scan(&path, &value.size, &value.mtime, &value.state); err != nil {
			return nil, err
		}
		old[path] = value
	}
	return old, rows.Err()
}

func save(ctx context.Context, db *sql.DB, s Source, changes []change, missing map[string]fingerprint) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Reusing a source name for a different directory must not revive old rows.
	if _, err := tx.ExecContext(ctx, `UPDATE files SET state='missing' WHERE source=? AND
 EXISTS(SELECT 1 FROM sources WHERE id=? AND root_key<>?)`, s.ID, s.ID, s.key()); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO sources VALUES (?,?,'online',unixepoch())
 ON CONFLICT(id) DO UPDATE SET root_key=excluded.root_key,status='online',last_success=excluded.last_success`, s.ID, s.key()); err != nil {
		return err
	}
	for path := range missing {
		if _, err := tx.ExecContext(ctx, "UPDATE files SET state='missing' WHERE source=? AND path=?", s.ID, path); err != nil {
			return err
		}
	}
	for _, c := range changes {
		tags := c.Format.Tags
		var id int64
		err = tx.QueryRowContext(ctx, `INSERT INTO files(source,path,size,modified_ns,state,title,artist,album,duration)
 VALUES(?,?,?,?,?,?,?,?,?) ON CONFLICT(source,path) DO UPDATE SET
 size=excluded.size,modified_ns=excluded.modified_ns,state=excluded.state,title=excluded.title,
 artist=excluded.artist,album=excluded.album,duration=excluded.duration RETURNING id`,
			s.ID, c.path, c.size, c.mtime, c.state, tags.Title, tags.Artist, tags.Album, c.Format.Duration).Scan(&id)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM audio_streams WHERE file_id=?", id); err != nil {
			return err
		}
		for _, a := range c.Streams {
			if _, err := tx.ExecContext(ctx, `INSERT INTO audio_streams VALUES(?,?,?,?,?,?,?,?,?)`, id, a.Index, a.Codec, a.Rate, a.Channels, a.Duration, a.Tags.Title, a.Tags.Artist, a.Tags.Album); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}
