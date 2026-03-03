// Package reminders browses read-only snapshots of Apple Reminders.
package reminders

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"time"

	"go.octolab.org/toolset/indexit/internal/command/selection"
)

type entry struct {
	ID     string `json:"id"`
	Parent string `json:"parent,omitempty"`
	Name   string `json:"name"`
	Color  string `json:"color,omitempty"`
	Emblem string `json:"emblem,omitempty"`
}

type location struct {
	AccountID string `json:"account_id"`
	Account   string `json:"account"`
	ListID    string `json:"list_id"`
	List      string `json:"list"`
}

type reminder struct {
	ID     string `json:"id"`
	Parent string `json:"parent"`
	Title  string `json:"title"`
	location
	Completed   bool   `json:"completed"`
	Flagged     bool   `json:"flagged"`
	Priority    int    `json:"priority"`
	Due         string `json:"due,omitempty"`
	DueAt       string `json:"due_at,omitempty"`
	AllDay      string `json:"allday_due_date,omitempty"`
	Alert       string `json:"remind_me_at,omitempty"`
	CompletedAt string `json:"completed_at,omitempty"`
	Created     string `json:"created,omitempty"`
	Modified    string `json:"modified,omitempty"`
	Body        string `json:"body,omitempty"`
}

type snapshot struct {
	Accounts []entry
	Lists    []entry
	Items    []reminder
}

type node struct {
	entry
	kind         string
	loc          location
	item         *reminder
	children     []*node
	count        int
	ancestorOnly bool
}

type filters struct {
	account, list, id, query, status, due, priority string
	flagged                                         bool
	limit                                           int
}

func (r reminder) priorityName() string {
	switch {
	case r.Priority == 0:
		return "none"
	case r.Priority < 5:
		return "high"
	case r.Priority == 5:
		return "medium"
	default:
		return "low"
	}
}

func (r *reminder) normalize(loc *time.Location) error {
	// The scripting bridge can return both fields for a timed task. Retain
	// the original timestamp even if indistinguishable from a date-only due.
	r.Due = r.AllDay
	if r.AllDay != "" {
		if _, err := time.Parse(time.DateOnly, r.AllDay); err != nil {
			return errors.New("invalid calendar date in Reminders")
		}
	}
	if r.DueAt != "" {
		t, err := time.Parse(time.RFC3339, r.DueAt)
		if err != nil {
			return errors.New("invalid due time in Reminders")
		}
		t = t.In(loc)
		if r.AllDay != t.Format(time.DateOnly) || t.Format(time.TimeOnly) != "00:00:00" {
			r.Due = t.Format(time.RFC3339)
		}
	}
	return nil
}

func (r reminder) matchesDue(filter string, now time.Time) bool {
	if filter == "" {
		return true
	}
	if r.Due == "" {
		return filter == "none"
	}
	day := r.Due[:10]
	switch filter {
	case "today":
		return day == now.Format(time.DateOnly)
	case "tomorrow":
		return day == now.AddDate(0, 0, 1).Format(time.DateOnly)
	case "overdue":
		if r.Completed {
			return false
		}
		if len(r.Due) == 10 {
			return day < now.Format(time.DateOnly)
		}
		t, _ := time.Parse(time.RFC3339, r.Due)
		return t.Before(now)
	case "scheduled":
		return true
	default:
		return day == filter
	}
}

func (f filters) matches(r reminder, now time.Time) bool {
	return (f.id == "" || r.ID == f.id) &&
		(f.status != "open" || !r.Completed) && (f.status != "done" || r.Completed) &&
		(!f.flagged || r.Flagged) && (f.priority == "" || r.priorityName() == f.priority) &&
		strings.Contains(strings.ToLower(r.Title), strings.ToLower(f.query)) && r.matchesDue(f.due, now)
}

func (n *node) walk(fn func(*node)) {
	for _, child := range n.children {
		fn(child)
		child.walk(fn)
	}
}

