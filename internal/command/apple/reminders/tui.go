package reminders

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	tea "charm.land/bubbletea/v2"
	lip "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/spf13/cobra"

	"go.octolab.org/toolset/indexit/internal/terminal"
)

var (
	blue   = lip.NewStyle().Foreground(lip.Color("#77BEFF")).Bold(true)
	green  = lip.NewStyle().Foreground(lip.Color("#6ADAB5"))
	dim    = lip.NewStyle().Foreground(lip.Color("#9BAEC2"))
	orange = lip.NewStyle().Foreground(lip.Color("#FFB36B"))
	focus  = lip.NewStyle().Background(lip.Color("#9AD6FF")).Foreground(lip.Color("#122537")).Bold(true)
	views  = []string{"All", "Open", "Today", "Overdue", "Flagged"}
)

type line struct {
	*node
	depth int
}

type loaded struct {
	root *node
	err  error
}

type tick time.Time

type browser struct {
	load                             tea.Cmd
	loadErr                          error
	elapsed                          time.Duration
	root                             *node
	now                              time.Time
	demo, searching, reading         bool
	rows                             []line
	folded, marked                   map[string]bool
	query, target, message           string
	width, height, pos, scroll, view int
	export                           []*reminder
}

func browse(c *cobra.Command, f filters, demo bool, out output, timeout time.Duration) error {
	ctx, cancel := context.WithCancel(c.Context())
	// Bubble Tea can return while a command is running. Reap osascript
	// before main exits, even when the user quits during the first read.
	var reader sync.WaitGroup
	defer func() { cancel(); reader.Wait() }()
	now := time.Now()
	target := "stdout"
	if out.dir != "" {
		target = terminal.Clean(out.dir)
	}
	m := &browser{now: now, demo: demo, target: out.format + " → " + target, marked: map[string]bool{}, folded: map[string]bool{}}
	result := make(chan loaded, 1)
	reader.Go(func() {
		s, err := read(ctx, demo, "full", "", now, timeout)
		if err != nil {
			result <- loaded{err: err}
			return
		}
		root, err := s.tree(f, now)
		result <- loaded{root: root, err: err}
	})
	m.load = func() tea.Msg { return <-result }
	_, err := tea.NewProgram(m, tea.WithContext(ctx), tea.WithOutput(c.ErrOrStderr()), tea.WithoutSignalHandler()).Run()
	if m.loadErr != nil {
		return m.loadErr
	}
	if err != nil || len(m.export) == 0 {
		return err
	}
	return out.export(c.Context(), c.OutOrStdout(), m.export)
}

func loadingTick() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg { return tick(t) })
}

func (m *browser) Init() tea.Cmd { return tea.Batch(m.load, loadingTick()) }

func (m *browser) match(r *reminder) bool {
	if r == nil || !strings.Contains(strings.ToLower(r.Title), strings.ToLower(m.query)) {
		return false
	}
	switch m.view {
	case 1:
		return !r.Completed
	case 2:
		return r.matchesDue("today", m.now)
	case 3:
		return r.matchesDue("overdue", m.now)
	case 4:
		return r.Flagged
	default:
		return true
	}
}

func (m *browser) flat() bool { return m.query != "" || m.view != 0 }

func (m *browser) rebuild() {
	m.rows = nil
	var add func(*node, int)
	add = func(n *node, d int) {
		for _, child := range n.children {
			if !m.flat() || m.match(child.item) {
				m.rows = append(m.rows, line{child, d})
			}
			if m.flat() || !m.folded[child.ID] {
				add(child, d+1)
			}
		}
	}
	add(m.root, 0)
	m.pos = min(m.pos, max(0, len(m.rows)-1))
}

func (m *browser) current() *node {
	if len(m.rows) == 0 {
		return nil
	}
	return m.rows[m.pos].node
}

