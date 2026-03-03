package memos

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"go.octolab.org/toolset/indexit/internal/terminal"
)

const database = "CloudRecordings.db"
const unfiled = ":unfiled"

type source struct {
	dir, library string
	demo         bool
	foldersOnly  bool
	id           string
}

func (s source) inspect(id string) bool { return !s.foldersOnly && (s.id == "" || id == s.id) }

func (s source) read(ctx context.Context) (library, error) {
	if s.demo {
		return sample(), nil
	}
	dir := s.dir
	if dir == "" {
		dir = s.library
		if dir == "" {
			if runtime.GOOS != "darwin" {
				return library{}, errors.New("reading the Voice Memos library requires macOS, use --source DIR or --demo")
			}
			home, err := os.UserHomeDir()
			if err != nil {
				return library{}, err
			}
			dir = filepath.Join(home, "Library/Group Containers/group.com.apple.VoiceMemos.shared/Recordings")
		}
	}
	path, err := filepath.Abs(dir)
	if err != nil {
		return library{}, err
	}
	path, err = filepath.EvalSymlinks(path)
	if err != nil {
		return library{}, err
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return library{}, fmt.Errorf("open Recordings (check access or use --source with a Finder export): %w", err)
	}
	l := library{root: root}
	if s.dir != "" {
		err = l.manual(ctx, s)
	} else {
		err = l.catalog(ctx, s)
	}
	if err != nil {
		root.Close()
		return library{}, err
	}
	return l, nil
}

// One SELECT sees one SQLite snapshot, including committed WAL frames.
// Require the known eviction marker. Never fall back to scanning the cache.
const query = `PRAGMA trusted_schema=OFF;
SELECT 0 AS kind, ZUUID AS id, ZENCRYPTEDNAME AS title, NULL AS folder,
NULL AS recorded, NULL AS duration, NULL AS path, ZRANK AS rank FROM ZFOLDER
UNION ALL
SELECT 1, r.ZUNIQUEID, coalesce(nullif(r.ZENCRYPTEDTITLE,''),r.ZCUSTOMLABEL),
CASE WHEN r.ZFOLDER IS NULL OR r.ZFOLDER=0 THEN ':unfiled' ELSE d.ZUUID END,
r.ZDATE, r.ZDURATION, r.ZPATH, 0 FROM ZCLOUDRECORDING r
LEFT JOIN ZFOLDER d ON d.Z_PK=r.ZFOLDER
WHERE r.ZEVICTIONDATE IS NULL ORDER BY kind,rank,id;`

func queryDatabase(ctx context.Context, db string) ([]byte, error) {
	return exec.CommandContext(ctx, "/usr/bin/sqlite3", "-batch", "-init", "/dev/null", "-readonly", "-safe", "-nofollow", "-bail", "-json", db, query).Output()
}

// On macOS, read-only SQLite can fail with CANTOPEN on a cleanly closed
// WAL-mode database with no sidecars. Only use immutable on a private copy
// after checking that no journal appeared and the source stayed stable.
func closedCatalog(ctx context.Context, root *os.Root, info os.FileInfo) ([]byte, error) {
	stable := func() bool {
		for _, suffix := range []string{"-wal", "-shm", "-journal"} {
			if _, err := root.Lstat(database + suffix); !errors.Is(err, fs.ErrNotExist) {
				return false
			}
		}
		current, err := root.Lstat(database)
		return err == nil && os.SameFile(current, info) && current.Size() == info.Size() && current.ModTime().Equal(info.ModTime())
	}
	if !stable() {
		return nil, errors.New("database busy or journal unavailable, retry after sync")
	}
	tmp, err := os.MkdirTemp("", "indexit-memos-*")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(tmp) }()
	resolved, err := filepath.EvalSymlinks(tmp)
	if err != nil {
		return nil, err
	}
	src, err := root.Open(database)
	if err != nil {
		return nil, err
	}
	defer src.Close()
	opened, err := src.Stat()
	if err != nil || !os.SameFile(opened, info) {
		return nil, errors.New("catalog changed before copy, retry after sync")
	}
	file := filepath.Join(resolved, database)
	dst, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	// Bound the copy to the original size even if sync keeps appending.
	_, copyErr := io.CopyN(dst, cancelReader{ctx, src}, info.Size())
	if err := errors.Join(copyErr, dst.Close()); err != nil {
		return nil, err
	}
	if !stable() {
		return nil, errors.New("catalog changed during read, retry after sync")
	}
	uri := url.URL{Scheme: "file", Path: file, RawQuery: "immutable=1"}
	return queryDatabase(ctx, uri.String())
}

