package reminders

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"go.octolab.org/toolset/indexit/internal/command/selection"
	"go.octolab.org/toolset/indexit/internal/exitcode"
)

func New() *cobra.Command {
	c := &cobra.Command{Use: "reminders", Short: "Browse and export Apple Reminders on macOS"}
	c.AddCommand(command("lists", "List accounts and their lists, including empty lists"),
		command("tree", "Show the hierarchy exposed by Reminders"),
		command("list", "Filter reminder metadata for fx or fzf"),
		command("show", "Read one complete reminder by --id"),
		command("export", "Write full reminders to stdout or separate files"))
	return c
}

func TUI() *cobra.Command {
	return command("reminders", "Explore Apple Reminders and export a selection")
}

func command(name, summary string) *cobra.Command {
	c := &cobra.Command{Use: name, Short: summary, Args: cobra.NoArgs}
	var f filters
	var out output
	var demo, dirs, ids bool
	var depth int
	var timeout time.Duration
	flags := c.Flags()
	flags.DurationVar(&timeout, "timeout", 3*time.Minute, "maximum time to read Reminders (0 disables)")
	flags.BoolVar(&demo, "demo", false, "use sample data without opening Reminders")
	if name != "show" {
		flags.StringVar(&f.account, "account", "", "exact account name or ID")
		flags.StringVar(&f.list, "list", "", "exact list name or ID, including nested lists")
	}
	if name != "lists" {
		flags.StringVar(&f.id, "id", "", "exact reminder ID")
		if name != "show" {
			flags.StringVar(&f.query, "query", "", "case-insensitive title substring")
			flags.StringVar(&f.status, "status", "all", "completion status: all, open, done")
			flags.StringVar(&f.due, "due", "", "local day: today, tomorrow, YYYY-MM-DD, overdue (open only), scheduled, none")
			flags.StringVar(&f.priority, "priority", "", "priority: high, medium, low, none")
			flags.BoolVar(&f.flagged, "flagged", false, "only flagged reminders")
			flags.IntVar(&f.limit, "limit", 0, "maximum matches in tree order (0 for all)")
		}
	}
	var formats []string
	switch name {
	case "lists", "list":
		formats = []string{"jsonl", "tsv"}
	case "tree":
		formats = []string{"text", "jsonl"}
		flags.BoolVarP(&dirs, "dirs-only", "d", false, "show only accounts and lists")
		flags.IntVarP(&depth, "level", "L", 0, "depth (accounts at 1, 0 for all)")
		flags.BoolVar(&ids, "ids", false, "include IDs in text output")
	default:
		formats = []string{"jsonl", "markdown", "text"}
		if name == "show" {
			formats = []string{"text", "jsonl", "markdown"}
		} else {
			flags.StringVarP(&out.dir, "output", "o", "", "directory for new files, one per reminder (defaults to markdown)")
		}
		flags.BoolVar(&out.front, "frontmatter", true, "include YAML metadata in Markdown")
	}
	flags.StringVarP(&out.format, "format", "f", formats[0], fmt.Sprintf("output format %v", formats))
	c.RunE = func(c *cobra.Command, _ []string) error {
		if err := selection.Validate(c); err != nil {
			return err
		}
		if name == "show" && f.id == "" {
			return usage("show requires --id")
		}
		if !slices.Contains(formats, out.format) || depth < 0 || f.limit < 0 || timeout < 0 {
			return usage("check --format and non-negative limits")
		}
		if flags.Lookup("status") != nil && !slices.Contains([]string{"all", "open", "done"}, f.status) {
			return usage("invalid --status")
		}
		if !slices.Contains([]string{"", "high", "medium", "low", "none"}, f.priority) {
			return usage("invalid --priority")
		}
		if !slices.Contains([]string{"", "today", "tomorrow", "overdue", "none", "scheduled"}, f.due) {
			if _, err := time.Parse(time.DateOnly, f.due); err != nil {
				return usage("invalid --due, use a local date or a named filter")
			}
		}
		if out.dir != "" && !flags.Changed("format") {
			out.format = "markdown"
		}
		if name == "reminders" {
			if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stderr.Fd())) {
				return errors.New("TUI needs a terminal on stdin and stderr")
			}
			return browse(c, f, demo, out, timeout)
		}
		mode := "full"
		switch name {
		case "lists":
			mode = "lists"
		case "list", "tree":
			mode = "metadata"
			if dirs && f == (filters{list: f.list, account: f.account, status: "all"}) {
				mode = "lists"
			}
		}
		now := time.Now()
		var singleID string
		if name == "show" || name == "export" {
			singleID = f.id
		}
		s, err := read(c.Context(), demo, mode, singleID, now, timeout)
		if err != nil {
			return err
		}
		root, err := s.tree(f, now)
		if err != nil {
			return err
		}
		w := c.OutOrStdout()
		switch name {
		case "tree":
			return printTree(w, root, out.format, dirs, ids, depth)
		case "lists", "list":
			return printRows(w, root, out.format, name == "lists")
		default:
			return out.export(c.Context(), w, root.items())
		}
	}
	return c
}

func usage(msg string) error { return exitcode.New(exitcode.Usage, errors.New(msg)) }
