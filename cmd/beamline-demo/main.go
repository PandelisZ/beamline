package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/pandelisz/beamline"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type model struct {
	width   int
	height  int
	running bool
	stack   *beamline.Stack
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "program error: %v\n", err)
		os.Exit(1)
	}
}

func initialModel() model {
	stack := beamline.NewStack(
		beamline.NewLoaderRow(beamline.LoaderBlueShift, beamline.DefaultLoaderText(beamline.LoaderBlueShift)),
		beamline.NewLoaderRow(beamline.LoaderKnight, beamline.DefaultLoaderText(beamline.LoaderKnight)),
		beamline.NewLoaderRow(beamline.LoaderBloom, beamline.DefaultLoaderText(beamline.LoaderBloom)),
		beamline.NewLoaderRow(beamline.LoaderRunway, beamline.DefaultLoaderText(beamline.LoaderRunway)),
		beamline.NewLoaderRow(beamline.LoaderTwinBeam, beamline.DefaultLoaderText(beamline.LoaderTwinBeam)),
		beamline.NewLoaderRow(beamline.LoaderRipple, beamline.DefaultLoaderText(beamline.LoaderRipple)),
		beamline.NewLoaderRow(beamline.LoaderAurora, beamline.DefaultLoaderText(beamline.LoaderAurora)),
		beamline.NewDefragRow(beamline.DefaultDefragText()),
	)

	input := beamline.DefaultInputLine()
	input.Text = "space/p toggle   r reset   q quit"
	stack.Input = input

	return model{
		width:   96,
		height:  32,
		running: true,
		stack:   stack,
	}
}

func (m model) Init() tea.Cmd {
	return m.stack.Init()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.stack.Reset(m.width)
		if m.running {
			return m, m.stack.Init()
		}
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case " ", "p":
			m.running = !m.running
			m.stack.SetRunning(m.running)
			if m.running {
				return m, m.stack.Init()
			}
			return m, nil
		case "r":
			m = initialModel()
			m.width = max(96, m.width)
			m.height = max(32, m.height)
			m.stack.Reset(m.width)
			return m, m.stack.Init()
		}
	}

	if cmd := m.stack.Update(msg); cmd != nil {
		return m, cmd
	}

	return m, nil
}

func (m model) View() tea.View {
	width := max(1, m.width)
	dock := m.stack.View(width)
	dockHeight := lipgloss.Height(dock)
	availableHeight := max(m.height, dockHeight)
	topGap := max(0, availableHeight-dockHeight)

	content := lipgloss.NewStyle().
		Foreground(lipgloss.Color("#f2f1ff")).
		Render(strings.Repeat("\n", topGap) + dock)

	view := tea.NewView(content)
	view.AltScreen = true
	view.WindowTitle = "Beamline Demo"
	return view
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
