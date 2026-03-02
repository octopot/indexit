package notes

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"go.octolab.org/toolset/indexit/internal/command/selection"
	"go.octolab.org/toolset/indexit/internal/terminal"
)

type filters struct {
	account, folder, query, id string
	limit                      int
}

type node struct {
	group
	item     *note
	children []*node
	count    int
}

func (n *node) label() string {
	if n.item != nil && n.item.Locked {
		return "[protected]"
	}
	if n.Name == "" {
		return "(untitled)"
	}
	return terminal.Clean(n.Name)
}

func match(text, query string) bool {
	return strings.Contains(strings.ToLower(text), strings.ToLower(query))
}

// Build once by ID so identical names and empty folders survive.
func (l library) tree(f filters) (*node, error) {
	root := &node{}
	groups := map[string]*node{"": root}
	for _, g := range l.Groups {
		if groups[g.ID] != nil {
			return nil, errors.New("duplicate Notes folder ID")
		}
		groups[g.ID] = &node{group: g}
	}
	for _, g := range l.Groups {
		p := groups[g.Parent]
		if p == nil {
			return nil, errors.New("missing Notes parent")
		}
		p.children = append(p.children, groups[g.ID])
	}
	seen := map[string]bool{}
	for i := range l.Notes {
		n := &l.Notes[i]
		parent := groups[n.FolderID]
		if parent == nil || parent.Parent == "" || groups[n.ID] != nil || seen[n.ID] {
			return nil, errors.New("inconsistent Notes catalog, retry")
		}
		seen[n.ID] = true
		if n.Locked {
			n.Title = ""
		}
		parent.children = append(parent.children, &node{group: group{ID: n.ID, Name: n.Title, Parent: n.FolderID}, item: n})
	}
	accountID, folderID, err := root.scope(f, len(groups))
	if err != nil {
		return nil, err
	}
	root.filter(f, accountID, folderID)
	if f.id != "" && root.count == 0 {
		return nil, errors.New("no matching note ID")
	}
	return root, nil
}

// Resolve names against all containers before filtering or limiting notes.
// Every group must be reachable from an account.
func (root *node) scope(f filters, groups int) (string, string, error) {
	accounts := make([]selection.Choice, 0, len(root.children))
	for _, a := range root.children {
		accounts = append(accounts, selection.Choice{ID: a.ID, Name: a.Name})
	}
	accountID, err := selection.Resolve(accounts, f.account, "account")
	if err != nil {
		return "", "", err
	}
	var folders []selection.Choice
	visited := 1
	var locate func(*node, group, string)
	locate = func(n *node, account group, path string) {
		if item := n.item; item != nil {
			item.Account, item.AccountID, item.Folder = account.Name, account.ID, path
			return
		}
		visited++
		if n.Parent != "" {
			if path != "" {
				path += "/"
			}
			path += strings.ReplaceAll(strings.ReplaceAll(n.Name, "%", "%25"), "/", "%2F")
			if accountID == "" || accountID == account.ID {
				folders = append(folders, selection.Choice{ID: n.ID, Name: path})
			}
		}
		for _, child := range n.children {
			locate(child, account, path)
		}
	}
	for _, a := range root.children {
		locate(a, a.group, "")
	}
	if visited != groups {
		return "", "", errors.New("cycle in Notes folders")
	}
	folderID, err := selection.Resolve(folders, f.folder, "folder")
	return accountID, folderID, err
}

func (root *node) filter(f filters, accountID, folderID string) {
	count := 0
	var walk func(*node, bool) bool
	walk = func(n *node, inFolder bool) bool {
		if item := n.item; item != nil {
			if !inFolder || (f.id != "" && f.id != item.ID) || !match(item.Title, f.query) || (f.limit > 0 && count >= f.limit) {
				return false
			}
			count++
			n.count = 1
			return true
		}
		if n != root && n.Parent == "" && accountID != "" && n.ID != accountID {
			return false
		}
		inFolder = inFolder || n.ID == folderID
		slices.SortStableFunc(n.children, func(a, b *node) int {
			if (a.item == nil) != (b.item == nil) {
				if a.item == nil {
					return -1
				}
				return 1
			}
			if cmp := strings.Compare(strings.ToLower(a.label()), strings.ToLower(b.label())); cmp != 0 {
				return cmp
			}
			return strings.Compare(a.ID, b.ID)
		})
		keep := n.children[:0]
		for _, c := range n.children {
			if walk(c, inFolder) {
				keep = append(keep, c)
				n.count += c.count
			}
		}
		n.children = keep
		return len(keep) > 0 || (inFolder && f.query == "" && f.id == "" && f.limit == 0)
	}
	walk(root, false)
}

func (n *node) notes() []note {
	list := make([]note, 0, n.count)
	var visit func(*node)
	visit = func(x *node) {
		if x.item != nil {
			list = append(list, *x.item)
			return
		}
		for _, c := range x.children {
			visit(c)
		}
	}
	visit(n)
	return list
}

func printTree(w io.Writer, root *node, format string, depth int, dirs, ids bool) error {
	enc := json.NewEncoder(w)
	var visit func(*node, string, int) error
	visit = func(p *node, prefix string, d int) error {
		if depth > 0 && d > depth {
			return nil
		}
		for i, c := range p.children {
			if dirs && c.item != nil {
				break
			}
			edge, next := "├── ", "│   "
			if i == len(p.children)-1 || (dirs && p.children[i+1].item != nil) {
				edge, next = "└── ", "    "
			}
			kind, name := "note", c.label()
			if c.item == nil {
				kind = "folder"
				if d == 1 {
					kind = "account"
				}
				name += "/"
			}
			if format == "jsonl" {
				if err := enc.Encode(map[string]any{"type": kind, "id": c.ID, "parent": c.Parent, "name": c.label(), "depth": d, "note": c.item}); err != nil {
					return err
				}
			} else {
				if ids {
					name += "  [" + terminal.Clean(c.ID) + "]"
				}
				if _, err := fmt.Fprintln(w, prefix+edge+name); err != nil {
					return err
				}
			}
			if err := visit(c, prefix+next, d+1); err != nil {
				return err
			}
		}
		return nil
	}
	if format != "jsonl" {
		if _, err := fmt.Fprintln(w, "Notes"); err != nil {
			return err
		}
	}
	return visit(root, "", 1)
}
