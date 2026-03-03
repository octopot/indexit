package memos

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	c := New()
	c.SilenceUsage = true
	var out, diag bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&diag)
	c.SetArgs(args)
	err := c.ExecuteContext(t.Context())
	return out.String(), err
}

func TestDemo(t *testing.T) {
	out, err := run(t, "tree", "--demo", "-d", "--ids")
	require.NoError(t, err)
	require.Equal(t, "Voice Memos\n├── Studio/  [studio]\n├── Field/  [field]\n├── Archive/  [archive]\n└── Unfiled/  [:unfiled]\n", out)
	out, err = run(t, "lists", "--demo", "-f", "tsv")
	require.NoError(t, err)
	require.Contains(t, out, "archive\tArchive\t")
	out, err = run(t, "list", "--demo", "--query", "ATLAS", "--limit", "1", "--folder", "Studio", "-f", "tsv")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(out, "m1\tAtlas interview\tStudio\t"))
	require.NotContains(t, out, "m2")
	out, err = run(t, "list", "--demo", "--availability", "missing")
	require.NoError(t, err)
	var r memo
	require.NoError(t, json.Unmarshal([]byte(out), &r))
	require.Equal(t, "m3", r.ID)
	out, err = run(t, "show", "--demo", "--id", "m2", "-f", "markdown", "--frontmatter=false")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(out, "# Atlas interview"))
	out, err = run(t, "export", "--demo", "-f", "markdown", "--ext", "qta")
	require.NoError(t, err)
	require.Contains(t, out, "id: \"m5\"")
	require.NotContains(t, out, "m1")
	for _, a := range [][]string{{"show"}, {"show", "--id", "xx"}, {"list", "--limit", "-1"}, {"list", "--from", "2026-02-30"}, {"list", "--from", "2026-01-02", "--to", "2026-01-01"}, {"export", "--with-audio"}, {"list", "--source", "."}, {"export", "-f", "audio", "-o", "."}} {
		out, err = run(t, append(a, "--demo")...)
		require.Error(t, err, a)
		require.Empty(t, out)
	}
}

func TestInclusiveDay(t *testing.T) {
	start := time.Date(2026, 12, 21, 0, 0, 0, 0, time.Local)
	f := filters{from: "2026-12-21", to: "2026-12-21"}
	require.False(t, f.matches(&memo{}))
	for _, offset := range []time.Duration{-1, 0, 24*time.Hour - 1, 24 * time.Hour} {
		at := start.Add(offset).UTC()
		require.Equal(t, offset >= 0 && offset < 24*time.Hour, f.matches(&memo{Recorded: &at}))
	}
}

func atom(kind string, body []byte) []byte {
	b := binary.BigEndian.AppendUint32(nil, uint32(8+len(body)))
	b = append(b, kind...)
	return append(b, body...)
}

// Structural fixtures only, no encoded audio.
func headers() []byte {
	h := make([]byte, 20)
	binary.BigEndian.PutUint32(h[12:], 1000)
	binary.BigEndian.PutUint32(h[16:], 3456)
	return append(atom("moov", atom("mvhd", h)), atom("mdat", []byte("fixture"))...)
}

func TestMedia(t *testing.T) {
	data := headers()
	require.Equal(t, 3.456, mediaDuration(bytes.NewReader(data), int64(len(data))))
	for i := 0; i < len(data); i++ {
		require.Zero(t, mediaDuration(bytes.NewReader(data[:i]), int64(i)))
	}
	h := make([]byte, 32)
	h[0] = 1
	binary.BigEndian.PutUint32(h[20:], 1000)
	binary.BigEndian.PutUint64(h[24:], 10000)
	data = append(atom("moov", atom("mvhd", h)), atom("mdat", []byte("v1"))...)
	require.Equal(t, float64(10), mediaDuration(bytes.NewReader(data), int64(len(data))))
}

func TestMovieTrailer(t *testing.T) {
	h := make([]byte, 20)
	binary.BigEndian.PutUint32(h[12:], 1000)
	binary.BigEndian.PutUint32(h[16:], 3456)
	media := atom("mdat", []byte("fixture"))
	movie := atom("moov", atom("mvhd", h))
	data := slices.Concat(media, movie)
	for i := 0; i < len(data); i++ {
		require.Zero(t, mediaDuration(bytes.NewReader(data[:i]), int64(i)))
	}
	withTail := slices.Concat(data, []byte("suffix"))
	require.Equal(t, 3.456, mediaDuration(bytes.NewReader(withTail), int64(len(withTail))))
	for _, bad := range [][]byte{
		slices.Concat(data, []byte{0, 0, 0, 16, 'm', 'd'}),
		slices.Concat(data, []byte("toolong!")),
		slices.Concat(media, atom("moov", append(atom("mvhd", h), "suffix"...))),
	} {
		require.Zero(t, mediaDuration(bytes.NewReader(bad), int64(len(bad))))
	}
}

type appendOnWrite struct {
	dst  bytes.Buffer
	file *os.File
}

