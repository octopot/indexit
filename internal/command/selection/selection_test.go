package selection

import (
	"io"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/require"
)

func TestSelection(t *testing.T) {
	root := &cobra.Command{Use: "indexit"}
	root.PersistentFlags().String("env-file", "", "")
	cmd := &cobra.Command{Use: "export", RunE: func(c *cobra.Command, _ []string) error { return Validate(c) }}
	root.AddCommand(cmd)
	cmd.Flags().String("id", "", "")
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	root.SetArgs([]string{"--env-file=", "export"})
	require.NoError(t, root.ExecuteContext(t.Context()))
	root.SetArgs([]string{"export", "--id="})
	require.ErrorContains(t, root.ExecuteContext(t.Context()), "--id")
}

func TestResolve(t *testing.T) {
	choices := []Choice{{"a", "Studio"}, {"b", "Studio"}, {"c", "a"}}
	id, err := Resolve(choices, "a", "folder")
	require.NoError(t, err)
	require.Equal(t, "a", id)
	_, err = Resolve(choices, "Studio", "folder")
	require.ErrorContains(t, err, "ambiguous")
	_, err = Resolve(choices, "missing", "folder")
	require.ErrorContains(t, err, "no matching")
}
