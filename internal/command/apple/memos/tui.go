package memos

import (
	"fmt"
	"strings"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	lip "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/spf13/cobra"

	"go.octolab.org/toolset/indexit/internal/terminal"
)

var (
	accent   = lip.NewStyle().Foreground(lip.Color("#FF987A")).Bold(true)
	muted    = lip.NewStyle().Foreground(lip.Color("#A1B4C5"))
	ready    = lip.NewStyle().Foreground(lip.Color("#74DCC9"))
	selected = lip.NewStyle().Foreground(lip.Color("#182330")).Background(lip.Color("#FFD29C")).Bold(true)
	views    = []string{"Folders", "Latest", "Local", "Missing"}
)

type line struct {
	n     *node
	depth int
}

type browser struct {
	lib                              library
	root                             *node
	rows                             []line
	marked, folded                   map[string]bool
	query, target, message           string
	searching, reading, demo, audio  bool
	width, height, pos, view, scroll int
	export                           []*memo
}

func browse(c *cobra.Command, l library, demo bool, o output) error {
	dest := o.dir
	if dest == "" {
		dest = "stdout"
	}
	mode := o.format
	if o.pair {
		mode += " + audio"
	}
	m := &browser{lib: l, root: l.outline(), demo: demo, audio: o.audio(), target: mode + " → " + terminal.Clean(dest), marked: map[string]bool{}, folded: map[string]bool{}}
	m.rebuild()
	_, err := tea.NewProgram(m, tea.WithContext(c.Context()), tea.WithOutput(c.ErrOrStderr()), tea.WithoutSignalHandler()).Run()
	if err != nil || len(m.export) == 0 {
		return err
	}
	return o.write(c.Context(), c.OutOrStdout(), l.root, m.export)
}

func (m *browser) Init() tea.Cmd { return nil }

func (m *browser) flat() bool { return m.query != "" || m.view != 0 }

func (m *browser) rebuild() {
	m.rows = nil
	if m.flat() {
		for _, r := range m.lib.items {
			if m.view == 2 && r.Availability != "local" || m.view == 3 && r.Availability != "missing" || !strings.Contains(strings.ToLower(r.Title), strings.ToLower(m.query)) {
				continue
			}
			m.rows = append(m.rows, line{&node{folder: folder{ID: r.ID}, item: r}, 0})
		}
	} else {
		var walk func(*node, int)
		walk = func(n *node, d int) {
			for _, child := range n.children {
				m.rows = append(m.rows, line{child, d})
				if !m.folded[child.ID] {
					walk(child, d+1)
				}
			}
		}
		walk(m.root, 0)
	}
	m.pos = min(m.pos, max(0, len(m.rows)-1))
}

func (m *browser) current() *node {
	if len(m.rows) == 0 {
		return nil
	}
	return m.rows[m.pos].n
}

func (m *browser) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch k := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = k.Width, k.Height
	case tea.PasteMsg:
		if m.searching {
			m.query += terminal.Clean(k.Content)
			m.pos = 0
			m.rebuild()
		}
	case tea.KeyPressMsg:
		return m, m.key(k)
	}
	return m, nil
}

func (m *browser) key(k tea.KeyPressMsg) tea.Cmd {
	key := k.String()
	m.message = ""
	if key == "ctrl+c" {
		return tea.Quit
	}
	if m.searching {
		switch key {
		case "enter":
			m.searching = false
			return nil
		case "esc":
			m.searching = false
			m.query = ""
		case "backspace":
			_, size := utf8.DecodeLastRuneInString(m.query)
			m.query = m.query[:len(m.query)-size]
		default:
			m.query += terminal.Clean(k.Text)
		}
		m.pos = 0
		m.rebuild()
		return nil
	}
	n := m.current()
	switch key {
	case "q":
		return tea.Quit
	case " ", "space":
		if n != nil && n.item != nil {
			if m.audio && n.item.Availability != "local" {
				m.message = "Audio unavailable · select Local"
				return nil
			}
			if m.marked[n.ID] {
				delete(m.marked, n.ID)
			} else {
				m.marked[n.ID] = true
			}
		}
		return nil
	case "e":
		for _, r := range m.lib.items {
			if m.marked[r.ID] {
				m.export = append(m.export, r)
			}
		}
		if len(m.export) == 0 && n != nil && n.item != nil {
			if m.audio && n.item.Availability != "local" {
				m.message = "Audio unavailable · select Local"
				return nil
			}
			m.export = []*memo{n.item}
		}
		if len(m.export) > 0 {
			return tea.Quit
		}
		m.message = "Choose a recording first"
		return nil
	}
	if m.reading {
		switch key {
		case "esc", "enter", "left", "h":
			m.reading = false
			m.scroll = 0
		case "down", "j":
			m.scroll = min(m.scroll+1, max(0, len(m.detail())-max(1, m.height-6)))
		case "up", "k":
			m.scroll = max(0, m.scroll-1)
		}
		return nil
	}
	switch key {
	case "/":
		m.searching = true
	case "esc":
		m.query = ""
		m.view = 0
		m.pos = 0
		m.rebuild()
	case "tab", "1", "2", "3", "4":
		if key == "tab" {
			m.view = (m.view + 1) % len(views)
		} else {
			m.view = int(key[0] - '1')
		}
		m.pos = 0
		m.rebuild()
	case "home", "g":
		m.pos = 0
	case "end", "G":
		m.pos = max(0, len(m.rows)-1)
	case "up", "k":
		m.pos = max(0, m.pos-1)
	case "down", "j":
		m.pos = min(max(0, len(m.rows)-1), m.pos+1)
	case "left", "h":
		if n == nil || m.flat() {
			break
		}
		if n.item == nil && !m.folded[n.ID] {
			m.folded[n.ID] = true
			m.rebuild()
		} else {
			for i := m.pos - 1; i >= 0; i-- {
				if m.rows[i].n.ID == n.Parent {
					m.pos = i
					break
				}
			}
		}
	case "enter", "right", "l":
		if n == nil {
			break
		}
		if n.item != nil {
			m.reading = true
			break
		}
		m.folded[n.ID] = key == "enter" && !m.folded[n.ID]
		m.rebuild()
	}
	return nil
}

