package apple_test

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"

	"go.octolab.org/toolset/indexit/internal/command/apple"
)

func TestBrowsersMatchSources(t *testing.T) {
	names := func(cmd *cobra.Command) []string {
		require.Equal(t, "apple", cmd.Name())
		var names []string
		for _, child := range cmd.Commands() {
			names = append(names, child.Name())
		}
		return names
	}
	sources := names(apple.New())
	require.Contains(t, sources, "notes")
	require.ElementsMatch(t, sources, names(apple.TUI()))
}