func (n *node) items() []*reminder {
	var rows []*reminder
	n.walk(func(x *node) {
		if x.item != nil {
			rows = append(rows, x.item)
		}
	})
	return rows
}

// Assemble by ID, then filter in tree order. The tree retains ancestors
// for context, but only matching items can reach list, export or selection.
func (s snapshot) tree(f filters, now time.Time) (*node, error) {
	root := &node{kind: "root"}
	byID := map[string]*node{"": root}
	add := func(n *node) error {
		if byID[n.ID] != nil {
			return errors.New("empty or duplicate Reminders ID")
		}
		byID[n.ID] = n
		return nil
	}
	for _, a := range s.Accounts {
		if err := add(&node{entry: a, kind: "account"}); err != nil {
			return nil, err
		}
	}
	for _, l := range s.Lists {
		if err := add(&node{entry: l, kind: "list"}); err != nil {
			return nil, err
		}
	}
	for i := range s.Items {
		r := &s.Items[i]
		if err := r.normalize(now.Location()); err != nil {
			return nil, err
		}
		if err := add(&node{entry: entry{ID: r.ID, Name: r.Title, Parent: r.Parent}, kind: "reminder", item: r}); err != nil {
			return nil, err
		}
	}
	for _, n := range byID {
		if n == root {
			continue
		}
		p := byID[n.Parent]
		if p == nil || (n.kind == "account") != (p == root) || (n.kind == "list" && p.item != nil) || (n.item != nil && p.kind == "account") {
			return nil, errors.New("missing or invalid Reminders parent, refresh and retry")
		}
		p.children = append(p.children, n)
	}
	for _, n := range byID {
		slices.SortFunc(n.children, func(a, b *node) int {
			return cmp.Or(cmp.Compare(a.kind, b.kind), cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.ID, b.ID))
		})
	}
	accounts := make([]selection.Choice, 0, len(root.children))
	for _, a := range root.children {
		accounts = append(accounts, selection.Choice{ID: a.ID, Name: a.Name})
	}
	account, err := selection.Resolve(accounts, f.account, "account")
	if err != nil {
		return nil, err
	}
	var lists []selection.Choice
	visited := 1
	root.walk(func(n *node) {
		visited++
		n.loc = byID[n.Parent].loc
		switch n.kind {
		case "account":
			n.loc.Account, n.loc.AccountID = n.Name, n.ID
		case "list":
			n.loc.List, n.loc.ListID = n.Name, n.ID
			if account == "" || n.loc.AccountID == account {
				lists = append(lists, selection.Choice{ID: n.ID, Name: n.Name})
			}
		default:
			n.item.location = n.loc
		}
	})
	if visited != len(byID) {
		return nil, errors.New("cycle in Reminders containers")
	}
	list, err := selection.Resolve(lists, f.list, "list")
	if err != nil {
		return nil, err
	}
	keepEmpty := f.id == "" && f.query == "" && !f.flagged && f.due == "" && f.priority == "" && f.limit == 0 && (f.status == "" || f.status == "all")
	count := 0
	var prune func(*node, bool) bool
	prune = func(n *node, inside bool) bool {
		if account != "" && n.loc.AccountID != account {
			return false
		}
		inside = inside || n.ID == list
		n.ancestorOnly = !inside
		if n.item != nil {
			if inside && f.matches(*n.item, now) && (f.limit == 0 || count < f.limit) {
				n.count = 1
				count++
			} else {
				n.item = nil
				n.kind = "context"
				n.Name = "[parent reminder]"
			}
		}
		n.children = slices.DeleteFunc(n.children, func(c *node) bool {
			if !prune(c, inside) {
				return true
			}
			n.count += c.count
			return false
		})
		return n.count > 0 || len(n.children) > 0 || keepEmpty && inside && n.kind != "context"
	}
	root.children = slices.DeleteFunc(root.children, func(c *node) bool { return !prune(c, list == "") })
	root.count = count
	if f.id != "" && count == 0 {
		return nil, errors.New("no matching reminder ID")
	}
	return root, nil
}
