package tui

import "github.com/charmbracelet/lipgloss"

type styles struct {
	base, title, border, muted, selected, running, off, paused, saved, danger, warn, success lipgloss.Style
}

func newStyles(noColor bool) styles {
	if noColor {
		return styles{
			base:     lipgloss.NewStyle(),
			title:    lipgloss.NewStyle().Bold(true),
			border:   lipgloss.NewStyle(),
			muted:    lipgloss.NewStyle(),
			selected: lipgloss.NewStyle().Bold(true),
		}
	}
	return styles{
		base:     lipgloss.NewStyle(),
		title:    lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("39")),
		border:   lipgloss.NewStyle().Foreground(lipgloss.Color("240")),
		muted:    lipgloss.NewStyle().Foreground(lipgloss.Color("245")),
		selected: lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("230")).Background(lipgloss.Color("238")),
		running:  lipgloss.NewStyle().Foreground(lipgloss.Color("42")),
		off:      lipgloss.NewStyle().Foreground(lipgloss.Color("245")),
		paused:   lipgloss.NewStyle().Foreground(lipgloss.Color("220")),
		saved:    lipgloss.NewStyle().Foreground(lipgloss.Color("45")),
		danger:   lipgloss.NewStyle().Foreground(lipgloss.Color("196")),
		warn:     lipgloss.NewStyle().Foreground(lipgloss.Color("214")),
		success:  lipgloss.NewStyle().Foreground(lipgloss.Color("42")),
	}
}
