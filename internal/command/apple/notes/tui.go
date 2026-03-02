package notes

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"

	tea "charm.land/bubbletea/v2"
	lip "charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/spf13/cobra"
	"golang.org/x/term"

	"go.octolab.org/toolset/indexit/internal/terminal"
)

type line struct {
	*node
	indent int
}

type preview struct {
	request uint64
	text    string
	err     error
}

type browser struct {
	request                     uint64
	cancelRead                  context.CancelFunc
	workers                     sync.WaitGroup
	ctx                         context.Context
	src                         source
	root                        *node
	rows                        []line
	folded, marked              map[string]bool
	width, height, pos, scroll  int
	query, body, status, target string
	searching, reading, loading bool
	export                      []note
}

func checkTerminal() error {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stderr.Fd())) {
		return errors.New("TUI needs a terminal on stdin and stderr")
	}
	return nil
}

func browse(c *cobra.Command, s source, root *node, o output) error {
	ctx, cancel := context.WithCancel(c.Context())
	m := &browser{ctx: ctx, src: s, root: root, folded: map[string]bool{}, marked: map[string]bool{}, target: o.format + " → stdout"}
	if o.dir != "" {
		m.target = o.format + " → " + terminal.Clean(o.dir)
	}
	m.rebuild()
	_, err := tea.NewProgram(m, tea.WithContext(ctx), tea.WithoutSignalHandler(), tea.WithOutput(c.ErrOrStderr())).Run()
	cancel()
	m.workers.Wait()
	if err != nil || len(m.export) == 0 {
		return err
	}
	return o.export(c.Context(), s, m.export, c.OutOrStdout(), c.ErrOrStderr())
}

func (m *browser) Init() tea.Cmd { return nil }

func (m *browser) rebuild() {
	m.rows = nil
	var add func(*node, int)
	add = func(n *node, d int) {
		if m.query == "" || n.item != nil && match(n.item.Title, m.query) {
			m.rows = append(m.rows, line{n, d})
		}
		if m.query != "" || !m.folded[n.ID] {
			for _, child := range n.children {
				add(child, d+1)
			}
		}
	}
	for _, g := range m.root.children {
		add(g, 0)
	}
	m.pos = min(m.pos, max(0, len(m.rows)-1))
}

func (m *browser) current() *node {
	if len(m.rows) == 0 {
		return nil
	}
	return m.rows[m.pos].node
}

func (m *browser) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch v := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = v.Width, v.Height
	case preview:
		if m.reading && m.request == v.request {
			m.loading = false
			m.body = v.text
			if v.err != nil {
				m.body = terminal.Clean(v.err.Error())
			}
		}
	case tea.PasteMsg:
		if m.searching {
			m.query += terminal.Clean(v.Content)
			m.pos = 0
			m.rebuild()
		}
	case tea.KeyPressMsg:
		return m, m.key(v)
	}
	return m, nil
}

func (m *browser) key(k tea.KeyPressMsg) tea.Cmd {
	key := k.String()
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
			r := []rune(m.query)
			m.query = string(r[:max(0, len(r)-1)])
		default:
			m.query += terminal.Clean(k.Text)
		}
		m.pos = 0
		m.rebuild()
		return nil
	}
	if key == "q" {
		return tea.Quit
	}
	n := m.current()
	m.status = ""
	if key == "e" || key == "space" || key == " " {
		if key != "e" {
			if n != nil && n.item != nil && !n.item.Locked {
				if m.marked[n.ID] {
					delete(m.marked, n.ID)
				} else {
					m.marked[n.ID] = true
				}
			}
			return nil
		}
		if len(m.marked) > 0 {
			for _, row := range m.root.notes() {
				if m.marked[row.ID] {
					m.export = append(m.export, row)
				}
			}
		} else if n != nil && n.item != nil && !n.item.Locked {
			m.export = []note{*n.item}
		}
		if len(m.export) > 0 {
			return tea.Quit
		}
		m.status = "Select an unlocked note"
		return nil
	}
	if m.reading {
		switch key {
		case "esc", "left", "h", "enter":
			m.cancelRead()
			m.reading, m.loading = false, false
			m.body = ""
		case "up", "k":
			m.scroll = max(0, m.scroll-1)
		case "down", "j":
			m.scroll = min(m.scroll+1, m.lastScroll())
		case "pgdown":
			m.scroll = min(m.scroll+max(1, m.height-9), m.lastScroll())
		case "pgup":
			m.scroll = max(0, m.scroll-max(1, m.height-9))
		}
		return nil
	}
	switch key {
	case "/":
		m.searching = true
	case "esc":
		m.query = ""
		m.pos = 0
		m.rebuild()
	case "down", "j":
		m.pos = min(max(0, len(m.rows)-1), m.pos+1)
	case "up", "k":
		m.pos = max(0, m.pos-1)
	case "home", "g":
		m.pos = 0
	case "end", "G":
		m.pos = max(0, len(m.rows)-1)
	case "left", "h":
		if n != nil && m.query == "" {
			if n.item == nil && !m.folded[n.ID] {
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
		if n.item == nil {
			m.folded[n.ID] = key == "enter" && !m.folded[n.ID]
			m.rebuild()
			return nil
		}
		if n.item.Locked {
			m.status = "Protected · content unavailable"
			return nil
		}
		m.reading, m.loading, m.scroll = true, true, 0
		return m.loadPreview(*n.item)
	}
	return nil
}

// Esc can be followed by another read of the same ID before osascript exits.
// Cancel the old process and accept only the current request's reply.
func (m *browser) loadPreview(row note) tea.Cmd {
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancelRead = cancel
	m.request++
	request := m.request
	ready := make(chan preview, 1)
	m.workers.Go(func() {
		defer cancel()
		data, err := m.src.bodies(ctx, []note{row})
		result := preview{request: request, err: err}
		if err == nil {
			lines := strings.Split(data[0].Text, "\n")
			for i, line := range lines {
				lines[i] = terminal.Clean(line)
			}
			result.text = strings.Join(lines, "\n")
		}
		ready <- result
	})
	return func() tea.Msg { return <-ready }
}

var (
	gold   = lip.NewStyle().Foreground(lip.Color("#E6AA43")).Bold(true)
	dim    = lip.NewStyle().Foreground(lip.Color("#8193A5"))
	mint   = lip.NewStyle().Foreground(lip.Color("#48B5A4"))
	active = lip.NewStyle().Background(lip.Color("#F2C96B")).Foreground(lip.Color("#162530")).Bold(true)
)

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
	r := m.rows[i]
	indent := strings.Repeat("  ", r.indent)
	if m.query != "" {
		indent = ""
	}
	icon, extra := "· ", ""
	style := lip.NewStyle()
	switch {
	case r.item == nil:
		style = gold
		icon = "▾ "
		if m.folded[r.ID] {
			icon = "▸ "
		}
		extra = fmt.Sprintf("  %d", r.count)
	case m.marked[r.ID]:
		icon = "✓ "
		style = mint
	case r.item.Locked:
		icon = "× "
		style = dim
	case r.item.Shared:
		icon = "↗ "
	}
	s := fit(" "+indent+icon+r.label()+extra, w)
	if i == m.pos {
		return active.Render("›" + s[1:])
	}
	return style.Render(s)
}

