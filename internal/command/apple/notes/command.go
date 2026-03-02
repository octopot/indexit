package notes

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	"github.com/spf13/cobra"

	"go.octolab.org/toolset/indexit/internal/command/selection"
	"go.octolab.org/toolset/indexit/internal/exitcode"
	"go.octolab.org/toolset/indexit/internal/terminal"
)

// New returns the Apple Notes commands.
func New() *cobra.Command {
	n := &cobra.Command{Use: "notes", Short: "Browse Apple Notes on macOS"}
	n.AddCommand(command("tree", "Show accounts, folders and notes"), command("list", "List note metadata"), command("export", "Read notes to stdout or separate files"))
	return n
}

// TUI returns the interactive Notes browser.
func TUI() *cobra.Command {
	return command("notes", "Explore Apple Notes and export a selection")
}

func command(name, summary string) *cobra.Command {
	var f filters
	var s source
	var o output
	var depth int
	var dirs, ids bool
	c := &cobra.Command{Use: name, Short: summary, Args: cobra.NoArgs}
	flags := c.Flags()
	flags.BoolVar(&s.demo, "demo", false, "use sample data without opening Notes")
	flags.StringVar(&f.account, "account", "", "account name or ID")
	flags.StringVar(&f.folder, "folder", "", "folder path within account or folder ID, including descendants")
	flags.StringVar(&f.query, "query", "", "case-insensitive title substring")
	flags.StringVar(&f.id, "id", "", "exact note ID")
	flags.IntVar(&f.limit, "limit", 0, "maximum notes in tree order (0 for all)")
	var formats []string
	switch name {
	case "tree":
		flags.IntVarP(&depth, "level", "L", 0, "depth (accounts at 1, 0 for all)")
		flags.BoolVarP(&dirs, "dirs-only", "d", false, "show accounts and folders only")
		flags.BoolVar(&ids, "ids", false, "show IDs in text output")
		formats = []string{"text", "jsonl"}
	case "list":
		formats = []string{"jsonl", "tsv"}
	default:
		formats = []string{"jsonl", "markdown", "text", "html"}
		flags.StringVarP(&o.dir, "output", "o", "", "directory for one new file per note (defaults to markdown)")
		flags.BoolVar(&o.front, "frontmatter", true, "include YAML metadata in Markdown")
	}
	flags.StringVarP(&o.format, "format", "f", formats[0], fmt.Sprintf("output format %v", formats))
	c.RunE = func(c *cobra.Command, _ []string) error {
		if err := selection.Validate(c); err != nil {
			return err
		}
		if !slices.Contains(formats, o.format) || depth < 0 || f.limit < 0 {
			return exitcode.New(exitcode.Usage, errors.New("check --format and non-negative limits"))
		}
		if o.dir != "" && !flags.Changed("format") {
			o.format = "markdown"
		}
		if name == "notes" {
			if err := checkTerminal(); err != nil {
				return err
			}
			if !s.demo {
				fmt.Fprintln(c.ErrOrStderr(), "Reading Apple Notes…")
			}
		}
		var lib library
		if err := s.read(c.Context(), &lib); err != nil {
			return err
		}
		tree, err := lib.tree(f)
		if err != nil {
			return err
		}
		w := c.OutOrStdout()
		switch name {
		case "tree":
			return printTree(w, tree, o.format, depth, dirs, ids)
		case "list":
			return list(w, tree.notes(), o.format)
		case "notes":
			return browse(c, s, tree, o)
		default:
			return o.export(c.Context(), s, tree.notes(), w, c.ErrOrStderr())
		}
	}
	return c
}

func list(w io.Writer, rows []note, format string) error {
	enc := json.NewEncoder(w)
	for _, n := range rows {
		var err error
		if format == "tsv" {
			title := terminal.Clean(n.Title)
			if n.Locked {
				title = "[protected]"
			}
			_, err = fmt.Fprintf(w, "%s\t%s\t%s/%s\n", terminal.Clean(n.ID), title, terminal.Clean(n.Account), terminal.Clean(n.Folder))
		} else {
			err = enc.Encode(n)
		}
		if err != nil {
			return err
		}
	}
	return nil
}
