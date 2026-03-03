// Package apple assembles the Apple CLI and terminal browsers.
package apple

import (
	"github.com/spf13/cobra"

	"go.octolab.org/toolset/indexit/internal/command/apple/memos"
	"go.octolab.org/toolset/indexit/internal/command/apple/notes"
	"go.octolab.org/toolset/indexit/internal/command/apple/reminders"
)

// New builds the apple command.
func New() *cobra.Command {
	cmd := &cobra.Command{Use: "apple", Short: "Read local Apple data"}
	cmd.AddCommand(
		notes.New(),
		reminders.New(),
		memos.New(),
	)
	return cmd
}

// TUI builds the apple branch of the tui command.
func TUI() *cobra.Command {
	cmd := &cobra.Command{Use: "apple", Short: "Browse local Apple data"}
	cmd.AddCommand(
		notes.TUI(),
		reminders.TUI(),
		memos.TUI(),
	)
	return cmd
}
