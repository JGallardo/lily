package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	lip "charm.land/lipgloss/v2"
)

type model struct {
	tabs       []string
	active     int
	commands   []snippet
	prompts    []snippet
	skills     []snippet
	cursor     int
	query      string
	searching  bool
	width      int    // from tea.WindowSizeMsg
	height     int    // from tea.WindowSizeMsg
	copyNotice string // "" hides the notice
	copyID     int    // stale timers are ignored
	scroll     int    // first preview body line shown

	editing    bool
	creating   bool // Ctrl+S writes a new file instead of updating
	deleting   bool
	editField  int // 0 = title, 1 = body
	editErr    string
	titleInput textinput.Model
	bodyInput  textarea.Model
}

// Styles are package-level because View runs after every keystroke.
var (
	activeTab = lip.NewStyle().
			Foreground(lip.Color("#89cff0")).
			Background(lip.Color("#243b53")).
			Bold(true).
			Padding(0, 1)

	inactiveTab = lip.NewStyle().
			Foreground(lip.Color("#e6edf3")).
			Padding(0, 1)

	divider = lip.NewStyle().
		Foreground(lip.Color("#4a5a6a")).
		Render(" · ")

	selectedCmd = lip.NewStyle().
			Foreground(lip.Color("#89cff0")).
			Bold(true)

	normalCmd = lip.NewStyle().
			Foreground(lip.Color("#e6edf3"))

	cmdBox = lip.NewStyle().
		Foreground(lip.Color("#e6edf3")).
		Border(lip.RoundedBorder()).
		BorderForeground(lip.Color("#4a5a6a")).
		Padding(0, 1)

	searchLine = lip.NewStyle().
			Foreground(lip.Color("#89cff0"))

	empty = lip.NewStyle().
		Foreground(lip.Color("#4a5a6a")).
		Italic(true)

	helpStyle = lip.NewStyle().
			Foreground(lip.Color("#9db2c7"))

	frameStyle = lip.NewStyle().
			Border(lip.RoundedBorder()).
			BorderForeground(lip.Color("#89cff0"))

	copiedNote = lip.NewStyle().
			Foreground(lip.Color("#89cff0"))

	scrollIndicator = lip.NewStyle().
			Foreground(lip.Color("#4a5a6a"))
)

func initialModel(cmds, prompts, skills []snippet) model {
	return model{
		tabs:     []string{"Commands", "Prompts", "Skills"},
		commands: cmds,
		prompts:  prompts,
		skills:   skills,
	}
}

// items returns the active tab's list; every list behavior works on it.
func (m model) items() []snippet {
	switch m.active {
	case 1:
		return m.prompts
	case 2:
		return m.skills
	}
	return m.commands
}

// filtered returns the items matching the query, case-insensitive.
func (m model) filtered() []snippet {
	items := m.items()
	if m.query == "" {
		return items
	}
	q := strings.ToLower(m.query)
	var out []snippet
	for _, s := range items {
		if strings.Contains(strings.ToLower(s.title+" "+s.body), q) {
			out = append(out, s)
		}
	}
	return out
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// Window size arrives at startup and on every resize.
	if ws, ok := msg.(tea.WindowSizeMsg); ok {
		m.width, m.height = ws.Width, ws.Height
		if m.editing {
			m = m.sizeEditor() // refit the editor
		}
		return m, nil
	}
	if t, ok := msg.(copyTimeoutMsg); ok {
		if t.id == m.copyID { // only the latest copy's timer clears
			m.copyNotice = ""
		}
		return m, nil
	}
	if r, ok := msg.(copyResultMsg); ok {
		if r.id == m.copyID {
			m.copyNotice = r.notice
			id := r.id // copy for the closure below
			return m, tea.Tick(2*time.Second, func(time.Time) tea.Msg {
				return copyTimeoutMsg{id: id}
			})
		}
		return m, nil
	}
	if w, ok := msg.(tea.MouseWheelMsg); ok {
		// The wheel scrolls the preview box, and only under the
		// pointer; selection stays on the keyboard.
		top := m.rowsAbovePreview() + 1 // +1 for the frame's border
		boxRows, _ := m.previewGeom()
		if w.Y >= top && w.Y < top+boxRows && w.X > 0 && w.X < m.width-1 {
			switch w.Button {
			case tea.MouseWheelUp:
				m.scroll = max(m.scroll-3, 0)
			case tea.MouseWheelDown:
				m.scroll = min(m.scroll+3, m.maxScroll())
			}
		}
		return m, nil
	}
	if kp, ok := msg.(tea.KeyPressMsg); ok {
		if m.editing {
			return m.updateEdit(kp)
		}
		if m.deleting {
			return m.updateDelete(kp)
		}
		if m.searching {
			m = m.updateSearch(kp)
		} else {
			var cmd tea.Cmd
			m, cmd = m.updateNormal(kp)
			if cmd != nil {
				return m, cmd
			}
		}
	} else if m.editing {
		// Non-key messages (cursor blink ticks) still reach the editor.
		return m.forwardEditMsg(msg)
	}
	// A shrunk filtered list can leave the cursor out of range.
	if n := len(m.filtered()); m.cursor >= n {
		if n > 0 {
			m.cursor = n - 1
		} else {
			m.cursor = 0
		}
	}
	return m, nil
}

