package reminders

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"
)

var noon = time.Date(2026, 12, 24, 12, 0, 0, 0, time.FixedZone("MSK", 3*3600))

func run(t *testing.T, args ...string) (string, error) {
	t.Helper()
	c := New()
	c.SilenceUsage = true
	var out, diag bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&diag)
	c.SetArgs(append(args, "--demo"))
	err := c.ExecuteContext(t.Context())
	return out.String(), err
}

func TestTree(t *testing.T) {
	out, err := run(t, "tree", "-d", "-L", "2")
	require.NoError(t, err)
	require.Equal(t, "Reminders\n├── iCloud/\n│   ├── Archive/\n│   ├── Field/\n│   └── Studio/\n└── On My Mac/\n    └── Studio/\n", out)
	out, err = run(t, "lists", "-f", "tsv")
	require.NoError(t, err)
	require.Contains(t, out, "empty\tArchive\tiCloud\tcloud")
	out, err = run(t, "tree", "-f", "jsonl", "--status", "done")
	require.NoError(t, err)
	require.Equal(t, 4, strings.Count(out, "\n"))
	require.Contains(t, out, `"type":"context"`)
	require.NotContains(t, out, "Print the atlas")
	require.Contains(t, out, `"parent":"r1"`)
	s := sample(noon)
	s.Lists = append(s.Lists, entry{ID: "nested", Parent: "trip", Name: "Sub"})
	s.Items[3].Parent = "nested"
	root, err := s.tree(filters{list: "trip"}, noon)
	require.NoError(t, err)
	require.Equal(t, 2, root.count)
	require.Equal(t, "nested", root.items()[0].ListID)
	root, err = s.tree(filters{list: "nested"}, noon)
	require.NoError(t, err)
	var rows bytes.Buffer
	require.NoError(t, printRows(&rows, root, "tsv", true))
	require.Equal(t, "nested\tSub\tiCloud\ttrip\n", rows.String())
	rows.Reset()
	require.NoError(t, printTree(&rows, root, "text", true, false, 0))
	require.Contains(t, rows.String(), "Field/")
	for _, parent := range []string{"missing", "r1", "r2", "cloud", ""} {
		s := sample(noon)
		s.Items[0].Parent = parent
		_, err = s.tree(filters{}, noon)
		require.Error(t, err)
	}
	s.Items[0].ID = "desk"
	_, err = s.tree(filters{}, noon)
	require.Error(t, err)
}

func TestFilters(t *testing.T) {
	for _, tc := range []struct {
		f    filters
		want string
	}{
		{filters{}, "r5 r4 r1 r2 r3 r6"},
		{filters{account: "iCloud", list: "Studio", status: "open"}, "r1 r2"},
		{filters{list: "desk", limit: 1}, "r6"},
		{filters{query: "ПЛЁ", flagged: true}, "r4"},
		{filters{priority: "medium"}, "r2"},
		{filters{due: "today"}, "r1 r2"},
		{filters{due: "overdue"}, "r4"},
		{filters{due: "tomorrow"}, "r5"},
		{filters{due: "2026-12-23"}, "r4 r3"},
		{filters{due: "none"}, "r6"},
		{filters{status: "done", due: "overdue"}, ""},
		{filters{due: "scheduled", limit: 3}, "r5 r4 r1"},
	} {
		root, err := sample(noon).tree(tc.f, noon)
		require.NoError(t, err)
		var ids []string
		for _, r := range root.items() {
			ids = append(ids, r.ID)
		}
		require.Equal(t, tc.want, strings.Join(ids, " "))
	}
	for _, args := range [][]string{{"list", "--list", "Studio"}, {"list", "--account", "missing"}, {"list", "--priority", "2"}, {"list", "--due", "2026-02-29"}, {"list", "--status", ""}, {"list", "--limit", "-1"}, {"export", "--id", ""}, {"show"}, {"show", "--id", "missing"}, {"export", "-o", ""}, {"tree", "--timeout", "-1s"}, {"tree", "--query", ""}, {"export", "--list", ""}} {
		out, err := run(t, args...)
		require.Error(t, err)
		require.Empty(t, out)
	}
}

func TestLocalDate(t *testing.T) {
	for _, tc := range []struct {
		due, allDay, want string
		late              bool
	}{
		{"2026-12-23T21:00:00Z", "2026-12-24", "2026-12-24", false},
		{"2026-12-23T21:00:00Z", "", "2026-12-24T00:00:00+03:00", true},
		{"2026-12-24T08:59:00Z", "2026-12-24", "2026-12-24T11:59:00+03:00", true},
		{"2026-12-24T09:00:00Z", "", "2026-12-24T12:00:00+03:00", false},
		{"", "", "", false},
	} {
		r := reminder{DueAt: tc.due, AllDay: tc.allDay, Alert: "2026-12-21T09:00:00Z"}
		require.NoError(t, r.normalize(noon.Location()))
		require.Equal(t, tc.want, r.Due)
		require.Equal(t, tc.late, r.matchesDue("overdue", noon))
		r.Completed = true
		require.False(t, r.matchesDue("overdue", noon))
	}
}

