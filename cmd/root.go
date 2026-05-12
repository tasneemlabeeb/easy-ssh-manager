package cmd

import (
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tzl/sshkeygen/internal/tui"
)

func Execute() {
	p := tea.NewProgram(tui.NewApp())
	if _, err := p.Run(); err != nil {
		os.Exit(1)
	}
}