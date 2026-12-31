package main

import (
	"os"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	lip "charm.land/lipgloss/v2"
)

// Editor styles: dim labels, white errors.
var (
	editLabel = lip.NewStyle().
			Foreground(lip.Color("#4a5a6a"))

	editErrStyle = lip.NewStyle().
			Foreground(lip.Color("#e6edf3"))
)

// openEdit seeds the editor from s; skills edit only the body because
// the title lives inside the file and the slug never changes.
func (m model) openEdit(s snippet) (model, tea.Cmd) {
	m.editing = true
	m.creating = false
	m.editErr = ""
	m.scroll = 0
	// Keep the cursor on the edited item so saves land in the right place.
	for i, f := range m.filtered() {
		if f == s {
			m.cursor = i
			break
		}
	}
	m.titleInput = textinput.New()
	m.titleInput.Prompt = "❯ "
	m.titleInput.SetValue(s.title)
	m.bodyInput = textarea.New()
	m.bodyInput.SetValue(s.body)
	m = m.sizeEditor()
	if m.active == 2 {
		m.editField = 1 // body only
		m.titleInput.Blur()
		return m, m.bodyInput.Focus()
	}
	m.editField = 0
	m.bodyInput.Blur()
	return m, m.titleInput.Focus()
}

// openCreate opens the editor empty; Ctrl+S writes a new file.
func (m model) openCreate() (model, tea.Cmd) {
	m, _ = m.openEdit(snippet{})
	m.creating = true
	if m.active == 2 {
		m.bodyInput.Blur() // a new skill starts on the title
		m.editField = 0
		return m, m.titleInput.Focus()
	}
	return m, nil
}

// hasTitleField is false only when editing an existing skill.
func (m model) hasTitleField() bool {
	return m.active != 2 || m.creating
}

// sizeEditor fits the fields to the window.
func (m model) sizeEditor() model {
	m.titleInput.SetWidth(max(m.width-12, 20))
	m.bodyInput.SetWidth(max(m.width-8, 20))
	errRows := 0
	if m.editErr != "" {
		errRows = 1
	}
	rows := max(m.height-12-errRows, 3) // frame, tab bar, labels, 2-row footer
	if m.active == 2 && !m.creating {
		rows = max(m.height-9-errRows, 3) // no title field when editing a skill
	}
	m.bodyInput.SetHeight(rows)
	return m
}

// updateEdit routes keys to the focused field; Ctrl+S, Esc and Tab
// are intercepted first.
func (m model) updateEdit(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+s":
		return m.saveEdit()
	case "esc": // cancel: nothing is written
		m.editing = false
		m.creating = false
		m.editErr = ""
		m.scroll = 0
		return m, nil
	case "tab":
		if m.hasTitleField() { // editing a skill has one field
			if m.editField == 0 {
				m.editField = 1
				m.titleInput.Blur()
				return m, m.bodyInput.Focus()
			}
			m.editField = 0
			m.bodyInput.Blur()
			return m, m.titleInput.Focus()
		}
		return m, nil
	}
	if m.editField == 0 && m.hasTitleField() {
		var cmd tea.Cmd
		m.titleInput, cmd = m.titleInput.Update(msg)
		return m, cmd
	}
	var cmd tea.Cmd
	m.bodyInput, cmd = m.bodyInput.Update(msg)
	return m, cmd
}

// forwardEditMsg passes non-key messages (cursor blink ticks) to the
// focused field.
func (m model) forwardEditMsg(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.editField == 0 && m.hasTitleField() {
		var cmd tea.Cmd
		m.titleInput, cmd = m.titleInput.Update(msg)
		return m, cmd
	}
	var cmd tea.Cmd
	m.bodyInput, cmd = m.bodyInput.Update(msg)
	return m, cmd
}

func (m model) viewEdit(b *strings.Builder) {
	name := m.titleInput.Value()
	if m.active == 2 { // Skills: the header is the folder slug
		if idx := m.selectedIndex(); idx >= 0 {
			name = filepath.Base(filepath.Dir(m.skills[idx].path))
		}
	}
	b.WriteString(editLabel.Render("editing · " + name))
	b.WriteString("\n\n")
	if m.hasTitleField() {
		b.WriteString(editLabel.Render("title"))
		b.WriteString("\n")
		b.WriteString(m.titleInput.View())
		b.WriteString("\n\n")
	}
	b.WriteString(editLabel.Render("body"))
	b.WriteString("\n")
	b.WriteString(m.bodyInput.View())
	b.WriteString("\n")
	if m.editErr != "" {
		b.WriteString(editErrStyle.Render(m.editErr))
		b.WriteString("\n")
	}
}

