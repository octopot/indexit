package terminal

import (
	"io"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestClean(t *testing.T) {
	const raw = "a\x1b[31m\tb\n\u202e"
	require.Equal(t, "a [31m b  ", Clean(raw))
	require.Equal(t, raw, Safe(io.Discard, raw))
}
