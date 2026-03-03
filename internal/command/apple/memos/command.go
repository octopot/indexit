// Package memos reads Voice Memos metadata and exports local recordings.
package memos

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
	c := &cobra.Command{Use: "memos", Short: "Browse and export Apple Voice Memos"}
	c.AddCommand(command("folders", "List folders, including empty ones"), command("tree", "Show folders and recordings"),
		command("list", "List recording metadata for fx or fzf"), command("show", "Inspect one recording by --id"),
		command("export", "Write metadata, original audio or linked Markdown and audio"))
	return c
}

func TUI() *cobra.Command { return command("memos", "Explore Voice Memos and export a selection") }

func usage(s string) error { return exitcode.New(exitcode.Usage, errors.New(s)) }

func command(name, short string) *cobra.Command {
	c := &cobra.Command{Use: name, Short: short, Args: cobra.NoArgs}
	var src source
	var f filters
	var out output
	var dirs, ids bool
	var depth int
	flags := c.Flags()
	flags.BoolVar(&src.demo, "demo", false, "use fictional metadata without audio")
	flags.StringVar(&src.dir, "source", "", "read a manual export directory (.m4a and .qta), including subfolders")
	flags.StringVar(&src.library, "library", "", "read a Recordings directory with CloudRecordings.db (default: macOS library)")
	c.MarkFlagsMutuallyExclusive("source", "library", "demo")
	if name != "show" {
		flags.StringVar(&f.folder, "folder", "", "exact folder name or ID, including descendants")
	}
	if name != "folders" {
		flags.StringVar(&f.id, "id", "", "exact recording ID")
		if name != "show" {
			flags.StringVar(&f.query, "query", "", "case-insensitive title substring")
			flags.StringVar(&f.availability, "availability", "", "local or missing (no readable audio)")
			flags.StringVar(&f.ext, "ext", "", "audio extension: m4a or qta")
			flags.StringVar(&f.from, "from", "", "first recording day YYYY-MM-DD, local, inclusive")
			flags.StringVar(&f.to, "to", "", "last recording day YYYY-MM-DD, local, inclusive")
			flags.IntVar(&f.limit, "limit", 0, "newest matches first (0 for all)")
		}
	}
	var formats []string
	switch name {
	case "folders", "list":
		formats = []string{"jsonl", "tsv"}
		if name == "folders" {
			c.Aliases = []string{"lists"}
		}
	case "tree":
		formats = []string{"text", "jsonl"}
		flags.BoolVarP(&dirs, "dirs-only", "d", false, "show folders only")
		flags.IntVarP(&depth, "level", "L", 0, "maximum depth (0 for all)")
		flags.BoolVar(&ids, "ids", false, "include IDs in text")
	default:
		formats = []string{"text", "jsonl", "markdown"}
		flags.BoolVar(&out.front, "frontmatter", true, "include YAML metadata in Markdown")
		if name != "show" {
			formats = []string{"jsonl", "markdown", "text", "audio"}
			flags.StringVarP(&out.dir, "output", "o", "", "write new files to a directory (default format: markdown)")
			flags.BoolVar(&out.pair, "with-audio", false, "copy the audio alongside Markdown (requires -o)")
		}
	}
	flags.StringVarP(&out.format, "format", "f", formats[0], fmt.Sprintf("output format %v", formats))
	c.RunE = func(c *cobra.Command, _ []string) error {
		if err := selection.Validate(c); err != nil {
			return err
		}
		if name == "show" && f.id == "" {
			return usage("show requires --id")
		}
		if !slices.Contains(formats, out.format) || depth < 0 || f.limit < 0 {
			return usage("check --format and non-negative limits")
		}
		if !slices.Contains([]string{"", "local", "missing"}, f.availability) || !slices.Contains([]string{"", "m4a", "qta"}, f.ext) {
			return usage("check --availability and --ext")
		}
		for _, day := range []string{f.from, f.to} {
			if day != "" {
				if _, err := time.Parse(time.DateOnly, day); err != nil {
					return usage("use YYYY-MM-DD for recording dates")
				}
			}
		}
		if f.to != "" && f.from > f.to {
			return usage("--from must not follow --to")
		}
		if src.dir != "" && (f.from != "" || f.to != "") {
			return usage("recording dates are unknown for manual exports")
		}
		if out.dir != "" && !flags.Changed("format") {
			out.format = "markdown"
		}
		if out.pair && (out.dir == "" || out.format != "markdown") {
			return usage("--with-audio requires Markdown and -o DIR")
		}
		if src.demo && out.audio() {
			return usage("--demo has metadata only, use --source DIR or your library for audio")
		}
		if out.format == "audio" && out.dir == "" {
			if f.id == "" || name == "memos" {
				return usage("audio needs -o DIR or export --id ID to a pipe")
			}
			if file, ok := c.OutOrStdout().(*os.File); ok && term.IsTerminal(int(file.Fd())) {
				return usage("redirect audio or use -o DIR")
			}
		}
		if name == "memos" && (!term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stderr.Fd()))) {
			return errors.New("TUI needs a terminal on stdin and stderr")
		}
		src.id = f.id
		src.foldersOnly = name == "folders" || dirs && f == (filters{folder: f.folder})
		lib, err := src.read(c.Context())
		if err != nil {
			return err
		}
		if lib.root != nil {
			defer lib.root.Close()
		}
		selected, err := lib.selectItems(f)
		if err != nil {
			return err
		}
		w := c.OutOrStdout()
		switch name {
		case "tree":
			return selected.tree(w, out.format, dirs, ids, depth)
		case "folders", "list":
			return selected.rows(w, out.format, name == "folders")
		case "memos":
			return browse(c, selected, src.demo, out)
		default:
			return out.write(c.Context(), w, selected.root, selected.items)
		}
	}
	return c
}
