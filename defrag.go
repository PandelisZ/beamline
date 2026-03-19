package beamline

import (
	"image/color"
	"math/rand"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

const defragTickRate = 90 * time.Millisecond

var (
	defragTrailColor = lipgloss.Color("#4f2e53")
	defragFillColor  = lipgloss.Color("#8d4f7e")
)

type defragTickMsg time.Time

type DefragRow struct {
	rng      *rand.Rand
	running  bool
	cycle    int
	activity int
	blocks   []int
	text     TextLine
}

func NewDefragRow(text TextLine) *DefragRow {
	row := &DefragRow{
		rng:     rand.New(rand.NewSource(7)),
		running: true,
		blocks:  make([]int, 30),
	}
	row.text = normalizeTextLine(text, DefaultDefragText())
	row.resetBlocks()
	return row
}

func DefaultDefragText() TextLine {
	return TextLine{
		Left: []Segment{
			{Text: " Ready", Foreground: defaultTextColor, Bold: true},
			{Text: " · ", Foreground: defaultMutedColor},
			{Text: "4 files ", Foreground: defaultTextColor, Bold: true},
			{Text: "+508", Foreground: lipgloss.Color("#2ee37a"), Bold: true},
			{Text: " ", Foreground: defaultMutedColor},
			{Text: "−4", Foreground: lipgloss.Color("#ff5e68"), Bold: true},
		},
		Right: []Segment{
			{Text: "54.4k↑ · 10.4k↓ · 52.2k agents · 9%", Foreground: defaultTextColor, Bold: true},
		},
	}
}

func (r *DefragRow) SetText(text TextLine) {
	r.text = normalizeTextLine(text, DefaultDefragText())
}

func (r *DefragRow) InitCmd() tea.Cmd {
	if !r.running {
		return nil
	}
	return defragTickCmd()
}

func (r *DefragRow) Update(msg tea.Msg) tea.Cmd {
	if !r.running {
		return nil
	}

	switch msg.(type) {
	case defragTickMsg:
		r.cycle++
		r.compact()
		r.randomize()
		return defragTickCmd()
	default:
		return nil
	}
}

func (r *DefragRow) View(width int) string {
	return renderTextLine(width, r.text, func(col int) color.Color {
		return r.backgroundColor(col)
	})
}

func (r *DefragRow) SetRunning(running bool) {
	r.running = running
}

func (r *DefragRow) Reset(width int) {
	r.cycle = 0
	r.activity = 0
	r.resetBlocks()
}

func (r *DefragRow) resetBlocks() {
	for x := range r.blocks {
		if shouldFillDefrag(x) {
			r.blocks[x] = 1 + (x % 2)
			continue
		}
		r.blocks[x] = 0
	}
}

func (r *DefragRow) compact() {
	values := make([]int, 0, len(r.blocks))
	for i := range r.blocks {
		if r.blocks[i] != 0 {
			values = append(values, r.blocks[i])
		}
		r.blocks[i] = 0
	}
	for i, value := range values {
		if i >= len(r.blocks) {
			break
		}
		r.blocks[i] = value
	}
}

func (r *DefragRow) randomize() {
	shifts := 4 + r.rng.Intn(8)
	for i := 0; i < shifts; i++ {
		x := r.rng.Intn(len(r.blocks))
		dir := 1
		if r.rng.Intn(100) < 50 {
			dir = -1
		}
		nx := x + dir
		if nx < 0 || nx >= len(r.blocks) {
			continue
		}
		r.blocks[x], r.blocks[nx] = r.blocks[nx], r.blocks[x]
	}

	toggles := max(6, len(r.blocks)/4)
	for i := 0; i < toggles; i++ {
		x := r.rng.Intn(len(r.blocks))
		switch r.rng.Intn(100) {
		case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9:
			r.blocks[x] = 0
		case 10, 11, 12, 13, 14, 15, 16, 17, 18, 19:
			r.blocks[x] = 2
		default:
			if r.blocks[x] == 0 {
				r.blocks[x] = 1 + r.rng.Intn(2)
			} else if r.rng.Intn(100) < 35 {
				r.blocks[x] = 1 + r.rng.Intn(2)
			}
		}
	}

	density := 0
	for _, value := range r.blocks {
		if value != 0 {
			density++
		}
	}
	r.activity = density
}

func (r *DefragRow) backgroundColor(col int) color.Color {
	sourceX := col % len(r.blocks)
	value := r.blocks[sourceX]
	if value == 0 {
		if r.running && (col+r.cycle)%11 == 0 {
			return lipgloss.Color("#241c36")
		}
		return lipgloss.Color("#120d1d")
	}

	if value == 2 {
		if (col+r.cycle)%5 == 0 {
			return lipgloss.Lighten(defragFillColor, 0.08)
		}
		return defragFillColor
	}

	if (col+r.cycle)%7 == 0 {
		return lipgloss.Lighten(defragTrailColor, 0.06)
	}
	return defragTrailColor
}

func defragTickCmd() tea.Cmd {
	return tea.Tick(defragTickRate, func(t time.Time) tea.Msg {
		return defragTickMsg(t)
	})
}

func shouldFillDefrag(x int) bool {
	return x < 24 && x != 0 && x != 4 && x != 10 && x != 15
}