func (l *library) catalog(ctx context.Context, s source) error {
	db := filepath.Join(l.root.Name(), database)
	info, err := l.root.Lstat(database)
	if err != nil {
		return fmt.Errorf("reading Voice Memos needs a readable %s (or use --source DIR for a Finder export): %w", database, err)
	} else if !info.Mode().IsRegular() {
		return errors.New("expected a regular CloudRecordings.db")
	}
	data, err := queryDatabase(ctx, db)
	var failure *exec.ExitError
	if errors.As(err, &failure) && strings.Contains(string(failure.Stderr), "(14)") && ctx.Err() == nil {
		data, err = closedCatalog(ctx, l.root, info)
	}
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var e *exec.ExitError
		if errors.As(err, &e) {
			err = errors.New(terminal.Clean(strings.TrimSpace(string(e.Stderr))))
		}
		return fmt.Errorf("cannot read Voice Memos catalog (check terminal access and schema, or use --source DIR with a Finder export): %w", err)
	}
	var rows []struct {
		Kind                    int
		ID, Title, Folder, Path string
		Recorded                *float64
		Duration                float64
	}
	if len(data) > 0 {
		if err := json.Unmarshal(data, &rows); err != nil {
			return fmt.Errorf("unsupported Voice Memos catalog: %w", err)
		}
	}
	var loose bool
	for _, row := range rows {
		if err := ctx.Err(); err != nil {
			return err
		}
		if row.Kind == 0 {
			l.folders = append(l.folders, folder{ID: row.ID, Name: row.Title})
			continue
		}
		r := &memo{ID: row.ID, Title: row.Title, FolderID: row.Folder, Duration: max(0, row.Duration), Availability: "missing"}
		if r.FolderID == unfiled {
			loose = true
		}
		if row.Recorded != nil {
			t := time.Unix(978307200, 0).Add(time.Duration(*row.Recorded * float64(time.Second))).UTC()
			r.Recorded = &t
		}
		if r.Title == "" {
			r.Title = strings.TrimSuffix(filepath.Base(row.Path), filepath.Ext(row.Path))
			if row.Path == "" {
				r.Title = "Untitled"
			}
		}
		if s.inspect(r.ID) && row.Path != "" && filepath.Base(row.Path) == row.Path && filepath.IsLocal(row.Path) {
			r.inspect(l.root, row.Path)
		}
		l.items = append(l.items, r)
	}
	if loose {
		l.folders = append(l.folders, folder{ID: unfiled, Name: "Unfiled"})
	}
	return nil
}

func pathID(path string) string {
	hash := sha256.Sum256([]byte(path))
	return fmt.Sprintf("file-%x", hash[:12])
}

func (l *library) manual(ctx context.Context, s source) error {
	return fs.WalkDir(l.root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if d.IsDir() {
			if _, err := l.root.Lstat(filepath.Join(path, database)); !errors.Is(err, fs.ErrNotExist) {
				return errors.New("cannot verify a manual export or found CloudRecordings.db, use --library DIR for a Voice Memos library")
			}
			parent := pathID(filepath.Dir(path))
			name := d.Name()
			if path == "." {
				parent = ""
				name = filepath.Base(l.root.Name())
			}
			l.folders = append(l.folders, folder{ID: pathID(path), Name: name, Parent: parent})
			return nil
		}
		if !d.Type().IsRegular() || extension(path) == "" {
			return nil
		}
		r := &memo{ID: pathID(path), FolderID: pathID(filepath.Dir(path)), Title: strings.TrimSuffix(d.Name(), filepath.Ext(path)), Availability: "missing"}
		if s.inspect(r.ID) {
			r.inspect(l.root, path)
		}
		l.items = append(l.items, r)
		return nil
	})
}

func extension(path string) string {
	switch ext := strings.ToLower(filepath.Ext(path)); ext {
	case ".m4a", ".qta":
		return ext[1:]
	}
	return ""
}

func (r *memo) inspect(root *os.Root, path string) {
	r.Ext = extension(path)
	if r.Ext == "" {
		return
	}
	info, err := root.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || placeholder(info) || info.Size() == 0 {
		return
	}
	r.path, r.info = path, info
	file, err := r.open(root)
	if err != nil {
		return
	}
	defer file.Close()
	seconds := mediaDuration(file, info.Size())
	if seconds <= 0 {
		return
	}
	if r.Duration <= 0 {
		r.Duration = seconds
	}
	t := info.ModTime().UTC()
	r.Modified = &t
	r.Bytes = info.Size()
	r.Availability = "local"
}

func (r *memo) open(root *os.Root) (*os.File, error) {
	if r.info == nil || root == nil {
		return nil, errors.New("audio unavailable")
	}
	f, err := root.Open(r.path)
	if err != nil {
		return nil, err
	}
	if err = r.verify(f); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func (r *memo) verify(f *os.File) error {
	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(info, r.info) || info.Size() != r.info.Size() || !info.ModTime().Equal(r.info.ModTime()) {
		return errors.New("recording changed, refresh the selection")
	}
	return nil
}

func sample() library {
	l := library{folders: []folder{{"studio", "Studio", ""}, {"field", "Field", ""}, {"archive", "Archive", ""}, {unfiled, "Unfiled", ""}}}
	for i, title := range []string{"Atlas interview", "Atlas interview", "Station ambience", "Briefing", "Voice sketch"} {
		t := time.Date(2026, 12, 23-i, 10, 15, 0, 0, time.UTC)
		r := &memo{ID: fmt.Sprintf("m%d", i+1), Title: title, FolderID: []string{"studio", "studio", "field", "field", unfiled}[i], Recorded: &t, Duration: []float64{492.5, 91, 200, 807, 35}[i], Ext: "m4a", Availability: "local", Bytes: int64(16000*(i+1)) * 100}
		if i == 2 {
			r.Availability = "missing"
			r.Bytes = 0
		}
		if i == 4 {
			r.Ext = "qta"
		}
		l.items = append(l.items, r)
	}
	return l
}
