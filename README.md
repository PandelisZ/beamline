# Beamline

Beamline is a reusable Bubble Tea footer animation library for coding-agent TUIs.

The package provides:
- animated loader footer rows
- a defrag-inspired footer row
- a stack helper for composing multiple rows with a final input line
- customizable left/right footer text segments so the consumer controls the visible copy

## Run

```bash
go run ./cmd/beamline-demo
```

## Use as a library

```go
import (
	"github.com/pandelisz/beamline"

	"charm.land/lipgloss/v2"
)

stack := beamline.NewStack(
	beamline.NewLoaderRow(
		beamline.LoaderBlueShift,
		beamline.TextLine{
			Left: []beamline.Segment{
				{Text: " Ready", Foreground: lipgloss.Color("#f2f1ff"), Bold: true},
				{Text: " · ", Foreground: lipgloss.Color("#6f7da3")},
				{Text: "build", Foreground: lipgloss.Color("#63d6ff"), Bold: true},
			},
			Right: []beamline.Segment{
				{Text: "custom blue sweep", Foreground: lipgloss.Color("#f2f1ff"), Bold: true},
			},
		},
	),
	beamline.NewDefragRow(beamline.TextLine{
		Left: []beamline.Segment{
			{Text: " Sync", Foreground: lipgloss.Color("#f2f1ff"), Bold: true},
		},
		Right: []beamline.Segment{
			{Text: "3 workers · 98%", Foreground: lipgloss.Color("#f2f1ff"), Bold: true},
		},
	}),
)

stack.Input = beamline.DefaultInputLine()
stack.Input.Text = "type a command"
```

Inside your Bubble Tea model:

```go
func (m model) Init() tea.Cmd {
	return m.stack.Init()
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if cmd := m.stack.Update(msg); cmd != nil {
		return m, cmd
	}
	return m, nil
}

func (m model) View() tea.View {
	return tea.NewView(m.stack.View(m.width))
}
```

## Controls

- `space` or `p`: toggle running and paused
- `r`: reset the animation
- `q`: quit

## Notes

- Built with `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`, `charm.land/bubbles/v2`, and `github.com/charmbracelet/harmonica`.
- The publish-ready module path is `github.com/pandelisz/beamline`.
- The demo app lives in `cmd/beamline-demo/`.