func (w *appendOnWrite) Write(p []byte) (int, error) {
	if w.dst.Len() == 0 {
		if _, err := w.file.WriteString("new data"); err != nil {
			return 0, err
		}
	}
	return w.dst.Write(p)
}

func TestGrowingRecording(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)
	defer root.Close()
	const path = "growing.m4a"
	data := headers()
	f, err := root.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	require.NoError(t, err)
	defer f.Close()
	_, err = f.Write(data)
	require.NoError(t, err)
	var r memo
	r.inspect(root, path)
	w := &appendOnWrite{file: f}
	require.ErrorContains(t, r.copyTo(t.Context(), root, w), "recording changed")
	require.Equal(t, data, w.dst.Bytes())
	require.Empty(t, r.SHA256)
}

func TestManual(t *testing.T) {
	dir, dst := t.TempDir(), t.TempDir()
	for _, path := range []string{"A/Inside", "B/Inside", "Empty"} {
		require.NoError(t, os.MkdirAll(filepath.Join(dir, path), 0700))
	}
	for _, path := range []string{"A/Inside/Same.m4a", "B/Inside/Same.M4A"} {
		require.NoError(t, os.WriteFile(filepath.Join(dir, path), headers(), 0600))
	}
	require.NoError(t, os.WriteFile(filepath.Join(dir, "partial.qta"), []byte("bad"), 0600))
	require.NoError(t, os.Symlink(filepath.Join(dir, "A/Inside/Same.m4a"), filepath.Join(dir, "linked.m4a")))
	out, err := run(t, "tree", "--source", dir, "-L", "2")
	require.NoError(t, err)
	require.Contains(t, out, "Empty/")
	require.NotContains(t, out, "Inside/")
	_, err = run(t, "list", "--source", dir, "--folder", "Inside")
	require.ErrorContains(t, err, "ambiguous")
	out, err = run(t, "list", "--source", dir, "--folder", "A")
	require.NoError(t, err)
	var r memo
	require.NoError(t, json.Unmarshal([]byte(out), &r))
	require.Nil(t, r.Recorded)
	require.NotNil(t, r.Modified)
	require.Equal(t, "local", r.Availability)
	require.Equal(t, 3.456, r.Duration)
	require.NotContains(t, out, dir)
	out, err = run(t, "export", "--source", dir, "--id", r.ID, "-f", "audio")
	require.NoError(t, err)
	require.Equal(t, headers(), []byte(out))
	_, err = run(t, "export", "--source", dir, "-f", "audio")
	require.Error(t, err)
	_, err = run(t, "export", "--source", dir, "-o", dst, "--with-audio")
	require.ErrorContains(t, err, "unavailable")
	files, err := os.ReadDir(dst)
	require.NoError(t, err)
	require.Empty(t, files)
	args := []string{"export", "--source", dir, "-o", dst, "--availability", "local", "--with-audio"}
	out, err = run(t, args...)
	require.NoError(t, err)
	require.Empty(t, out)
	files, err = os.ReadDir(dst)
	require.NoError(t, err)
	require.Len(t, files, 4)
	for _, file := range files {
		path := filepath.Join(dst, file.Name())
		data, err := os.ReadFile(path)
		require.NoError(t, err)
		if filepath.Ext(path) == ".md" {
			name := strings.TrimSuffix(file.Name(), ".md") + ".m4a"
			require.Contains(t, string(data), fmt.Sprintf("sha256: \"%x\"", sha256.Sum256(headers())))
			require.Contains(t, string(data), "[Audio]("+name+")")
			require.FileExists(t, filepath.Join(dst, name))
		} else {
			require.Equal(t, headers(), data)
		}
	}
	_, err = run(t, args...)
	require.ErrorIs(t, err, os.ErrExist)
	_, err = run(t, "export", "--source", dir, "-o", filepath.Join(dir, "new"))
	require.ErrorContains(t, err, "outside")
	require.NoDirExists(t, filepath.Join(dir, "new"))
}

