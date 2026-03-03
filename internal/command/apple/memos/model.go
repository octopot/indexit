package memos

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"go.octolab.org/toolset/indexit/internal/command/selection"
	"go.octolab.org/toolset/indexit/internal/terminal"
)

type folder struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Parent string `json:"parent,omitempty"`
}

type memo struct {
	ID           string     `json:"id"`
	Title        string     `json:"title"`
	FolderID     string     `json:"folder_id"`
	Folder       string     `json:"folder"`
	Recorded     *time.Time `json:"recorded_at,omitempty"`
	Duration     float64    `json:"duration_seconds,omitempty"`
	Ext          string     `json:"extension,omitempty"`
	Availability string     `json:"availability"`
	Bytes        int64      `json:"bytes,omitempty"`
	Modified     *time.Time `json:"file_modified_at,omitempty"`
	Audio        string     `json:"audio,omitempty"`
	SHA256       string     `json:"sha256,omitempty"`
	path         string
	info         os.FileInfo
}

type library struct {
	root    *os.Root
	folders []folder // parents precede their children
	items   []*memo
}

type filters struct {
	folder, id, query, availability, ext, from, to string
	limit                                          int
}

func (r *memo) date() string {
	if r.Recorded == nil {
		return ""
	}
	return r.Recorded.Local().Format(time.DateOnly)
}

func (r *memo) length() string {
	if r.Duration <= 0 {
		return "–"
	}
	return (time.Duration(r.Duration * float64(time.Second)).Round(time.Millisecond)).String()
}

func (r *memo) summary() string {
	return strings.TrimSpace(fmt.Sprintf("%s  %s  %s  %s", r.date(), r.length(), r.Ext, r.Availability))
}

func (f filters) matches(r *memo) bool {
	return (f.id == "" || f.id == r.ID) && (f.ext == "" || r.Ext == f.ext) &&
		(f.availability == "" || f.availability == r.Availability) &&
		(f.from == "" && f.to == "" || r.Recorded != nil && r.date() >= f.from && (f.to == "" || r.date() <= f.to)) &&
		strings.Contains(strings.ToLower(r.Title), strings.ToLower(f.query))
}

func (l library) selectItems(f filters) (library, error) {
	folders := make([]selection.Choice, 0, len(l.folders))
	for _, d := range l.folders {
		folders = append(folders, selection.Choice{ID: d.ID, Name: d.Name})
	}
	id, err := selection.Resolve(folders, f.folder, "folder")
	if err != nil {
		return library{}, err
	}
	result := library{root: l.root}
	known := map[string]bool{"": true}
	inside := map[string]bool{"": id == ""}
	parents := map[string]folder{}
	keep := map[string]bool{}
	for _, d := range l.folders {
		if known[d.ID] || !known[d.Parent] || terminal.Clean(d.ID) != d.ID {
			return library{}, errors.New("invalid Voice Memos folder or parent ID")
		}
		known[d.ID] = true
		parents[d.ID] = d
		inside[d.ID] = d.ID == id || inside[d.Parent]
		if f == (filters{folder: f.folder}) && inside[d.ID] {
			keep[d.ID] = true
		}
	}
	for _, r := range l.items {
		d, ok := parents[r.FolderID]
		if !ok || known[r.ID] || terminal.Clean(r.ID) != r.ID {
			return library{}, errors.New("invalid Voice Memos recording or folder ID")
		}
		known[r.ID] = true
		if inside[d.ID] && f.matches(r) {
			r.Folder = d.Name
			result.items = append(result.items, r)
		}
	}
	slices.SortFunc(result.items, func(a, b *memo) int {
		switch {
		case a.Recorded != nil && b.Recorded != nil:
			if v := b.Recorded.Compare(*a.Recorded); v != 0 {
				return v
			}
		case a.Recorded != nil:
			return -1
		case b.Recorded != nil:
			return 1
		}
		return cmp.Or(cmp.Compare(a.Title, b.Title), cmp.Compare(a.ID, b.ID))
	})
	if f.id != "" && len(result.items) == 0 {
		return library{}, errors.New("no matching recording")
	}
	if f.limit > 0 {
		result.items = result.items[:min(f.limit, len(result.items))]
	}
	for _, r := range result.items {
		keep[r.FolderID] = true
	}
	for i := len(l.folders) - 1; i >= 0; i-- {
		if d := l.folders[i]; keep[d.ID] {
			keep[d.Parent] = true
		}
	}
	for _, d := range l.folders {
		if keep[d.ID] {
			result.folders = append(result.folders, d)
		}
	}
	return result, nil
}

type node struct {
	folder
	item     *memo
	children []*node
	count    int
}

func (l library) outline() *node {
	root := &node{}
	dirs := map[string]*node{"": root}
	for _, d := range l.folders {
		n := &node{folder: d}
		dirs[d.ID] = n
		p := dirs[d.Parent]
		p.children = append(p.children, n)
	}
	for _, r := range l.items {
		d := dirs[r.FolderID]
		d.children = append(d.children, &node{folder: folder{ID: r.ID, Name: r.Title, Parent: d.ID}, item: r})
		d.count++
	}
	for i := len(l.folders) - 1; i >= 0; i-- {
		d := l.folders[i]
		dirs[d.Parent].count += dirs[d.ID].count
	}
	return root
}
