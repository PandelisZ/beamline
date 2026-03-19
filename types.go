package beamline

import (
	"image/color"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	defaultTextColor  = lipgloss.Color("#f2f1ff")
	defaultMutedColor = lipgloss.Color("#6f7da3")
	defaultInputBg    = lipgloss.Color("#242833")
	defaultBorder     = lipgloss.Color("#8e88b9")
)

type Segment struct {
	Text       string
	Foreground color.Color
	Bold       bool
}

type TextLine struct {
	Left  []Segment
	Right []Segment
}

type InputLine struct {
	Prompt           string
	Text             string
	Background       color.Color
	BorderColor      color.Color
	Foreground       color.Color
	PromptForeground color.Color
}

type Row interface {
	InitCmd() tea.Cmd
	Update(tea.Msg) tea.Cmd
	View(width int) string
	SetRunning(bool)
	Reset(width int)
}

type Stack struct {
	Rows  []Row
	Input InputLine
}

func NewStack(rows ...Row) *Stack {
	return &Stack{
		Rows:  rows,
		Input: DefaultInputLine(),
	}
}

func DefaultInputLine() InputLine {
	return InputLine{
		Prompt:           "│ ",
		Text:             "space/p toggle   r reset   q quit",
		Background:       defaultInputBg,
		BorderColor:      defaultBorder,
		Foreground:       defaultMutedColor,
		PromptForeground: defaultTextColor,
	}
}

func (s *Stack) Init() tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(s.Rows))
	for _, row := range s.Rows {
		if cmd := row.InitCmd(); cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	if len(cmds) == 0 {
		return nil
	}
	return tea.Batch(cmds...)
}

func (s *Stack) Update(msg tea.Msg) tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(s.Rows))
	for _, row := range s.Rows {
		if cmd := row.Update(msg); cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	if len(cmds) == 0 {
		return nil
	}
	return tea.Batch(cmds...)
}

func (s *Stack) SetRunning(running bool) {
	for _, row := range s.Rows {
		row.SetRunning(running)
	}
}

func (s *Stack) Reset(width int) {
	for _, row := range s.Rows {
		row.Reset(width)
	}
}

func (s *Stack) View(width int) string {
	lines := make([]string, 0, len(s.Rows)+1)
	for _, row := range s.Rows {
		lines = append(lines, row.View(width))
	}
	lines = append(lines, renderInputLine(width, s.Input))
	return strings.Join(lines, "\n")
}

func renderInputLine(width int, line InputLine) string {
	prompt := lipgloss.NewStyle().
		Foreground(line.PromptForeground).
		Render(line.Prompt)
	text := lipgloss.NewStyle().
		Foreground(line.Foreground).
		Render(line.Text)
	contentWidth := max(0, width-2)
	content := lipgloss.NewStyle().
		Width(contentWidth).
		MaxWidth(contentWidth).
		Render(prompt + text)

	return lipgloss.NewStyle().
		Background(line.Background).
		Foreground(line.Foreground).
		BorderTop(true).
		BorderForeground(line.BorderColor).
		Padding(1, 1, 0, 1).
		Width(width).
		MaxWidth(width).
		Render(content)
}

func cloneTextLine(line TextLine) TextLine {
	return TextLine{
		Left:  cloneSegments(line.Left),
		Right: cloneSegments(line.Right),
	}
}

func cloneSegments(segments []Segment) []Segment {
	if len(segments) == 0 {
		return nil
	}
	cloned := make([]Segment, len(segments))
	copy(cloned, segments)
	return cloned
}

func normalizeTextLine(line, fallback TextLine) TextLine {
	if len(line.Left) == 0 && len(line.Right) == 0 {
		return cloneTextLine(fallback)
	}
	return cloneTextLine(line)
}

func renderTextLine(width int, text TextLine, background func(int) color.Color) string {
	cells := make([]string, width)
	for col := 0; col < width; col++ {
		cells[col] = lipgloss.NewStyle().
			Background(background(col)).
			Render(" ")
	}

	writeSegments(cells, 0, text.Left, background)
	rightWidth := segmentsWidth(text.Right)
	writeSegments(cells, max(0, width-rightWidth), text.Right, background)
	return strings.Join(cells, "")
}

func writeSegments(cells []string, start int, segments []Segment, background func(int) color.Color) {
	col := start
	for _, segment := range segments {
		for _, r := range segment.Text {
			if col >= len(cells) {
				return
			}
			cells[col] = lipgloss.NewStyle().
				Background(background(col)).
				Foreground(segment.Foreground).
				Bold(segment.Bold).
				Render(string(r))
			col++
		}
	}
}

func segmentsWidth(segments []Segment) int {
	width := 0
	for _, segment := range segments {
		width += len([]rune(segment.Text))
	}
	return width
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func maxFloat(a, b float64) float64 {
	if a > b {
		return a
	}
	return b
}

func circularDistance(a, b, width int) int {
	distance := abs(a - b)
	if width <= 0 {
		return distance
	}
	return min(distance, width-distance)
}

func sameColor(a, b color.Color) bool {
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}