func (m *browser) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch k := msg.(type) {
	case loaded:
		m.root, m.loadErr = k.root, k.err
		if m.loadErr != nil {
			return m, tea.Quit
		}
		m.rebuild()
	case tick:
		if m.root == nil {
			m.elapsed = time.Time(k).Sub(m.now)
			return m, loadingTick()
		}
	case tea.WindowSizeMsg:
		m.width, m.height = k.Width, k.Height
	case tea.PasteMsg:
		if m.searching {
			m.query += terminal.Clean(k.Content)
			m.pos = 0
			m.rebuild()
		}
	case tea.KeyPressMsg:
		if m.root == nil {
			if k.String() == "q" || k.String() == "ctrl+c" || k.String() == "esc" {
				return m, tea.Quit
			}
			return m, nil
		}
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
			q := []rune(m.query)
			m.query = string(q[:max(0, len(q)-1)])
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
			if m.marked[n.ID] {
				delete(m.marked, n.ID)
			} else {
				m.marked[n.ID] = true
			}
		}
		return nil
	case "e":
		if len(m.marked) > 0 {
			for _, r := range m.root.items() {
				if m.marked[r.ID] {
					m.export = append(m.export, r)
				}
			}
		} else if n != nil && n.item != nil {
			m.export = []*reminder{n.item}
		}
		if len(m.export) > 0 {
			return tea.Quit
		}
		m.message = "Select a reminder first"
		return nil
	}
	if m.reading {
		switch key {
		case "esc", "left", "h", "enter":
			m.reading = false
			m.scroll = 0
		case "up", "k":
			m.scroll = max(0, m.scroll-1)
		case "down", "j":
			m.scroll = min(m.scroll+1, m.lastScroll())
		case "pgdown":
			m.scroll = min(m.scroll+max(1, m.height-6), m.lastScroll())
		case "pgup":
			m.scroll = max(0, m.scroll-max(1, m.height-6))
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
	case "tab", "1", "2", "3", "4", "5":
		if key == "tab" {
			m.view = (m.view + 1) % len(views)
		} else {
			m.view = int(key[0] - '1')
		}
		m.pos = 0
		m.rebuild()
	case "up", "k":
		m.pos = max(0, m.pos-1)
	case "down", "j":
		m.pos = min(max(0, len(m.rows)-1), m.pos+1)
	case "home", "g":
		m.pos = 0
	case "end", "G":
		m.pos = max(0, len(m.rows)-1)
	case "left", "h":
		if n != nil && !m.flat() {
			if len(n.children) > 0 && !m.folded[n.ID] {
				m.folded[n.ID] = true
				m.rebuild()
			} else {
				for i := m.pos - 1; i >= 0; i-- {
					if m.rows[i].ID == n.Parent {
						m.pos = i
						break
					}
				}
			}
		}
	case "enter", "right", "l":
		if n == nil {
			return nil
		}
		if n.item != nil && (key == "enter" || m.flat() || len(n.children) == 0) {
			m.reading = true
			m.scroll = 0
			return nil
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

func (m *browser) outline(i, w int) string {
	if i >= len(m.rows) {
		if i == 0 {
			return dim.Render(" No matches")
		}
		return ""
	}
	row := m.rows[i]
	indent := strings.Repeat("  ", min(row.depth, w/5))
	if m.flat() {
		indent = ""
	}
	icon, label, style := "▾ ", terminal.Clean(row.Name)+fmt.Sprintf("  %d", row.count), blue
	if m.folded[row.ID] {
		icon = "▸ "
	}
	if r := row.item; r != nil {
		icon, label, style = "○ ", terminal.Clean(r.Title), lip.NewStyle()
		if r.Completed {
			icon = "● "
			style = dim
		} else if r.matchesDue("overdue", m.now) {
			icon = "! "
			style = orange
		}
		if r.Flagged {
			label = "⚑ " + label
		}
		if !m.flat() && m.folded[row.ID] {
			label += "  ▸"
		}
		if m.marked[r.ID] {
			icon = "✓ "
			style = green
		}
	}
	s := fit(" "+indent+icon+label, w)
	if i == m.pos {
		return focus.Render("›" + s[1:])
	}
	return style.Render(s)
}

func (m *browser) detailWidth() int {
	if m.width >= 78 {
		return m.width - min(50, m.width*43/100) - 5
	}
	return max(1, m.width)
}

func (m *browser) details() []string {
	n := m.current()
	if n == nil {
		return nil
	}
	w := m.detailWidth()
	if n.item == nil {
		lines := []string{blue.Render(terminal.Clean(n.Name)), fmt.Sprintf("%d reminders", n.count), ""}
		for _, child := range n.children {
			if len(lines) >= m.height {
				break
			}
			lines = append(lines, "  · "+terminal.Clean(child.Name))
		}
		return append(lines, "", dim.Render(terminal.Clean(n.ID)))
	}
	txt := strings.Split(detail(*n.item), "\n")
	var lines []string
	for i, line := range txt {
		for _, part := range strings.Split(ansi.Hardwrap(terminal.Clean(line), w, true), "\n") {
			switch i {
			case 0:
				part = blue.Render(part)
			case 1:
				part = dim.Render(part)
			case 2:
				part = green.Render(part)
			case 3:
				if n.item.matchesDue("overdue", m.now) {
					part = orange.Render(part)
				}
			}
			lines = append(lines, part)
		}
	}
	return lines
}

func (m *browser) lastScroll() int { return max(0, len(m.details())-max(1, m.height-6)) }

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
	if m.root == nil {
		seconds := int(m.elapsed.Seconds())
		dots := strings.Repeat("·", 1+seconds%3)
		return blue.Render(" REMINDERS") + "\n" + dim.Render(strings.Repeat("─", w)) + "\n" +
			fit(fmt.Sprintf(" Reading library  %02d:%02d  %s", seconds/60, seconds%60, dots), w) + "\n" +
			green.Render(" q cancel")
	}
	title := "REMINDERS"
	if m.demo {
		title += " / DEMO"
	}
	header := blue.Render(" "+title) + green.Render(fmt.Sprintf("  %d marked", len(m.marked))) + dim.Render(fmt.Sprintf("   %d total   %s", m.root.count, m.target))
	tabs := ""
	for i, label := range views {
		name := fmt.Sprintf(" %d %s ", i+1, label)
		if w < 56 && i != m.view {
			name = fmt.Sprintf(" %d ", i+1)
		}
		if i == m.view {
			tabs += focus.Render(name)
		} else {
			tabs += dim.Render(name)
		}
	}
	filter := " / Search titles"
	if m.searching || m.query != "" {
		filter = " / " + m.query
		if m.searching {
			filter += "▏"
		}
	}
	rule := dim.Render(strings.Repeat("─", w))
	sep := rule
	split := w >= 78
	if n := m.current(); !split && n != nil && n.item != nil {
		id := terminal.Clean(n.ID)
		if ansi.StringWidth(id) > 12 {
			id = ansi.TruncateLeft(id, ansi.StringWidth(id)-10, "…")
		}
		sep = fit(dim.Render(id+"  "+terminal.Clean(n.loc.Account+" / "+n.loc.List)), w)
	}
	lines := []string{fit(header, w), fit(tabs, w), fit(green.Render(filter), w), sep}
	rows := h - 6
	details := m.details()
	start := min(m.scroll, max(0, len(details)-rows))
	offset := min(max(0, m.pos-rows/2), max(0, len(m.rows)-rows))
	left := w
	if split {
		left = w - m.detailWidth() - 5
	}
	for i := range rows {
		a := m.outline(offset+i, left)
		b := ""
		if j := start + i; j < len(details) {
			b = details[j]
		}
		if split {
			a = fit(a, left) + dim.Render("  │  ") + fit(b, m.detailWidth())
		} else if m.reading {
			a = b
		}
		lines = append(lines, fit(a, w))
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
	lines = append(lines, rule, fit(green.Render(" "+keys), w))
	return strings.Join(lines, "\n")
}