func (m *browser) lastScroll() int {
	w := m.width
	if w >= 78 {
		w -= min(48, w*42/100) + 5
	}
	return max(0, strings.Count(ansi.Wrap(m.body, max(1, w), ""), "\n")+1-max(1, m.height-9))
}

func (m *browser) detail(w, h int) []string {
	n := m.current()
	if n == nil {
		return nil
	}
	if n.item == nil {
		lines := []string{gold.Render(n.label()), fmt.Sprintf("%d notes in this branch", n.count), ""}
		for _, c := range n.children {
			if len(lines) >= h {
				break
			}
			prefix := "  · "
			if c.item == nil {
				prefix = "  ▸ "
			}
			lines = append(lines, prefix+c.label())
		}
		return lines
	}
	item := n.item
	lines := []string{gold.Render(n.label()), dim.Render(terminal.Clean(item.Account + " / " + item.Folder)), mint.Render("Edited  " + strings.Split(item.Modified, "T")[0]), ""}
	switch {
	case item.Locked:
		return append(lines, append([]string{"Protected · content unavailable"}, strings.Split(ansi.Hardwrap(terminal.Clean(item.ID), w, true), "\n")...)...)
	case !m.reading:
		lines = append(lines, "↵  Read note", dim.Render("Space to mark for export"), "")
		return append(lines, strings.Split(ansi.Hardwrap(terminal.Clean(item.ID), w, true), "\n")...)
	case m.loading:
		return append(lines, "Reading…")
	}
	body := strings.Split(ansi.Wrap(m.body, w, ""), "\n")
	start := min(m.scroll, max(0, len(body)-max(1, h-len(lines))))
	return append(lines, body[start:]...)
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
	left, rows := w, h-5
	split := w >= 78
	if split {
		left = min(48, w*42/100)
	}
	detailWidth := w
	if split {
		detailWidth = w - left - 5
	}
	details := m.detail(detailWidth, rows)
	mode := "NOTES"
	if m.src.demo {
		mode += "  /  DEMO"
	}
	header := gold.Render("  ◆  "+mode) + fmt.Sprintf("    %d notes   ", m.root.count) + mint.Render(fmt.Sprintf("%d marked", len(m.marked))) + "    " + dim.Render(m.target)
	filter := "  /  Search titles"
	if m.query != "" || m.searching {
		filter = "  /  " + m.query
		if m.searching {
			filter += "▏"
		}
	}
	bar := dim.Render(strings.Repeat("─", w))
	if !split {
		header = gold.Render(" ◆ "+mode) + mint.Render(fmt.Sprintf(" · %d marked", len(m.marked)))
		if n := m.current(); n != nil && n.item != nil {
			id := terminal.Clean(n.ID)
			if len(id) > 12 {
				id = ansi.TruncateLeft(id, max(0, ansi.StringWidth(id)-10), "…")
			}
			bar = fit(dim.Render(id+"  "+terminal.Clean(n.item.Account+"/"+n.item.Folder)), w)
		}
	}
	lines := []string{fit(header, w), fit(mint.Render(filter), w), bar}
	offset := min(max(0, m.pos-rows/2), max(0, len(m.rows)-rows))
	for i := range rows {
		a := m.outline(offset+i, left)
		b := ""
		if i < len(details) {
			b = details[i]
		}
		if split {
			a = fit(a, left) + dim.Render("  │  ") + fit(b, detailWidth)
		} else if m.reading {
			a = b
		}
		lines = append(lines, fit(a, w))
	}
	keys := "↑↓ move   ↵ open   / find   space mark   e export   q quit"
	if w < 62 {
		keys = "↵ open  / find  ␣ mark  e save  q"
	}
	if m.reading {
		keys = "↑↓ scroll   esc back   space mark   e export   q quit"
	}
	if m.searching {
		keys = "Type to filter   ↵ accept   esc clear"
	}
	if m.status != "" {
		keys = m.status
	}
	lines = append(lines, dim.Render(strings.Repeat("─", w)), fit(mint.Render(" "+keys), w))
	return strings.Join(lines, "\n")
}
