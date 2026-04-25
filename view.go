package main

import (
	"github.com/charmbracelet/lipgloss"
)

var (
	appNameStyle        = lipgloss.NewStyle().Background(lipgloss.Color("99")).Padding(0, 1)
	faint               = lipgloss.NewStyle().Foreground(lipgloss.Color("255")).Faint(true)
	listEnumeratorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("99")).MarginRight(1)
)

func (m *Model) View() string {
	s := appNameStyle.Render("Gokit") + "\n\n"

	if m.state == listView {
		for i, g := range m.gitHubUrls {
			prefix := " "
			if i == m.listIndex {
				prefix = ">"
			}
			s += listEnumeratorStyle.Render(prefix) + g.Name + "\n\n"
		}
		s += faint.Render("q - quit")
	}

	return s
}
