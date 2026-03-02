package export

import (
	"io"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPrivateFile(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)
	defer root.Close()
	data := []byte("original")
	write := func(w io.Writer) error { _, err := w.Write(data); return err }
	require.ErrorIs(t, File(root, "note", func(w io.Writer) error {
		require.NoError(t, write(w))
		return io.ErrShortWrite
	}), io.ErrShortWrite)
	_, err = root.Stat("note")
	require.ErrorIs(t, err, os.ErrNotExist)
	require.NoError(t, File(root, "note", write))
	require.NoError(t, root.Symlink("note", "alias"))
	for _, name := range []string{"note", "alias"} {
		require.ErrorIs(t, File(root, name, func(io.Writer) error { t.Fatal("unexpected overwrite"); return nil }), os.ErrExist)
	}
	got, err := root.ReadFile("note")
	require.NoError(t, err)
	require.Equal(t, data, got)
}

func TestFailedWriteKeepsReplacement(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	require.NoError(t, err)
	defer root.Close()
	err = File(root, "output", func(io.Writer) error {
		require.NoError(t, root.Rename("output", "moved"))
		require.NoError(t, root.WriteFile("output", []byte("replacement"), 0600))
		return io.ErrShortWrite
	})
	require.ErrorIs(t, err, io.ErrShortWrite)
	got, err := root.ReadFile("output")
	require.NoError(t, err)
	require.Equal(t, "replacement", string(got))
}

func TestDocumentMetadata(t *testing.T) {
	require.NotContains(t, Filename("", "../../\x1b[31m", "note", "text"), "/")
	require.Equal(t, `"тест\u007f\u0085\u0090\n\""`, YAMLQuote("тест\x7f\u0085\u0090\n\""))
}
