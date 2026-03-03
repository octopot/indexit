package memos

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"go.octolab.org/toolset/indexit/internal/export"
	"go.octolab.org/toolset/indexit/internal/terminal"
)

func (l library) rows(w io.Writer, format string, folders bool) error {
	enc := json.NewEncoder(w)
	var err error
	if folders {
		for _, d := range l.folders {
			if format == "tsv" {
				_, err = fmt.Fprintf(w, "%s\t%s\t%s\n", d.ID, terminal.Clean(d.Name), d.Parent)
			} else {
				err = enc.Encode(d)
			}
			if err != nil {
				return err
			}
		}
		return nil
	}
	for _, r := range l.items {
		if format == "tsv" {
			_, err = fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", r.ID, terminal.Clean(r.Title), terminal.Clean(r.Folder), r.date(), r.length(), r.Ext, r.Availability)
		} else {
			err = enc.Encode(r)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (l library) tree(w io.Writer, format string, dirs, ids bool, depth int) error {
	enc := json.NewEncoder(w)
	if format == "text" {
		if _, err := fmt.Fprintln(w, "Voice Memos"); err != nil {
			return err
		}
	}
	var walk func(*node, string, int) error
	walk = func(n *node, prefix string, level int) error {
		if depth != 0 && level > depth {
			return nil
		}
		for i, child := range n.children {
			// Folders precede recordings.
			if dirs && child.item != nil {
				break
			}
			edge, tail := "├── ", "│   "
			if i+1 == len(n.children) || dirs && n.children[i+1].item != nil {
				edge, tail = "└── ", "    "
			}
			kind, label := "folder", terminal.Clean(child.Name)+"/"
			if r := child.item; r != nil {
				kind, label = "recording", terminal.Clean(r.Title)+"  ·  "+r.summary()
			}
			if format == "jsonl" {
				if err := enc.Encode(map[string]any{"type": kind, "depth": level, "parent": child.Parent, "id": child.ID, "name": child.Name, "recording": child.item}); err != nil {
					return err
				}
			} else {
				if ids {
					label += "  [" + child.ID + "]"
				}
				if _, err := fmt.Fprintln(w, prefix+edge+label); err != nil {
					return err
				}
			}
			if err := walk(child, prefix+tail, level+1); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(l.outline(), "", 1)
}

func (r *memo) fields() [][2]string {
	fields := [][2]string{{"id", r.ID}, {"title", r.Title}, {"folder", r.Folder}, {"folder_id", r.FolderID}, {"extension", r.Ext}, {"availability", r.Availability}}
	if r.Recorded != nil {
		fields = append(fields, [2]string{"recorded_at", r.Recorded.Format(time.RFC3339Nano)})
	}
	if r.Modified != nil {
		fields = append(fields, [2]string{"file_modified_at", r.Modified.Format(time.RFC3339Nano)})
	}
	if r.Audio != "" {
		fields = append(fields, [2]string{"audio", r.Audio}, [2]string{"sha256", r.SHA256})
	}
	return fields
}

func (r *memo) detail() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n%s  /  %s\n%s\n\n", terminal.Clean(r.Title), terminal.Clean(r.Folder), r.ID, r.summary())
	for _, pair := range r.fields()[3:] {
		if pair[1] != "" {
			fmt.Fprintf(&b, "%s  %s\n", pair[0], pair[1])
		}
	}
	if r.Duration > 0 {
		fmt.Fprintf(&b, "duration_seconds  %g\n", r.Duration)
	}
	if r.Bytes > 0 {
		fmt.Fprintf(&b, "bytes  %d\n", r.Bytes)
	}
	return b.String()
}

func markdown(s string) string {
	var b strings.Builder
	for _, r := range terminal.Clean(s) {
		if strings.ContainsRune("\\`*_[]<>&~|#!", r) {
			b.WriteByte('\\')
		}
		b.WriteRune(r)
	}
	return b.String()
}

func (o output) metadata(w io.Writer, r *memo) error {
	switch o.format {
	case "jsonl":
		return json.NewEncoder(w).Encode(r)
	case "text":
		_, err := fmt.Fprintln(w, r.detail())
		return err
	}
	var b strings.Builder
	if o.front {
		b.WriteString("---\nsource: apple-voice-memos\n")
		for _, pair := range r.fields() {
			if pair[1] != "" {
				fmt.Fprintf(&b, "%s: %s\n", pair[0], export.YAMLQuote(pair[1]))
			}
		}
		if r.Duration > 0 {
			fmt.Fprintf(&b, "duration_seconds: %g\n", r.Duration)
		}
		if r.Bytes > 0 {
			fmt.Fprintf(&b, "bytes: %d\n", r.Bytes)
		}
		b.WriteString("---\n\n")
	}
	fmt.Fprintf(&b, "# %s\n\nFolder · %s\n\n%s\n\n", markdown(r.Title), markdown(r.Folder), r.summary())
	if r.Audio != "" {
		fmt.Fprintf(&b, "[Audio](%s)\n\n", r.Audio)
	}
	_, err := io.WriteString(w, terminal.Safe(w, b.String()))
	return err
}
