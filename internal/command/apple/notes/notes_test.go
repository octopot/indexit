package notes

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/stretchr/testify/require"

	"go.octolab.org/toolset/indexit/internal/terminal"
)

func run(t *testing.T, args ...string) (string, string, error) {
	t.Helper()
	c := New()
	var out, diag bytes.Buffer
	c.SetOut(&out)
	c.SetErr(&diag)
	c.SilenceUsage = true
	c.SetArgs(append(args, "--demo"))
	err := c.ExecuteContext(t.Context())
	return out.String(), diag.String(), err
}

func TestTree(t *testing.T) {
	out, _, err := run(t, "tree", "-d", "-L", "2")
	require.NoError(t, err)
	require.Equal(t, "Notes\n├── iCloud/\n│   ├── Archive/\n│   └── Studio/\n└── On My Mac/\n    └── Desk/\n", out)
	out, _, err = run(t, "tree", "--folder", "Studio", "--query", "мар", "-f", "jsonl")
	require.NoError(t, err)
	require.Equal(t, 4, strings.Count(out, "\n"))
	require.Contains(t, out, `"parent":"field"`)
	require.NotContains(t, out, "Beacon")
	for _, l := range []library{
		{Groups: []group{{"x", "x", ""}}},
		{Groups: []group{{"x", "y", ""}}},
		{Notes: []note{{ID: "z", FolderID: "x"}}},
	} {
		_, err := l.tree(filters{})
		require.Error(t, err)
	}
}

func TestList(t *testing.T) {
	out, _, err := run(t, "list", "--account", "local", "--limit", "1", "--query", "beacon", "-f", "tsv")
	require.NoError(t, err)
	require.Equal(t, "n4\tBeacon\tOn My Mac/Desk\n", out)
	out, _, err = run(t, "list", "--id", "n2")
	require.NoError(t, err)
	require.NotContains(t, out, "North pier")
	require.Contains(t, out, `"folder":"Studio/Field notes"`)
	for _, flags := range [][]string{{"--limit", "-1"}, {"--id", "missing"}, {"-f", "csv"}} {
		_, _, err = run(t, append([]string{"list"}, flags...)...)
		require.Error(t, err)
	}
}

func TestExport(t *testing.T) {
	out, diag, err := run(t, "export")
	require.NoError(t, err)
	require.Contains(t, diag, "1 protected")
	require.Equal(t, 6, strings.Count(out, "\n"))
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		var v map[string]any
		require.NoError(t, json.Unmarshal([]byte(line), &v))
		if v["locked"] == true {
			require.Empty(t, v["title"])
			require.NotContains(t, v, "html")
			require.NotContains(t, v, "text")
		} else {
			require.NotEmpty(t, v["html"])
			require.NotEmpty(t, v["text"])
		}
	}
	out, _, err = run(t, "export", "--id", "n2", "-f", "markdown", "--frontmatter=false")
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(out, "# Beacon"))
	dir := filepath.Join(t.TempDir(), "new")
	out, _, err = run(t, "export", "--query", "Beacon", "-o", dir)
	require.NoError(t, err)
	require.Empty(t, out)
	paths, err := filepath.Glob(dir + "/Beacon-*.md")
	require.NoError(t, err)
	require.Len(t, paths, 2)
	for _, path := range paths {
		info, err := os.Stat(path)
		require.NoError(t, err)
		require.Equal(t, os.FileMode(0600), info.Mode().Perm())
		body, err := os.ReadFile(path)
		require.NoError(t, err)
		require.Contains(t, string(body), "---\nsource: apple-notes")
		require.Contains(t, string(body), "\n---\n\n# Beacon")
	}
	_, _, err = run(t, "export", "--query", "Beacon", "-o", dir)
	require.ErrorIs(t, err, os.ErrExist)
}