// updateNormal handles keys while browsing. It returns a Cmd because quit needs one.
func (m model) updateNormal(msg tea.KeyPressMsg) (model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "left", "shift+tab", "[":
		// +len wraps around below zero: (-1+3)%3 = 2
		m.active = (m.active - 1 + len(m.tabs)) % len(m.tabs)
		m.scroll = 0 // new tab, restart preview at top
	case "right", "tab", "]":
		m.active = (m.active + 1) % len(m.tabs)
		m.scroll = 0
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
		m.scroll = 0 // new item, restart preview at top
	case "down", "j":
		if m.cursor < len(m.filtered())-1 {
			m.cursor++
		}
		m.scroll = 0
	case "pgup":
		_, visible := m.previewGeom()
		m.scroll = max(m.scroll-visible, 0)
	case "pgdown":
		_, visible := m.previewGeom()
		m.scroll = min(m.scroll+visible, m.maxScroll())
	case "enter":
		items := m.filtered()
		if len(items) == 0 {
			return m, nil
		}
		m.copyID++
		return m, copyCmd(m.copyID, items[m.cursor].body)
	case "a":
		return m.openCreate()
	case "d":
		if len(m.filtered()) == 0 {
			return m, nil
		}
		m.deleting = true
		m.scroll = 0
	case "e":
		items := m.filtered()
		if len(items) == 0 {
			return m, nil
		}
		return m.openEdit(items[m.cursor])
	case "/":
		m.searching = true
	case "esc": // no-op without a filter
		m.query = ""
		m.scroll = 0
	}
	return m, nil
}

// updateSearch handles keys while typing a query; it never returns a Cmd.
func (m model) updateSearch(msg tea.KeyPressMsg) model {
	switch msg.String() {
	case "enter": // keep the filter, leave typing mode
		m.searching = false
	case "esc": // leave and clear the filter
		m.searching = false
		m.query = ""
		m.scroll = 0 // the list may change under the cursor
	case "backspace":
		if r := []rune(m.query); len(r) > 0 {
			m.query = string(r[:len(r)-1])
		}
		m.scroll = 0
	default:
		// Key().Text is "" for special keys, so only printables
		// land in the query.
		if t := msg.Key().Text; t != "" {
			m.query += t
			m.scroll = 0
		}
	}
	return m
}

// footer returns the help line for the current mode.
func (m model) footer() string {
	switch {
	case m.editing:
		if !m.hasTitleField() { // editing a skill: body only
			return "Ctrl+S save · Esc cancel"
		}
		return "Tab switch field · Ctrl+S save · Esc cancel"
	case m.deleting:
		return "y delete · n/Esc cancel"
	case m.searching:
		return "type to filter · Enter keep filter · Esc clear & exit"
	case m.query != "":
		return "↑/↓ select · / search · Esc clear filter · ←/→ tabs · q quit\nEnter copy · e edit · a new · d delete"
	default:
		return "↑/↓ select · / search · ←/→ tabs · q quit\nEnter copy · e edit · a new · d delete"
	}
}

// rowsAbovePreview counts the content rows above the preview box.
func (m model) rowsAbovePreview() int {
	above := 2 // tab bar + blank line
	if m.searching || m.query != "" {
		above += 2 // search line + blank line
	}
	return above + len(m.filtered()) + 1 // titles + blank line
}

// previewLines wraps the selected body to the preview width and counts the lines.
func (m model) previewLines() int {
	items := m.filtered()
	if len(items) == 0 {
		return 0
	}
	wrapWidth := max(m.width-6, 8) // frame(2) + box border(2) + padding(2)
	return lip.Height(lip.NewStyle().Width(wrapWidth).Render(items[m.cursor].body))
}

