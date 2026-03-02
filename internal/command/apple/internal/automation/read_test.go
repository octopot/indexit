package automation

import (
	"context"
	"runtime"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDecode(t *testing.T) {
	var rows []string
	require.NoError(t, decode("Notes", []byte(" [\"n1\"]\n"), &rows))
	require.Equal(t, []string{"n1"}, rows)
	var catalog struct{ ID string }
	require.NoError(t, decode("Notes", []byte(`{"id":"n1"}`), &catalog))
	require.Equal(t, "n1", catalog.ID)
	for _, tc := range []struct{ data, message string }{
		{`"-1743"`, "control Notes in System Settings"},
		{`"changed"`, "Notes library changed"},
		{`"read"`, "cannot read Notes"},
		{"null", "invalid response"},
		{"", "invalid response"},
	} {
		require.ErrorContains(t, decode("Notes", []byte(tc.data), &rows), tc.message)
	}
}

func TestRead(t *testing.T) {
	ctx := t.Context()
	var rows []string
	const echo = "function read(argv) { return argv }"
	if runtime.GOOS != "darwin" {
		require.ErrorContains(t, Read(ctx, "Notes", echo, &rows), "requires macOS")
		return
	}
	const id = "a 'quoted' ID"
	require.NoError(t, Read(ctx, "Notes", echo, &rows, id))
	require.Equal(t, []string{id}, rows)
	require.ErrorContains(t, Read(ctx, "Notes", "function read() { throw {errorNumber:-1743} }", &rows), "Automation")
	require.ErrorContains(t, Read(ctx, "Notes", `function read() { throw Error("changed") }`, &rows), "library changed")
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	require.ErrorIs(t, Read(canceled, "Notes", echo, &rows), context.Canceled)
}
