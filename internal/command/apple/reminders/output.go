package reminders

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"go.octolab.org/toolset/indexit/internal/export"
	"go.octolab.org/toolset/indexit/internal/terminal"
)

type output struct {
	dir, format string
	front       bool
}

func (r reminder) status() string {
	if r.Completed {
		return "done"
	}
	return "open"
}

func (r reminder) line() string {
	box := "[ ] "
	if r.Completed {
		box = "[x] "
	}
	flag := ""
	if r.Flagged {
		flag = " ⚑"
	}
	return box + terminal.Clean(r.Title) + flag
}

func printRows(w io.Writer, root *node, format string, lists bool) error {
	enc := json.NewEncoder(w)
	var err error
	root.walk(func(n *node) {
		if err != nil {
			return
		}
		if lists && n.kind == "list" && !n.ancestorOnly {
			if format == "tsv" {
				_, err = fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", terminal.Clean(n.ID), terminal.Clean(n.Name), terminal.Clean(n.loc.Account), terminal.Clean(n.Parent))
			} else {
				err = enc.Encode(struct {
					entry
					Account   string `json:"account"`
					AccountID string `json:"account_id"`
				}{n.entry, n.loc.Account, n.loc.AccountID})
			}
		} else if !lists && n.item != nil {
			r := *n.item
			r.Body = ""
			if format == "tsv" {
				_, err = fmt.Fprintf(w, "%s\t%s\t%s/%s\t%s\t%s\t%s\t%t\n", terminal.Clean(r.ID), terminal.Clean(r.Title), terminal.Clean(r.Account), terminal.Clean(r.List), r.status(), r.Due, r.priorityName(), r.Flagged)
			} else {
				err = enc.Encode(r)
			}
		}
	})
	return err
}

func printTree(w io.Writer, root *node, format string, dirs, ids bool, depth int) error {
	enc := json.NewEncoder(w)
	if format == "text" {
		if _, err := fmt.Fprintln(w, "Reminders"); err != nil {
			return err
		}
	}
	var walk func(*node, string, int) error
	walk = func(n *node, prefix string, d int) error {
		if depth != 0 && d > depth {
			return nil
		}
		var visible []*node
		for _, child := range n.children {
			if !dirs || child.kind == "account" || child.kind == "list" {
				visible = append(visible, child)
			}
		}
		for i, c := range visible {
			edge, next := "├── ", "│   "
			if i == len(visible)-1 {
				edge, next = "└── ", "    "
			}
			if format == "jsonl" {
				var metadata *reminder
				if c.item != nil {
					r := *c.item
					r.Body = ""
					metadata = &r
				}
				if err := enc.Encode(map[string]any{"type": c.kind, "depth": d, "parent": c.Parent, "id": c.ID, "name": c.Name, "reminder": metadata}); err != nil {
					return err
				}
			} else {
				name := terminal.Clean(c.Name)
				if c.item != nil {
					name = c.item.line()
					if c.item.Due != "" {
						name += "  " + c.item.Due
					}
				} else if c.kind != "context" {
					name += "/"
				}
				if ids {
					name += "  [" + terminal.Clean(c.ID) + "]"
				}
				if _, err := fmt.Fprintln(w, prefix+edge+name); err != nil {
					return err
				}
			}
			if err := walk(c, prefix+next, d+1); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(root, "", 1)
}

func fields(r reminder) [][2]string {
	return [][2]string{
		{"id", r.ID}, {"parent", r.Parent}, {"title", r.Title}, {"account", r.Account}, {"account_id", r.AccountID},
		{"list", r.List}, {"list_id", r.ListID}, {"due", r.Due}, {"due_at", r.DueAt}, {"allday_due_date", r.AllDay},
		{"remind_me_at", r.Alert}, {"completed_at", r.CompletedAt}, {"created", r.Created}, {"modified", r.Modified},
	}
}

func detail(r reminder) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n%s / %s\n%s · priority %s (%d) · flagged %t\n", r.Title, r.Account, r.List, r.status(), r.priorityName(), r.Priority, r.Flagged)
	if r.Due != "" {
		fmt.Fprintln(&b, "Due  "+r.Due)
	}
	if r.Body != "" {
		fmt.Fprintln(&b, "\n"+r.Body)
	}
	b.WriteString("\n")
	for _, f := range fields(r) {
		switch f[0] {
		case "title", "account", "list", "due":
			continue
		}
		if f[1] != "" {
			fmt.Fprintf(&b, "%s  %s\n", f[0], f[1])
		}
	}
	return b.String()
}

// Titles are plain text, even in a Markdown checklist. Leave the original
// title in front matter and keep user-authored markup in the notes body.
func markdownTitle(s string) string {
	var b strings.Builder
	for _, r := range s {
		if strings.ContainsRune("\\`*_[]<>&~|", r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (o output) write(w io.Writer, r reminder) error {
	if o.format == "jsonl" {
		return json.NewEncoder(w).Encode(r)
	}
	if o.format == "text" {
		_, err := fmt.Fprintln(w, terminal.Safe(w, detail(r)))
		return err
	}
	var b strings.Builder
	if o.front {
		b.WriteString("---\nsource: apple-reminders\n")
		for _, f := range fields(r) {
			if f[1] != "" {
				fmt.Fprintf(&b, "%s: %s\n", f[0], export.YAMLQuote(f[1]))
			}
		}
		fmt.Fprintf(&b, "completed: %t\nflagged: %t\npriority: %d\n---\n\n", r.Completed, r.Flagged, r.Priority)
	}
	r.Title = markdownTitle(r.Title)
	fmt.Fprintln(&b, "- "+r.line())
	if r.Body != "" {
		fmt.Fprintln(&b, "\n"+r.Body)
	}
	_, err := fmt.Fprintln(w, terminal.Safe(w, b.String()))
	return err
}

func (o output) export(ctx context.Context, w io.Writer, rows []*reminder) error {
	var root *os.Root
	if o.dir != "" {
		if err := os.MkdirAll(o.dir, 0700); err != nil {
			return err
		}
		var err error
		root, err = os.OpenRoot(o.dir)
		if err != nil {
			return err
		}
		defer root.Close()
	}
	for _, r := range rows {
		if err := ctx.Err(); err != nil {
			return err
		}
		if root != nil {
			name := export.Filename(r.ID, r.Title, "reminder", o.format)
			if err := export.File(root, name, func(w io.Writer) error { return o.write(w, *r) }); err != nil {
				return err
			}
		} else if err := o.write(w, *r); err != nil {
			return err
		}
	}
	return nil
}