func TestDueAcrossLocalMidnight(t *testing.T) {
	before := time.Date(2026, 12, 31, 23, 59, 0, 0, noon.Location())
	after := before.Add(time.Minute)
	r := reminder{AllDay: "2026-12-31", Alert: "2026-12-30T15:00:00Z"}
	require.NoError(t, r.normalize(before.Location()))
	require.True(t, r.matchesDue("today", before))
	require.False(t, r.matchesDue("overdue", before))
	require.True(t, r.matchesDue("overdue", after))

	// The same UTC day spans two local calendar dates.
	r = reminder{DueAt: "2026-12-31T21:15:00Z"}
	require.NoError(t, r.normalize(before.Location()))
	require.True(t, r.matchesDue("tomorrow", before))
	require.True(t, r.matchesDue("today", after))
	require.False(t, r.matchesDue("overdue", after))
	require.True(t, r.matchesDue("overdue", after.Add(16*time.Minute)))
}

func TestExport(t *testing.T) {
	out, err := run(t, "show", "--id", "r2")
	require.NoError(t, err)
	require.Contains(t, out, "Verify the lighthouse")
	require.NotContains(t, out, "paper stock")
	out, err = run(t, "list", "--id", "r2")
	require.NoError(t, err)
	require.NotContains(t, out, "Verify")
	out, err = run(t, "export", "--status", "done")
	require.NoError(t, err)
	var row reminder
	require.NoError(t, json.Unmarshal([]byte(out), &row))
	require.Equal(t, "r3", row.ID)
	require.Equal(t, "r1", row.Parent)
	require.True(t, row.Completed)
	require.NotEmpty(t, row.Body)
	out, err = run(t, "export", "--id", "r3", "-f", "markdown", "--frontmatter=false")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(out, "- [x] Send proof"))
	dir := filepath.Join(t.TempDir(), "test")
	out, err = run(t, "export", "--query", "atlas", "-o", dir)
	require.NoError(t, err)
	require.Empty(t, out)
	files, err := filepath.Glob(dir + "/*.md")
	require.NoError(t, err)
	require.Len(t, files, 2)
	for _, file := range files {
		info, err := os.Stat(file)
		require.NoError(t, err)
		require.Equal(t, os.FileMode(0600), info.Mode().Perm())
		b, err := os.ReadFile(file)
		require.NoError(t, err)
		require.Contains(t, string(b), "---\nsource: apple-reminders\nid:")
	}
	_, err = run(t, "export", "--query", "atlas", "-o", dir)
	require.ErrorIs(t, err, os.ErrExist)
}

func TestBrowser(t *testing.T) {
	root, err := sample(noon).tree(filters{}, noon)
	require.NoError(t, err)
	m := &browser{root: root, now: noon, folded: map[string]bool{}, marked: map[string]bool{}, width: 100, height: 20}
	m.rebuild()
	key := func(r rune) { m.key(tea.KeyPressMsg{Code: r}) }
	key('4')
	require.Equal(t, "r4", m.current().ID)
	key(' ')
	key('1')
	key('/')
	m.Update(tea.PasteMsg{Content: "atlas"})
	require.Len(t, m.rows, 2)
	key(tea.KeyEnter)
	key(tea.KeyEnter)
	require.True(t, m.reading)
	for w := 34; w < 125; w++ {
		m.width = w
		v := m.render()
		require.Contains(t, v, "Confirm the final")
		lines := strings.Split(v, "\n")
		require.Len(t, lines, m.height)
		for _, line := range lines {
			require.Equal(t, w, ansi.StringWidth(line))
		}
	}
	key('e')
	require.Len(t, m.export, 1)
	require.Equal(t, "r4", m.export[0].ID)
}

func TestMarkdownTitle(t *testing.T) {
	var b bytes.Buffer
	r := reminder{Title: "**proof** ![alt](url) <b>", Body: "**notes**"}
	require.NoError(t, (output{front: true, format: "markdown"}).write(&b, r))
	require.Contains(t, b.String(), `title: "**proof** ![alt](url) \u003cb\u003e"`)
	require.Contains(t, b.String(), `- [ ] \*\*proof\*\* !\[alt\](url) \<b\>`)
	require.Contains(t, b.String(), "**notes**")
}

func TestLoading(t *testing.T) {
	m := &browser{width: 90, height: 20, now: noon}
	_, cmd := m.Update(tick(noon.Add(65 * time.Second)))
	require.NotNil(t, cmd)
	require.Contains(t, m.render(), "01:05")
	_, cmd = m.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	require.Nil(t, cmd)
	_, cmd = m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	require.NotNil(t, cmd)
	_, cmd = m.Update(loaded{err: os.ErrPermission})
	require.ErrorIs(t, m.loadErr, os.ErrPermission)
	require.NotNil(t, cmd)
}