// previewGeom returns the preview box row budget and visible body lines.
// A row is reserved for the scroll indicator on overflow.
func (m model) previewGeom() (boxRows, visible int) {
	// The footer takes two rows; the copy notice and delete line one each.
	extra := 2
	if m.copyNotice != "" {
		extra++
	}
	if m.deleting {
		extra++
	}
	boxRows = max(m.height-m.rowsAbovePreview()-extra, 3)
	visible = boxRows - 2 // the box's own border takes two rows
	if boxRows > 4 && m.previewLines() > visible {
		boxRows-- // reserve the indicator row
		visible = boxRows - 2
	}
	return boxRows, visible
}

// maxScroll is the highest valid scroll offset; 0 when everything fits.
func (m model) maxScroll() int {
	_, visible := m.previewGeom()
	return max(m.previewLines()-visible, 0)
}

func (m model) View() tea.View {
	var b strings.Builder
	for i, tab := range m.tabs {
		if i == m.active {
			b.WriteString(activeTab.Render(tab))
		} else {
			b.WriteString(inactiveTab.Render(tab))
		}
		if i < len(m.tabs)-1 {
			b.WriteString(divider)
		}
	}
	b.WriteString("\n\n")

	if m.editing {
		m.viewEdit(&b)
	} else {
		if m.searching || m.query != "" {
			b.WriteString(searchLine.Render("/" + m.query))
			if m.searching {
				b.WriteString("▏") // fake text cursor
			}
			b.WriteString("\n\n")
		}
		items := m.filtered()
		if len(items) == 0 {
			b.WriteString(empty.Render("no matches"))
			b.WriteString("\n")
		}
		for i, s := range items {
			style, marker := normalCmd, "  "
			if i == m.cursor {
				style, marker = selectedCmd, "❯ "
			}
			b.WriteString(style.Render(marker + s.title))
			b.WriteString("\n")
		}
		if len(items) > 0 {
			// Wrap to the box width and clip to the budget with
			// m.scroll at the top. lipgloss v2 counts border and
			// padding inside Width/MaxHeight.
			wrapWidth := max(m.width-6, 8) // frame(2) + border(2) + padding(2)
			wrapped := lip.NewStyle().Width(wrapWidth).Render(items[m.cursor].body)
			lines := strings.Split(wrapped, "\n")
			boxRows, visible := m.previewGeom()
			scroll := min(max(m.scroll, 0), max(len(lines)-visible, 0))
			end := min(scroll+visible, len(lines))
			b.WriteString("\n")
			b.WriteString(cmdBox.
				Width(max(m.width-2, 12)). // fill the frame's inner width
				MaxHeight(boxRows).
				Render(strings.Join(lines[scroll:end], "\n")))
			b.WriteString("\n")
			if scroll > 0 || end < len(lines) { // overflow: show indicator
				ind := fmt.Sprintf("%d–%d of %d", scroll+1, end, len(lines))
				if scroll > 0 {
					ind = "↑ " + ind
				}
				if end < len(lines) {
					ind += " ↓"
				}
				b.WriteString(scrollIndicator.Render(ind))
				b.WriteString("\n")
			}
			if m.copyNotice != "" {
				b.WriteString(copiedNote.Render(m.copyNotice))
				b.WriteString("\n")
			}
		}
	}

	// lipgloss v2 Width/Height are the total size including border, so
	// the inner area is (width-2) x (height-2). The delete confirmation
	// pins above the two-row footer.
	rows := max(m.height-4, 0) // frame borders (2) + footer (2)
	if m.deleting {
		rows--
	}
	inner := lip.JoinVertical(lip.Left,
		lip.PlaceVertical(rows, lip.Top, b.String()),
	)
	if m.deleting {
		if items := m.filtered(); len(items) > 0 {
			inner = lip.JoinVertical(lip.Left, inner,
				editErrStyle.Render(fmt.Sprintf("Delete %q? (y/n)", items[m.cursor].title)))
		}
	}
	inner = lip.JoinVertical(lip.Left, inner, helpStyle.Render(m.footer()))
	body := frameStyle.
		Width(max(m.width, 4)).
		Height(max(m.height, 4)).
		Render(inner)

	v := tea.NewView(body)
	v.AltScreen = true                    // auto-restored on quit
	v.MouseMode = tea.MouseModeCellMotion // wheel events over cells
	return v
}

func main() {
	cmds, err := loadCommands()
	if err != nil {
		fmt.Println("lily:", err)
		os.Exit(1)
	}
	prompts, err := loadPrompts()
	if err != nil {
		fmt.Println("lily:", err)
		os.Exit(1)
	}
	skills, err := loadSkills()
	if err != nil {
		fmt.Println("lily:", err)
		os.Exit(1)
	}
	if _, err := tea.NewProgram(initialModel(cmds, prompts, skills)).Run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