func fit(s string, w int) string {
	s = ansi.Truncate(s, w, "…")
	return s + strings.Repeat(" ", max(0, w-ansi.StringWidth(s)))
}

func (m *browser) row(i, w int) string {
	if i >= len(m.rows) {
		if i == 0 {
			return muted.Render(" No matches")
		}
		return ""
	}
	row := m.rows[i]
	n := row.n
	icon, label, tail, style := "▾", terminal.Clean(n.Name), fmt.Sprint(n.count), accent
	if m.folded[n.ID] {
		icon = "▸"
	}
	if r := n.item; r != nil {
		icon, label, tail, style = "○", terminal.Clean(r.Title), r.length(), lip.NewStyle()
		if r.Availability == "missing" {
			icon, style = "!", muted
		}
		if m.marked[n.ID] {
			icon, style = "✓", ready
		}
	}
	prefix := " " + strings.Repeat("  ", min(row.depth, w/6)) + icon + " "
	s := fit(prefix+label, max(1, w-ansi.StringWidth(tail)-2)) + " " + tail + " "
	if i == m.pos {
		return selected.Render("›" + s[1:])
	}
	return style.Render(s)
}

func (m *browser) detailWidth() int {
	if m.width >= 78 && !m.reading {
		return m.width - min(53, m.width*46/100) - 5
	}
	return max(1, m.width)
}

func (m *browser) detail() []string {
	n := m.current()
	if n == nil {
		return nil
	}
	if n.item == nil {
		lines := []string{accent.Render(terminal.Clean(n.Name)), fmt.Sprintf("%d recordings", n.count), muted.Render(n.ID), ""}
		var longest float64
		for _, c := range n.children {
			if c.item != nil {
				longest = max(longest, c.item.Duration)
			}
		}
		for _, c := range n.children {
			if c.item == nil || len(lines) > m.height {
				continue
			}
			size := 0
			if c.item.Duration > 0 {
				size = min(12, int(12*(c.item.Duration/longest)))
			}
			lines = append(lines, ready.Render(strings.Repeat("━", size))+muted.Render(strings.Repeat("┄", 12-size))+" "+c.item.length()+"  "+terminal.Clean(c.Name))
		}
		return lines
	}
	var lines []string
	for i, line := range strings.Split(n.item.detail(), "\n") {
		for _, part := range strings.Split(ansi.Hardwrap(terminal.Clean(line), m.detailWidth(), true), "\n") {
			switch i {
			case 0:
				part = accent.Render(part)
			case 1:
				part = muted.Render(part)
			case 2:
				part = ready.Render(part)
			}
			lines = append(lines, part)
		}
	}
	return lines
}

func (m *browser) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	return v
}

func (m *browser) render() string {
	w, h := m.width, m.height
	if w < 34 || h < 10 {
		return "Resize to 34 × 10 or larger · q"
	}
	title := " VOICE MEMOS"
	if m.demo {
		title += " / DEMO"
	}
	header := accent.Render(title) + ready.Render(fmt.Sprintf("  %d marked", len(m.marked))) + muted.Render(fmt.Sprintf("  %d total   %s", len(m.lib.items), m.target))
	var tabs string
	for i, label := range views {
		name := fmt.Sprintf(" %d %s ", i+1, label)
		if w < 46 && m.view != i {
			name = fmt.Sprintf(" %d ", i+1)
		}
		if i == m.view {
			tabs += selected.Render(name)
		} else {
			tabs += muted.Render(name)
		}
	}
	filter := " / Search titles"
	if m.query != "" || m.searching {
		filter = " / " + m.query
		if m.searching {
			filter += "▏"
		}
	}
	rule := muted.Render(strings.Repeat("─", w))
	lines := []string{fit(header, w), fit(tabs, w), fit(ready.Render(filter), w), rule}
	rows := h - 6
	detail := m.detail()
	shift := min(m.scroll, max(0, len(detail)-rows))
	offset := min(max(0, m.pos-rows/2), max(0, len(m.rows)-rows))
	for i := range rows {
		b := ""
		if j := i + shift; j < len(detail) {
			b = detail[j]
		}
		switch {
		case m.reading:
			lines = append(lines, fit(b, w))
		case w >= 78:
			left := w - m.detailWidth() - 5
			lines = append(lines, fit(m.row(i+offset, left), left)+muted.Render("  │  ")+fit(b, m.detailWidth()))
		default:
			lines = append(lines, fit(m.row(i+offset, w), w))
		}
	}
	keys := "↑↓ move  ↵ open  Tab view  / find  space mark  e export  q quit"
	if w < 66 {
		keys = "↵ open / find ␣ mark e export q"
	}
	if m.reading {
		keys = "↑↓ scroll  esc back  ␣ mark  e export  q quit"
	}
	if m.searching {
		keys = "↵ accept  esc clear"
	}
	if m.message != "" {
		keys = m.message
	}
	lines = append(lines, rule, fit(ready.Render(" "+keys), w))
	return strings.Join(lines, "\n")
}