// saveEdit writes the edit to disk and reloads the tab; on error it
// stays in the editor.
func (m model) saveEdit() (tea.Model, tea.Cmd) {
	if m.creating {
		return m.saveCreate()
	}
	title, body := m.titleInput.Value(), m.bodyInput.Value()
	idx := m.selectedIndex()
	if idx < 0 {
		m.editErr = "item not found — the list changed under the editor"
		return m.sizeEditor(), nil
	}

	if m.active == 2 { // the body is the whole SKILL.md
		if err := os.WriteFile(m.skills[idx].path, []byte(body), 0o644); err != nil {
			m.editErr = "save failed: " + err.Error()
			return m.sizeEditor(), nil
		}
		return m.reloadTab()
	}

	// One file per item, so bodies may contain blank and "# " lines;
	// only the title is required.
	if strings.TrimSpace(title) == "" {
		m.editErr = "title can't be empty"
		return m.sizeEditor(), nil
	}

	items := m.items()
	p := items[idx].path
	items[idx] = snippet{title: title, body: body, path: p}
	if err := os.WriteFile(p, []byte(itemFileContent(items[idx])), 0o644); err != nil {
		m.editErr = "save failed: " + err.Error()
		return m.sizeEditor(), nil
	}
	return m.reloadTab()
}

// reloadTab re-reads the active tab from disk and leaves edit mode.
func (m model) reloadTab() (tea.Model, tea.Cmd) {
	m.editing = false
	m.creating = false
	m.editErr = ""
	m.scroll = 0
	var err error
	switch m.active {
	case 1:
		m.prompts, err = loadPrompts()
	case 2:
		m.skills, err = loadSkills()
	default:
		m.commands, err = loadCommands()
	}
	if err != nil {
		m.copyNotice = "reload failed: " + err.Error()
	}
	return m, nil
}

// selectedIndex maps the cursor's filtered-list position to the full list.
func (m model) selectedIndex() int {
	filtered := m.filtered()
	if len(filtered) == 0 {
		return -1
	}
	want := filtered[m.cursor]
	for i, s := range m.items() {
		if s == want {
			return i
		}
	}
	return -1
}

// saveCreate writes a new item, reloads the tab, and selects it.
func (m model) saveCreate() (tea.Model, tea.Cmd) {
	title := strings.TrimSpace(m.titleInput.Value())
	body := m.bodyInput.Value()
	if title == "" {
		m.editErr = "title can't be empty"
		return m.sizeEditor(), nil
	}

	var (
		p   string
		err error
	)
	switch m.active {
	case 2: // Skills: build the whole SKILL.md from title + body
		var root string
		if root, err = skillsPath(); err == nil {
			p, err = createSkillDir(root, title, body)
		}
	case 1:
		var root string
		if root, err = promptsDir(); err == nil {
			p, err = createItemFile(root, title, body)
		}
	default:
		var root string
		if root, err = commandsDir(); err == nil {
			p, err = createItemFile(root, title, body)
		}
	}
	if err != nil {
		m.editErr = "save failed: " + err.Error()
		return m.sizeEditor(), nil
	}

	out, cmd := m.reloadTab()
	nm := out.(model)
	nm.selectPath(p)
	return nm, cmd
}

// updateDelete acts only on y, n and Esc; other keys wait.
func (m model) updateDelete(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "y":
		return m.deleteSelected()
	case "n", "esc":
		m.deleting = false
		return m, nil
	}
	return m, nil
}

// deleteSelected removes the file (or skill folder), reloads, and
// clamps the cursor.
func (m model) deleteSelected() (tea.Model, tea.Cmd) {
	m.deleting = false
	idx := m.selectedIndex()
	if idx < 0 {
		return m, nil
	}
	items := m.items()
	p := items[idx].path
	var err error
	if m.active == 2 {
		err = os.RemoveAll(filepath.Dir(p)) // the skill's own folder
	} else {
		err = os.Remove(p)
	}
	if err != nil {
		m.copyNotice = "delete failed: " + err.Error()
		return m, nil
	}
	out, cmd := m.reloadTab()
	nm := out.(model)
	if nm.cursor >= len(nm.filtered()) {
		nm.cursor = max(len(nm.filtered())-1, 0)
	}
	return nm, cmd
}

// selectPath moves the cursor to the item at path, if it is visible.
func (m *model) selectPath(p string) {
	for i, s := range m.filtered() {
		if s.path == p {
			m.cursor = i
			return
		}
	}
}