func TestCatalog(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS system SQLite")
	}
	dir := t.TempDir()
	db := filepath.Join(dir, database)
	create := func(query string) {
		out, err := exec.CommandContext(t.Context(), "/usr/bin/sqlite3", "-init", "/dev/null", db, query).CombinedOutput()
		require.NoError(t, err, string(out))
	}
	create(`PRAGMA journal_mode=WAL; CREATE TABLE ZFOLDER(Z_PK INTEGER PRIMARY KEY, ZUUID TEXT, ZENCRYPTEDNAME TEXT, ZRANK REAL);
 CREATE TABLE ZCLOUDRECORDING(ZUNIQUEID TEXT, ZENCRYPTEDTITLE TEXT,ZCUSTOMLABEL TEXT,ZFOLDER INTEGER,ZDATE REAL,ZDURATION REAL,ZPATH TEXT,ZEVICTIONDATE REAL);
 INSERT INTO ZFOLDER VALUES(1,'f1','Studio',1),(2,'f2','Empty',2);
 INSERT INTO ZCLOUDRECORDING VALUES('live','Hello',null,1,1.75,3.456,'Sample.m4a',null),('deleted','Deleted',null,1,0,10,'Sample.m4a',1),('other','Other',null,NULL,0,20,'../Sample.m4a',null);`)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "Sample.m4a"), headers(), 0600))
	alias := filepath.Join(t.TempDir(), "via-link")
	require.NoError(t, os.Symlink(dir, alias))
	out, err := run(t, "tree", "--library", alias, "-f", "jsonl")
	require.NoError(t, err)
	for _, part := range []string{"Empty", "Studio", "Unfiled", "2001-01-01T00:00:01.75Z", "local", "missing"} {
		require.Contains(t, out, part)
	}
	require.NotContains(t, out, "deleted")

	// Apple SQLite can retain both sidecars on close. Start the second
	// read with only a checkpointed WAL-mode database in a fresh directory.
	create("PRAGMA wal_checkpoint(TRUNCATE)")
	if wal, err := os.Stat(db + "-wal"); err == nil {
		require.Zero(t, wal.Size())
	} else {
		require.ErrorIs(t, err, os.ErrNotExist)
	}
	closed := t.TempDir()
	snapshot, err := os.ReadFile(db)
	require.NoError(t, err)
	require.Equal(t, byte(2), snapshot[18])
	copyPath := filepath.Join(closed, database)
	require.NoError(t, os.WriteFile(copyPath, snapshot, 0600))
	require.NoFileExists(t, copyPath+"-wal")
	require.NoFileExists(t, copyPath+"-shm")
	// Exercise the private streaming fallback even if SQLite can open this copy directly.
	root, err := os.OpenRoot(closed)
	require.NoError(t, err)
	defer root.Close()
	info, err := root.Stat(database)
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err = closedCatalog(ctx, root, info)
	require.ErrorIs(t, err, context.Canceled)
	raw, err := closedCatalog(t.Context(), root, info)
	require.NoError(t, err)
	require.Contains(t, string(raw), "Hello")
	out, err = run(t, "list", "--library", closed)
	require.NoError(t, err)
	require.Contains(t, out, "Hello")
	require.NotContains(t, out, "deleted")
	require.NoFileExists(t, copyPath+"-wal")
	require.NoFileExists(t, copyPath+"-shm")

	_, err = run(t, "list", "--source", dir)
	require.ErrorContains(t, err, "--library")
	t.Run("active WAL", func(t *testing.T) {
		// Keep the writer open so that the committed title is only in
		// the WAL and the next edit is still inside a transaction.
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		writer := exec.CommandContext(ctx, "/usr/bin/sqlite3", "-batch", "-bail", "-init", "/dev/null", db)
		in, err := writer.StdinPipe()
		require.NoError(t, err)
		out, err := writer.StdoutPipe()
		require.NoError(t, err)
		require.NoError(t, writer.Start())
		defer func() {
			_ = in.Close()
			require.NoError(t, writer.Wait())
		}()
		_, err = fmt.Fprintln(in, `
UPDATE ZCLOUDRECORDING SET ZENCRYPTEDTITLE='Committed' WHERE ZUNIQUEID='live';
BEGIN;
UPDATE ZCLOUDRECORDING SET ZENCRYPTEDTITLE='Pending' WHERE ZUNIQUEID='live';
SELECT 'ready';`)
		require.NoError(t, err)
		line, err := bufio.NewReader(out).ReadString('\n')
		require.NoError(t, err)
		require.Equal(t, "ready\n", line)
		wal, err := os.Stat(db + "-wal")
		require.NoError(t, err)
		require.Positive(t, wal.Size())
		row, err := run(t, "show", "--library", dir, "--id", "live", "-f", "jsonl")
		require.NoError(t, err)
		require.Contains(t, row, `"title":"Committed"`)
	})
	create("DROP TABLE ZCLOUDRECORDING")
	out, err = run(t, "list", "--library", dir)
	require.ErrorContains(t, err, "schema")
	require.Empty(t, out)
}

func TestBrowser(t *testing.T) {
	l, err := sample().selectItems(filters{})
	require.NoError(t, err)
	m := &browser{lib: l, root: l.outline(), folded: map[string]bool{}, marked: map[string]bool{}, height: 16, width: 88}
	m.rebuild()
	key := func(k rune) { m.key(tea.KeyPressMsg{Code: k}) }
	m.lib.items[1].Duration = -30
	require.NotPanics(t, func() { m.render() })
	key(tea.KeyEnter)
	require.Len(t, m.rows, 7)
	key('4')
	require.Equal(t, "m3", m.current().ID)
	key(' ')
	key('1')
	key('/')
	m.Update(tea.PasteMsg{Content: "Atlas"})
	key(tea.KeyEnter)
	require.Len(t, m.rows, 2)
	key(tea.KeyEnter)
	require.True(t, m.reading)
	for w := 34; w < 120; w++ {
		m.width = w
		lines := strings.Split(m.render(), "\n")
		require.Len(t, lines, m.height)
		for _, line := range lines {
			require.LessOrEqual(t, ansi.StringWidth(line), w)
		}
	}
	key(' ')
	key('e')
	require.Len(t, m.export, 2)
	require.Equal(t, "m1", m.export[0].ID)
	require.Equal(t, "m3", m.export[1].ID)
}
