package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/sobhit-singh/xmlx/internal/parser"
)

// fileEntry is one row of the picker listing.
type fileEntry struct {
	name  string
	isDir bool
}

// openPicker enters the file picker mode, listing the directory of the
// currently loaded document.
func (m *Model) openPicker() {
	if m.dir == "" {
		m.dir = "."
	}
	m.loadDir()
	m.mode = ModeFilePicker
}

// loadDir (re)reads m.dir into m.entries: directories plus *.xml files,
// dotfiles skipped, ".." first when a parent exists.
func (m *Model) loadDir() {
	es, err := os.ReadDir(m.dir)
	if err != nil {
		m.statusFlash("cannot read directory: " + err.Error())
		return
	}
	entries := make([]fileEntry, 0, len(es)+1)
	if filepath.Dir(m.dir) != m.dir {
		entries = append(entries, fileEntry{name: "..", isDir: true})
	}
	for _, e := range es {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		if !e.IsDir() && !strings.HasSuffix(strings.ToLower(name), ".xml") {
			continue
		}
		entries = append(entries, fileEntry{name: name, isDir: e.IsDir()})
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].isDir != entries[j].isDir {
			return entries[i].isDir
		}
		return strings.ToLower(entries[i].name) < strings.ToLower(entries[j].name)
	})
	m.entries = entries
	m.pickIdx = 0
}

// pickEntry opens the selected entry: descends into directories, opens
// the file as the new document, or shows an error when parsing fails.
func (m *Model) pickEntry() {
	if len(m.entries) == 0 {
		return
	}
	it := m.entries[m.pickIdx]
	switch {
	case it.name == "..":
		m.dir = filepath.Dir(m.dir)
		m.loadDir()
	case it.isDir:
		m.dir = filepath.Join(m.dir, it.name)
		m.loadDir()
	default:
		full := filepath.Join(m.dir, it.name)
		doc, err := parser.NewDefaultParser().ParseFile(full)
		if err != nil {
			m.statusFlash("failed to parse: " + err.Error())
			return
		}
		m.loadDoc(doc, full)
		m.mode = ModeBrowse
	}
}

func (m *Model) handlePickerKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	page := m.height - 5
	if page < 1 {
		page = 1
	}
	switch msg.String() {
	case "j", "down", "ctrl+n":
		m.pickIdx++
	case "k", "up", "ctrl+p":
		m.pickIdx--
	case "g", "home":
		m.pickIdx = 0
	case "G", "end":
		m.pickIdx = len(m.entries) - 1
	case "ctrl+d", "pagedown":
		m.pickIdx += page
	case "ctrl+u", "pageup":
		m.pickIdx -= page
	case "enter":
		m.pickEntry()
	case "esc":
		m.mode = ModeBrowse
	}
	if m.pickIdx < 0 {
		m.pickIdx = 0
	}
	if len(m.entries) > 0 && m.pickIdx >= len(m.entries) {
		m.pickIdx = len(m.entries) - 1
	}
	return m, nil
}

// renderPicker draws the visible window of the file listing.
func (m *Model) renderPicker(height int) string {
	if len(m.entries) == 0 {
		return dimStyle.Render("no xml files here")
	}
	ensureWindow(&m.window, m.pickIdx, height)
	end := m.window + height
	if end > len(m.entries) {
		end = len(m.entries)
	}
	var sb strings.Builder
	for i := m.window; i < end; i++ {
		e := m.entries[i]
		name := e.name
		if e.isDir {
			name += "/"
		}
		switch {
		case i == m.pickIdx:
			sb.WriteString(selStyle.Render("▸ "+name) + "\n")
		case e.name == "..":
			sb.WriteString("  " + dimStyle.Render(name) + "\n")
		default:
			sb.WriteString("  " + name + "\n")
		}
	}
	return strings.TrimSuffix(sb.String(), "\n")
}

// renderPickerHelp is the one-line hint used by the status bar.
func (m *Model) pickerHint() string {
	return fmt.Sprintf("%d/%d · enter open · esc back", m.pickIdx+1, len(m.entries))
}
