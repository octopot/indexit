// Package notes reads the local Notes scripting interface without modifying it.
package notes

import (
	"context"
	_ "embed"
	"errors"
	"strings"
	"time"

	"go.octolab.org/toolset/indexit/internal/command/apple/internal/automation"
)

type group struct {
	ID     string `json:"id"`
	Parent string `json:"parent,omitempty"`
	Name   string `json:"name"`
}

type note struct {
	ID        string `json:"id"`
	Account   string `json:"account"`
	AccountID string `json:"account_id"`
	Folder    string `json:"folder"`
	FolderID  string `json:"folder_id"`
	Title     string `json:"title"`
	Created   string `json:"created"`
	Modified  string `json:"modified"`
	Locked    bool   `json:"locked"`
	Shared    bool   `json:"shared"`
}

type library struct {
	Groups []group
	Notes  []note
}

type content struct {
	ID, HTML, Text, Modified, Folder string
	Locked                           bool
}

//go:embed notes.js
var script string

type source struct{ demo bool }

func (s source) read(ctx context.Context, dst any, ids ...string) error {
	if s.demo {
		return demoRead(dst, ids)
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	return automation.Read(ctx, "Notes", script, dst, ids...)
}

func (s source) bodies(ctx context.Context, rows []note) ([]content, error) {
	ids := make([]string, 0, len(rows))
	for _, n := range rows {
		if !n.Locked {
			ids = append(ids, n.ID)
		}
	}
	result := make([]content, len(rows))
	if len(ids) == 0 {
		return result, nil
	}
	var found []content
	if err := s.read(ctx, &found, ids...); err != nil {
		return nil, err
	}
	if len(found) != len(ids) {
		return nil, errors.New("incomplete Notes response")
	}
	for i, n := range rows {
		if n.Locked {
			continue
		}
		b := found[0]
		if b.ID != n.ID || b.Folder != n.FolderID || b.Locked || b.Modified != n.Modified {
			return nil, errors.New("note changed during read, refresh and retry")
		}
		result[i] = b
		found = found[1:]
	}
	return result, nil
}

func demoRead(dst any, ids []string) error {
	const date = "2026-12-21T08:30:00.000Z"
	l := library{Groups: []group{
		{"cloud", "", "iCloud"}, {"work", "cloud", "Studio"}, {"field", "work", "Field notes"}, {"archive", "cloud", "Archive"}, {"local", "", "On My Mac"}, {"desk", "local", "Desk"},
	}}
	items := []struct{ id, folder, title, body string }{
		{"n1", "work", "Winter atlas", "Choose a paper stock and confirm the print run."},
		{"n2", "field", "Beacon", "North pier · 08:15\nFollow the blue trail to the lighthouse.\nPack a 35 mm lens and a tripod."},
		{"n3", "field", "Маршрут", "Маяк → бухта → станция.\nОбратно последним поездом."},
		{"n4", "desk", "Beacon", "Second draft for the exhibition catalogue."},
		{"n5", "work", "", ""},
		{"n6", "work", "Contact sheet", "Print twelve frames.\nMark the horizon in pencil."},
	}
	bodies := map[string]content{}
	for _, x := range items {
		l.Notes = append(l.Notes, note{ID: x.id, FolderID: x.folder, Title: x.title, Created: date, Modified: date, Locked: x.id == "n5", Shared: x.id == "n1"})
		bodies[x.id] = content{ID: x.id, Folder: x.folder, Modified: date, Text: x.title + "\n" + x.body, HTML: "<h1>" + x.title + "</h1><div>" + strings.ReplaceAll(x.body, "\n", "</div><div>") + "</div>"}
	}
	switch v := dst.(type) {
	case *library:
		*v = l
	case *[]content:
		for _, id := range ids {
			*v = append(*v, bodies[id])
		}
	default:
		return errors.New("unknown demo request")
	}
	return nil
}
