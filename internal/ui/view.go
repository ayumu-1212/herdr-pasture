package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"

	"github.com/ayumu-1212/herdr-pasture/internal/group"
)

const (
	appName           = "herdr-pasture"
	disconnectedLabel = "disconnected"
	cursorMarker      = "›"
	// workspaceIcon marks a workspace with no agent running in it.
	workspaceIcon = "◦"
)

var (
	titleStyle   = lipgloss.NewStyle().Bold(true)
	dimStyle     = lipgloss.NewStyle().Faint(true)
	headerStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
	focusedStyle = lipgloss.NewStyle().Reverse(true)
	statusStyles = map[string]lipgloss.Style{
		"working": lipgloss.NewStyle().Foreground(lipgloss.Color("3")),
		"done":    lipgloss.NewStyle().Foreground(lipgloss.Color("2")),
		"blocked": lipgloss.NewStyle().Foreground(lipgloss.Color("1")),
		"unknown": lipgloss.NewStyle().Foreground(lipgloss.Color("8")),
	}
	statusIcons = map[string]string{
		"working": "◐",
		"idle":    "○",
		"done":    "✓",
		"blocked": "●",
		"unknown": "?",
	}
)

// View implements tea.Model. It emits at most m.height lines with no trailing
// newline: a taller view makes bubbletea's renderer drop lines from the top,
// which would silently discard the title bar and shift every mouse Y by one.
func (m Model) View() string {
	width := m.width
	if width <= 0 {
		width = 22 // no WindowSizeMsg yet
	}

	if m.rail() {
		// The closed sidebar: nothing to read, only something to tap.
		return titleStyle.Render(cursorMarker)
	}

	ls := m.lines()
	start := m.offset
	if start > len(ls) {
		start = len(ls)
	}
	end := start + m.visibleRows()
	if end > len(ls) {
		end = len(ls)
	}

	out := make([]string, 0, end-start+1)
	out = append(out, m.titleBar(width))
	for i := start; i < end; i++ {
		l := ls[i]
		g := m.groups[l.group]
		marker := " "
		if i == m.cursor {
			marker = cursorMarker
		}
		var text string
		if l.newWorkspace {
			text = dimStyle.Render(truncate("  + workspace", width-1))
		} else if l.header {
			chevron := "▾"
			if m.collapsed[g.Key] {
				chevron = "▸"
			}
			if _, ok := soleWorkspace(g); ok {
				// This header navigates rather than collapses, so it must not
				// advertise a chevron it does not honour.
				chevron = " "
			}
			text = headerStyle.Render(truncate(chevron+" "+g.Label, width-2))
		} else {
			r := g.Rows[l.row]
			var icon string
			if r.Kind == group.RowWorkspace {
				icon = dimStyle.Render(workspaceIcon)
			} else {
				icon = statusIcons[r.Status]
				if icon == "" {
					icon = statusIcons["unknown"]
				}
				if st, ok := statusStyles[r.Status]; ok {
					icon = st.Render(icon)
				}
			}
			label := rowLabel(r.Title, r.Branch)
			label = truncate(label, width-6)
			if r.Focused {
				label = focusedStyle.Render(label)
			}
			text = "  " + icon + " " + label
		}
		out = append(out, marker+text)
	}
	return strings.Join(out, "\n")
}

// titleBar builds the header as plain text, truncates it, and only then
// styles the pieces, so truncate never has to reason about escape sequences.
func (m Model) titleBar(width int) string {
	extra := m.notice
	if m.disconnected {
		extra = disconnectedLabel
	}
	if extra == "" {
		return titleStyle.Render(truncate(appName, width))
	}
	plain := truncate(appName+" "+extra, width)
	if rest, ok := strings.CutPrefix(plain, appName); ok {
		return titleStyle.Render(appName) + dimStyle.Render(rest)
	}
	return titleStyle.Render(plain) // too narrow to keep both parts
}

// rowLabel puts the branch in brackets before the title. A title that opens
// with an emoji keeps it in front ("📋 [branch] fcs PDM"), so workspaces marked
// with one stay easy to pick out down the list.
func rowLabel(title, branch string) string {
	if branch == "" {
		return title
	}
	mark, rest := leadingEmoji(title)
	if mark == "" {
		return "[" + branch + "] " + title
	}
	return mark + " [" + branch + "] " + strings.TrimLeft(rest, " ")
}

// leadingEmoji splits off an emoji at the start of s, with any variation
// selector, skin tone or zero-width-joined parts that belong to it.
func leadingEmoji(s string) (string, string) {
	runes := []rune(s)
	if len(runes) == 0 || !isEmoji(runes[0]) {
		return "", s
	}
	i := 1
	for i < len(runes) {
		switch r := runes[i]; {
		case r == 0xFE0F || (r >= 0x1F3FB && r <= 0x1F3FF):
			i++
		case r == 0x200D && i+1 < len(runes):
			i += 2
		default:
			return string(runes[:i]), string(runes[i:])
		}
	}
	return string(runes), ""
}

func isEmoji(r rune) bool {
	return (r >= 0x1F000 && r <= 0x1FAFF) || (r >= 0x2600 && r <= 0x27BF) || (r >= 0x2B00 && r <= 0x2BFF)
}

// truncate cuts s to at most width display cells, appending "…" when cut.
// s must be unstyled.
func truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}
	if lipgloss.Width(s) <= width {
		return s
	}
	runes := []rune(s)
	for len(runes) > 0 && lipgloss.Width(string(runes))+1 > width {
		runes = runes[:len(runes)-1]
	}
	return string(runes) + "…"
}