func TestBrowser(t *testing.T) {
	m := &browser{ctx: t.Context(), src: source{true}, folded: map[string]bool{}, marked: map[string]bool{}, width: 100, height: 20}
	var l library
	require.NoError(t, m.src.read(t.Context(), &l))
	root, err := l.tree(filters{})
	require.NoError(t, err)
	m.root = root
	m.rebuild()
	key := func(r rune) tea.Cmd {
		k := tea.KeyPressMsg{Code: r}
		if r >= 32 && r < 127 {
			k.Text = string(r)
		}
		return m.key(k)
	}
	key(tea.KeyEnter)
	require.Len(t, m.rows, 4)
	for _, r := range "/Be" {
		key(r)
	}
	m.Update(tea.PasteMsg{Content: "acon"})
	require.Equal(t, "Beacon", m.query)
	m.width = 36
	require.Contains(t, m.render(), "n2  iCloud")
	require.Len(t, m.rows, 2)
	key(tea.KeyEnter)
	cmd := key(tea.KeyEnter)
	require.NotNil(t, cmd)
	m.Update(cmd())
	for _, w := range []int{36, 84, 110} {
		m.width = w
		view := m.render()
		require.Contains(t, view, "North pier")
		require.Equal(t, m.height, strings.Count(view, "\n")+1)
		for _, line := range strings.Split(view, "\n") {
			require.Equal(t, w, ansi.StringWidth(line))
		}
	}
	key(' ')
	key(tea.KeyEsc)
	key('j')
	key('e')
	require.Len(t, m.export, 1)
	require.Equal(t, "n2", m.export[0].ID)
	require.Equal(t, "a [31m b", terminal.Clean("a\x1b[31m\tb"))
}

func TestConsistency(t *testing.T) {
	s := source{true}
	var lib library
	require.NoError(t, s.read(t.Context(), &lib))
	row := lib.Notes[0]
	row.FolderID = "moved"
	_, err := s.bodies(t.Context(), []note{row})
	require.Error(t, err)
	row = lib.Notes[0]
	row.Modified = "changed"
	_, err = s.bodies(t.Context(), []note{row})
	require.Error(t, err)
}

func TestEmptySelection(t *testing.T) {
	for _, flag := range []string{"--account", "--query", "--id", "--folder", "--output"} {
		out, _, err := run(t, "export", flag, "")
		require.Error(t, err)
		require.Empty(t, out)
	}
}

func TestScopeBeforeLimit(t *testing.T) {
	l := library{
		Groups: []group{{"a", "", "Cloud"}, {"b", "", "Cloud"}, {"c", "", "a"},
			{"x", "a", "Studio"}, {"y", "b", "Studio"}, {"z", "c", "x"}, {"nested", "x", "A/B%"}},
		Notes: []note{{ID: "n1", FolderID: "nested"}, {ID: "n2", FolderID: "y"}, {ID: "n3", FolderID: "z"}},
	}
	for _, f := range []filters{{folder: "Studio", limit: 1}, {account: "Cloud"}, {account: "a", folder: "y"}} {
		_, err := l.tree(f)
		require.Error(t, err, "%+v", f)
	}
	for _, f := range []filters{{account: "a"}, {folder: "x"}, {account: "a", folder: "Studio"}, {folder: "Studio/A%2FB%25"}} {
		root, err := l.tree(f)
		require.NoError(t, err)
		rows := root.notes()
		require.Len(t, rows, 1)
		require.Equal(t, "n1", rows[0].ID)
		require.Equal(t, "Studio/A%2FB%25", rows[0].Folder)
	}
}

func TestReopenPreviewIgnoresOldRead(t *testing.T) {
	m := &browser{ctx: t.Context(), src: source{demo: true}}
	var l library
	require.NoError(t, m.src.read(t.Context(), &l))
	root, err := l.tree(filters{id: "n2"})
	require.NoError(t, err)
	m.root = root
	m.rebuild()
	m.pos = len(m.rows) - 1
	enter := tea.KeyPressMsg{Code: tea.KeyEnter}
	first := m.key(enter)
	m.key(tea.KeyPressMsg{Code: tea.KeyEsc})
	second := m.key(enter)
	m.Update(first())
	require.True(t, m.loading)
	require.Empty(t, m.body)
	m.Update(second())
	require.False(t, m.loading)
	require.Contains(t, m.body, "North pier")
}
