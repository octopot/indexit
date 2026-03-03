package memos

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"go.octolab.org/toolset/indexit/internal/export"
)

type output struct {
	dir, format string
	front, pair bool
}

func (o output) audio() bool { return o.pair || o.format == "audio" }

type cancelReader struct {
	ctx context.Context
	f   *os.File
}

func (r cancelReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.f.Read(p)
}

func (r *memo) copyTo(ctx context.Context, src *os.Root, w io.Writer) error {
	f, err := r.open(src)
	if err != nil {
		return err
	}
	defer f.Close()
	hash := sha256.New()
	// A sync can append while we read. Never stream beyond the size
	// inspected at selection time, even to a pipe we cannot roll back.
	n, err := io.Copy(io.MultiWriter(w, hash), io.LimitReader(cancelReader{ctx, f}, r.Bytes))
	if err != nil {
		return err
	}
	if n != r.Bytes {
		return errors.New("audio size changed during export")
	}
	if err := r.verify(f); err != nil {
		return err
	}
	r.SHA256 = fmt.Sprintf("%x", hash.Sum(nil))
	return nil
}

// Resolve existing ancestors before creating anything, including for a
// destination reached via a symlink or a different spelling on APFS.
func destination(dir string, src *os.Root) (*os.Root, error) {
	path, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	if src != nil {
		original, err := src.Stat(".")
		if err != nil {
			return nil, err
		}
		for p := path; ; p = filepath.Dir(p) {
			info, err := os.Stat(p)
			if errors.Is(err, fs.ErrNotExist) {
				if p == filepath.Dir(p) {
					return nil, err
				}
				continue
			}
			if err != nil {
				return nil, err
			}
			if os.SameFile(original, info) {
				return nil, errors.New("choose an output directory outside the source")
			}
			resolved, err := filepath.EvalSymlinks(p)
			if err != nil {
				return nil, err
			}
			p = resolved
			if filepath.Dir(p) == p {
				break
			}
		}
	}
	if err := os.MkdirAll(path, 0700); err != nil {
		return nil, err
	}
	return os.OpenRoot(path)
}

func (o output) write(ctx context.Context, w io.Writer, src *os.Root, items []*memo) (result error) {
	if len(items) == 0 {
		return nil
	}
	if o.audio() {
		for _, r := range items {
			if r.Availability != "local" || r.info == nil {
				return fmt.Errorf("audio unavailable for %s, select --availability local or export metadata", r.ID)
			}
		}
	}
	if o.dir == "" {
		for _, r := range items {
			if err := ctx.Err(); err != nil {
				return err
			}
			if o.audio() {
				return r.copyTo(ctx, src, w)
			}
			if err := o.metadata(w, r); err != nil {
				return err
			}
		}
		return nil
	}
	dst, err := destination(o.dir, src)
	if err != nil {
		return err
	}
	defer dst.Close()
	// Stage an entire selection under opaque names. Publish complete files
	// without replacing an existing destination, even on concurrent exports.
	stage := ".indexit-" + rand.Text()
	if err = dst.Mkdir(stage, 0700); err != nil {
		return err
	}
	defer func() { result = errors.Join(result, dst.RemoveAll(stage)) }()
	type file struct{ temp, name string }
	var files []file
	prepare := func(name string, write func(io.Writer) error) (file, error) {
		if _, err := dst.Lstat(name); !errors.Is(err, fs.ErrNotExist) {
			if err == nil {
				err = fs.ErrExist
			}
			return file{}, fmt.Errorf("%s: %w", name, err)
		}
		f := file{filepath.Join(stage, rand.Text()), name}
		return f, export.File(dst, f.temp, write)
	}
	for _, item := range items {
		if err := ctx.Err(); err != nil {
			return err
		}
		r := *item
		name := func(ext string) string { return export.Filename(r.ID, r.Title, "memo", ext) }
		if o.audio() {
			r.Audio = name(r.Ext)
			f, err := prepare(r.Audio, func(w io.Writer) error { return r.copyTo(ctx, src, w) })
			if err != nil {
				return err
			}
			files = append(files, f)
		}
		if o.format != "audio" {
			f, err := prepare(name(o.format), func(w io.Writer) error { return o.metadata(w, &r) })
			if err != nil {
				return err
			}
			files = append(files, f)
		}
	}
	// Publish the recording before its link, so a late collision can
	// never attach our new sidecar to somebody else’s recording.
	for _, f := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := dst.Link(f.temp, f.name); err != nil {
			return fmt.Errorf("publish %s (use a fresh directory on a filesystem with hard links): %w", f.name, err)
		}
	}
	return nil
}
