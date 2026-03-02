package notes

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	md "github.com/JohannesKaufmann/html-to-markdown/v2"

	"go.octolab.org/toolset/indexit/internal/export"
	"go.octolab.org/toolset/indexit/internal/terminal"
)

type output struct {
	format, dir string
	front       bool
}

func (o output) write(w io.Writer, n note, b content) error {
	switch o.format {
	case "jsonl":
		return json.NewEncoder(w).Encode(struct {
			note
			HTML string `json:"html,omitempty"`
			Text string `json:"text,omitempty"`
		}{n, b.HTML, b.Text})
	case "markdown":
		body, err := md.ConvertString(b.HTML)
		if err != nil {
			return err
		}
		if strings.TrimSpace(body) == "" {
			body = b.Text
		}
		if o.front {
			var header strings.Builder
			header.WriteString("---\nsource: apple-notes\n")
			for _, field := range [][2]string{{"id", n.ID}, {"title", n.Title}, {"account", n.Account}, {"account_id", n.AccountID}, {"folder", n.Folder}, {"folder_id", n.FolderID}, {"created", n.Created}, {"modified", n.Modified}} {
				value := export.YAMLQuote(field[1])
				fmt.Fprintf(&header, "%s: %s\n", field[0], value)
			}
			fmt.Fprintf(&header, "shared: %t\n---\n\n", n.Shared)
			body = header.String() + body
		}
		_, err = fmt.Fprintln(w, terminal.Safe(w, body))
		return err
	case "html":
		_, err := fmt.Fprintln(w, terminal.Safe(w, b.HTML))
		return err
	default:
		_, err := fmt.Fprintln(w, terminal.Safe(w, b.Text))
		return err
	}
}

func (o output) export(ctx context.Context, s source, rows []note, w, diag io.Writer) error {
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
	skipped := 0
	for len(rows) > 0 {
		batch := rows[:min(20, len(rows))]
		rows = rows[len(batch):]
		bodies, err := s.bodies(ctx, batch)
		if err != nil {
			return err
		}
		for i, n := range batch {
			if err = ctx.Err(); err != nil {
				return err
			}
			if n.Locked {
				skipped++
				if o.format != "jsonl" {
					continue
				}
			}
			if root != nil {
				name := export.Filename(n.ID, n.Title, "note", o.format)
				err = export.File(root, name, func(w io.Writer) error { return o.write(w, n, bodies[i]) })
			} else {
				err = o.write(w, n, bodies[i])
			}
			if err != nil {
				return err
			}
		}
	}
	if skipped > 0 {
		fmt.Fprintf(diag, "%d protected note(s), bodies skipped\n", skipped)
	}
	return nil
}
