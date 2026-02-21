package app

import tea "github.com/charmbracelet/bubbletea"

func Run(m Model) error {
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err := p.Run()
	return err
}
