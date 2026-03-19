package main

import (
	"fmt"
	"image/color"
	"math/rand"
	"os"
	"strings"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/harmonica"
)

const (
	baseGridWidth  = 30
	baseGridHeight = 12
	tickRate       = 90 * time.Millisecond
)

var (
	inputBarBg = lipgloss.Color("#242833")
	textColor  = lipgloss.Color("#f2f1ff")
	mutedColor = lipgloss.Color("#6f7da3")
	trailColor = lipgloss.Color("#4f2e53")
	fillColor  = lipgloss.Color("#8d4f7e")
	hotColor   = lipgloss.Color("#ec6bb4")
	sweepColor = lipgloss.Color("#865ef3")
	sweepGlow  = lipgloss.Color("#b19cff")
)

var (
	copyStyle = lipgloss.NewStyle().
			Foreground(mutedColor)

	inputBarStyle = lipgloss.NewStyle().
			Background(inputBarBg).
			Foreground(mutedColor).
			BorderTop(true).
			BorderForeground(lipgloss.Color("#8e88b9")).
			Padding(1, 1, 0, 1)

	inputCursorStyle = lipgloss.NewStyle().
				Foreground(textColor)

	positiveStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#2ee37a")).
			Bold(true)

	negativeStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#ff5e68")).
			Bold(true)
)

type tickMsg time.Time

type loaderEffect int

const (
	loaderEffectSingle loaderEffect = iota
	loaderEffectTwin
	loaderEffectWave
	loaderEffectBloom
	loaderEffectRunway
	loaderEffectRipple
)

type loaderPalette struct {
	core color.Color
	near color.Color
	mid  color.Color
	far  color.Color
	idle color.Color
}

type loaderVariant struct {
	name        string
	detail      string
	spinner     spinner.Model
	frame       int
	effect      loaderEffect
	palette     loaderPalette
	minSpan     int
	maxSpan     int
	spanDiv     int
	labelColor  color.Color
	gradient    []color.Color
	spring      harmonica.Spring
	beamPos     float64
	beamVel     float64
	prevBeamPos float64
	tailLength  float64
	headGlow    float64
}

type particle struct {
	x       int
	y       int
	glyph   rune
	ttl     int
	maxTTL  int
	variant int
	intense bool
}

type model struct {
	width      int
	height     int
	gridWidth  int
	gridHeight int
	rng        *rand.Rand
	loaders    []loaderVariant
	cycle      int
	running    bool
	activity   int
	blocks     [][]int
	particles  []particle
}

func main() {
	p := tea.NewProgram(initialModel())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "program error: %v\n", err)
		os.Exit(1)
	}
}

func initialModel() model {
	m := model{
		width:      96,
		height:     32,
		gridWidth:  baseGridWidth,
		gridHeight: baseGridHeight,
		rng:        rand.New(rand.NewSource(7)),
		running:    true,
		blocks:     make([][]int, baseGridHeight),
	}
	m.loaders = newLoaderVariants(m.width)

	for y := range m.blocks {
		m.blocks[y] = make([]int, baseGridWidth)
		for x := range m.blocks[y] {
			if shouldFill(x, y) {
				m.blocks[y][x] = 1 + (x+y)%2
			}
		}
	}

	return m
}

func (m model) Init() tea.Cmd {
	cmds := []tea.Cmd{tickCmd()}
	cmds = append(cmds, loaderTickCmds(m.loaders)...)
	return tea.Batch(cmds...)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.loaders = newLoaderVariants(m.width)
		if m.running {
			return m, tea.Batch(loaderTickCmds(m.loaders)...)
		}
		return m, nil
	case tea.KeyPressMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case " ", "p":
			m.running = !m.running
			if m.running {
				cmds := []tea.Cmd{tickCmd()}
				cmds = append(cmds, loaderTickCmds(m.loaders)...)
				return m, tea.Batch(cmds...)
			}
			return m, nil
		case "r":
			m = initialModel()
			m.width = max(96, m.width)
			m.height = max(32, m.height)
			m.loaders = newLoaderVariants(m.width)
			cmds := []tea.Cmd{tickCmd()}
			cmds = append(cmds, loaderTickCmds(m.loaders)...)
			return m, tea.Batch(cmds...)
		}
	case spinner.TickMsg:
		if !m.running {
			return m, nil
		}

		cmds := make([]tea.Cmd, 0, len(m.loaders))
		for i := range m.loaders {
			updated, cmd := m.loaders[i].spinner.Update(msg)
			m.loaders[i].spinner = updated
			if cmd != nil {
				m.loaders[i].frame++
				if len(m.loaders[i].spinner.Spinner.Frames) > 0 {
					m.loaders[i].frame %= len(m.loaders[i].spinner.Spinner.Frames)
				}
				m.loaders[i].advanceBeam(m.width)
				cmds = append(cmds, cmd)
			}
		}
		return m, tea.Batch(cmds...)
	case tickMsg:
		if m.running {
			m.step()
			return m, tickCmd()
		}
	}

	return m, nil
}

func (m *model) step() {
	m.cycle++
	m.compact()
	m.randomizeBlocks()
}

func (m *model) compact() {
	startRow := min(m.gridHeight-1, max(0, (m.gridHeight/2)+1))
	endRow := min(m.gridHeight, startRow+1)
	values := make([]int, 0, (endRow-startRow)*m.gridWidth)

	for y := startRow; y < endRow; y++ {
		for x := 0; x < m.gridWidth; x++ {
			if m.blocks[y][x] != 0 {
				values = append(values, m.blocks[y][x])
			}
			m.blocks[y][x] = 0
		}
	}

	for i, value := range values {
		tx := i % m.gridWidth
		ty := startRow + (i / m.gridWidth)
		if ty >= endRow {
			break
		}
		m.blocks[ty][tx] = value
	}
}

func (m *model) randomizeBlocks() {
	startRow := min(m.gridHeight-1, max(0, (m.gridHeight/2)+1))
	endRow := min(m.gridHeight, startRow+1)

	shifts := 4 + m.rng.Intn(8)
	for i := 0; i < shifts; i++ {
		row := startRow + m.rng.Intn(max(1, endRow-startRow))
		x := m.rng.Intn(m.gridWidth)
		vertical := m.rng.Intn(100) < 30

		nx, ny := x, row
		dir := 1
		if m.rng.Intn(100) < 50 {
			dir = -1
		}

		if vertical {
			ny = row + dir
			if ny < startRow || ny >= endRow {
				continue
			}
		} else {
			nx = x + dir
			if nx < 0 || nx >= m.gridWidth {
				continue
			}
		}

		m.blocks[row][x], m.blocks[ny][nx] = m.blocks[ny][nx], m.blocks[row][x]
	}

	toggles := max(6, m.gridWidth/4)
	for i := 0; i < toggles; i++ {
		row := startRow + m.rng.Intn(max(1, endRow-startRow))
		x := m.rng.Intn(m.gridWidth)
		switch m.rng.Intn(100) {
		case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9:
			m.blocks[row][x] = 0
		case 10, 11, 12, 13, 14, 15, 16, 17, 18, 19:
			m.blocks[row][x] = 2
		default:
			if m.blocks[row][x] == 0 {
				m.blocks[row][x] = 1 + m.rng.Intn(2)
			} else if m.rng.Intn(100) < 35 {
				m.blocks[row][x] = 1 + m.rng.Intn(2)
			}
		}
	}

	density := 0
	for y := startRow; y < endRow; y++ {
		for x := 0; x < m.gridWidth; x++ {
			if m.blocks[y][x] != 0 {
				density++
			}
		}
	}
	m.activity = density
}

func (m model) View() tea.View {
	bodyWidth := max(1, m.width)
	loaderLines := make([]string, 0, len(m.loaders))
	for _, loader := range m.loaders {
		loaderLines = append(loaderLines, m.renderLoaderReadyLine(bodyWidth, loader))
	}
	readyLine := m.renderReadyLine(bodyWidth)
	inputLine := m.renderInputLine(bodyWidth)
	dockParts := append(loaderLines, readyLine, inputLine)
	dock := strings.Join(dockParts, "\n")
	dockHeight := lipgloss.Height(dock)
	availableHeight := max(m.height, dockHeight)
	topGap := max(0, availableHeight-dockHeight)

	content := lipgloss.NewStyle().
		Foreground(textColor).
		Render(strings.Repeat("\n", topGap) + dock)

	view := tea.NewView(content)
	view.AltScreen = true
	view.WindowTitle = "Defrag Drift"
	return view
}

func (m model) renderRepeatedCell(col, y int) string {
	sourceX := col % m.gridWidth
	value := m.blocks[y][sourceX]
	if value == 0 {
		if m.running && (col+y+m.cycle)%11 == 0 {
			return lipgloss.NewStyle().
				Foreground(lipgloss.Darken(fillColor, 0.35)).
				Render("·")
		}
		return " "
	}

	return blockCellStyle(value).Render(cellGlyph(value, col, y, false))
}

func (m model) renderCell(x, y int) string {
	value := m.blocks[y][x]
	if value == 0 {
		if m.running && (x+y+m.cycle)%11 == 0 {
			return lipgloss.NewStyle().
				Foreground(lipgloss.Darken(fillColor, 0.35)).
				Render("·")
		}
		return " "
	}

	return blockCellStyle(value).Render(cellGlyph(value, x, y, false))
}

func cellGlyph(value, x, y int, intense bool) string {
	if intense {
		if value == 1 {
			return "▊"
		}
		return "█"
	}

	palette := []string{"░", "▒", "▓", "█", "▇", "▆", "▅", "▄", "▉"}
	index := (x*5 + y*3 + value*7) % len(palette)
	if value == 1 && index > 4 {
		index = index % 5
	}
	return palette[index]
}

func blockCellStyle(value int) lipgloss.Style {
	if value == 2 {
		return lipgloss.NewStyle().Foreground(fillColor)
	}
	return lipgloss.NewStyle().Foreground(trailColor)
}

func glowCellStyle(value int) lipgloss.Style {
	if value == 2 {
		return lipgloss.NewStyle().Foreground(lipgloss.Lighten(sweepColor, 0.15))
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Lighten(fillColor, 0.18))
}

func sweepCellStyle(value int) lipgloss.Style {
	if value == 2 {
		return lipgloss.NewStyle().Foreground(sweepGlow)
	}
	return lipgloss.NewStyle().Foreground(sweepColor)
}

func particleStyle(p particle) lipgloss.Style {
	if p.intense {
		return lipgloss.NewStyle().Foreground(hotColor)
	}
	if p.variant == 2 {
		return lipgloss.NewStyle().Foreground(lipgloss.Lighten(fillColor, 0.2))
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Lighten(trailColor, 0.15))
}

func (m model) renderReadyLine(width int) string {
	row := min(m.gridHeight-1, max(0, (m.gridHeight/2)+1))
	cells := make([]string, width)
	for col := 0; col < width; col++ {
		bg := m.readyBackgroundColor(col, row)
		cells[col] = lipgloss.NewStyle().
			Background(bg).
			Render(" ")
	}

	leftSegments := []readySegment{
		{text: " Ready", foreground: textColor, bold: true},
		{text: " · ", foreground: mutedColor},
		{text: "4 files ", foreground: textColor, bold: true},
		{text: "+508", foreground: lipgloss.Color("#2ee37a"), bold: true},
		{text: " ", foreground: mutedColor},
		{text: "−4", foreground: lipgloss.Color("#ff5e68"), bold: true},
	}

	rightSegments := []readySegment{
		{text: "54.4k↑ · 10.4k↓ · 52.2k agents · 9%", foreground: textColor, bold: true},
	}

	writeReadySegments(cells, 0, row, leftSegments, m)
	writeReadySegments(cells, max(0, width-readySegmentsWidth(rightSegments)), row, rightSegments, m)
	return strings.Join(cells, "")
}

func (m model) renderLoaderReadyLine(width int, loader loaderVariant) string {
	cells := make([]string, width)
	for col := 0; col < width; col++ {
		cells[col] = lipgloss.NewStyle().
			Background(m.loaderBackgroundColor(loader, col)).
			Render(" ")
	}

	leftSegments := []readySegment{
		{text: " Ready", foreground: textColor, bold: true},
		{text: " · ", foreground: mutedColor},
		{text: "loader ", foreground: textColor, bold: true},
		{text: loader.name, foreground: loader.labelColor, bold: true},
		{text: " ", foreground: mutedColor},
		{text: "v2", foreground: textColor, bold: true},
	}

	rightSegments := []readySegment{
		{text: loader.detail, foreground: textColor, bold: true},
	}

	writeLoaderReadySegments(cells, 0, leftSegments, loader, m)
	writeLoaderReadySegments(cells, max(0, width-readySegmentsWidth(rightSegments)), rightSegments, loader, m)
	return strings.Join(cells, "")
}

func (m model) renderInputLine(width int) string {
	prompt := inputCursorStyle.Render("│ ")
	text := copyStyle.Render("space/p toggle   r reset   q quit")
	line := lipgloss.NewStyle().Width(width - 2).MaxWidth(width - 2).Render(prompt + text)
	return inputBarStyle.Width(width).MaxWidth(width).Render(line)
}

type readySegment struct {
	text       string
	foreground color.Color
	bold       bool
}

func writeReadySegments(cells []string, start, row int, segments []readySegment, m model) {
	col := start
	for _, segment := range segments {
		for _, r := range segment.text {
			if col >= len(cells) {
				return
			}

			bg := m.readyBackgroundColor(col, row)
			cells[col] = lipgloss.NewStyle().
				Background(bg).
				Foreground(segment.foreground).
				Bold(segment.bold).
				Render(string(r))
			col++
		}
	}
}

func writeLoaderReadySegments(cells []string, start int, segments []readySegment, loader loaderVariant, m model) {
	col := start
	for _, segment := range segments {
		for _, r := range segment.text {
			if col >= len(cells) {
				return
			}

			bg := m.loaderBackgroundColor(loader, col)
			cells[col] = lipgloss.NewStyle().
				Background(bg).
				Foreground(segment.foreground).
				Bold(segment.bold).
				Render(string(r))
			col++
		}
	}
}

func readySegmentsWidth(segments []readySegment) int {
	width := 0
	for _, segment := range segments {
		width += len([]rune(segment.text))
	}
	return width
}

func (m model) readyBackgroundColor(col, row int) color.Color {
	sourceX := col % m.gridWidth
	value := m.blocks[row][sourceX]
	if value == 0 {
		if m.running && (col+row+m.cycle)%11 == 0 {
			return lipgloss.Color("#241c36")
		}
		return lipgloss.Color("#120d1d")
	}

	if value == 2 {
		if (col+m.cycle)%5 == 0 {
			return lipgloss.Lighten(fillColor, 0.08)
		}
		return fillColor
	}

	if (col+m.cycle)%7 == 0 {
		return lipgloss.Lighten(trailColor, 0.06)
	}
	return trailColor
}

func (m model) loaderBackgroundColor(loader loaderVariant, col int) color.Color {
	width := max(1, m.width)
	span := loaderSpan(loader, width)
	lead := loaderLeadPosition(loader, width, span)

	switch loader.effect {
	case loaderEffectTwin:
		otherLead := maxFloat(0, float64(width-1)-loader.beamPos)
		return loaderTwinBeamColor(loader, float64(col), otherLead)
	case loaderEffectWave:
		secondLead := (lead + max(6, width/4)) % width
		distance := min(abs(col-lead), circularDistance(col, secondLead, width))
		if (col+loader.frame)%9 == 0 && distance > 4 {
			return lipgloss.Lighten(loader.palette.far, 0.08)
		}
		return loaderPaletteColor(loader.palette, distance)
	case loaderEffectBloom:
		center := width / 2
		radius := loaderBloomRadius(loader, width)
		distance := abs(col - center)
		if distance > radius {
			if distance-radius <= 2 {
				return loader.palette.far
			}
			return loader.palette.idle
		}

		edgeDistance := radius - distance
		switch {
		case edgeDistance == 0:
			return loader.palette.core
		case edgeDistance <= 2:
			return loader.palette.near
		case edgeDistance <= 5:
			return loader.palette.mid
		default:
			return loader.palette.far
		}
	case loaderEffectRipple:
		center := width / 2
		radius := loaderRippleRadius(loader, width)
		distance := abs(col - center)
		wavefront := abs(distance - radius)
		secondary := abs(distance - max(0, radius/2))
		switch {
		case wavefront == 0:
			return loader.palette.core
		case wavefront <= 2:
			return loader.palette.near
		case wavefront <= 5:
			return loader.palette.mid
		case secondary <= 1 && radius > 4:
			return loader.palette.far
		default:
			return loader.palette.idle
		}
	case loaderEffectRunway:
		mirroredLead := maxFloat(0, float64(width-1)-loader.beamPos)
		return loaderTwinBeamColor(loader, float64(col), mirroredLead)
	default:
		return loaderBeamColor(loader, float64(col), loader.beamPos)
	}
}

func loaderPaletteColor(p loaderPalette, distance int) color.Color {
	switch {
	case distance == 0:
		return p.core
	case distance == 1:
		return p.near
	case distance <= 3:
		return p.mid
	case distance <= 6:
		return p.far
	default:
		return p.idle
	}
}

func loaderLeadPosition(loader loaderVariant, width, span int) int {
	travel := max(1, width-span)
	if travel == 1 {
		return 0
	}

	frameCount := max(1, len(loader.spinner.Spinner.Frames))
	position := loader.frame
	if frameCount > 0 {
		position = position % frameCount
	}
	if position > travel {
		position = (travel * 2) - position
	}
	if position < 0 {
		position = 0
	}
	return position + (span / 2)
}

func loaderBloomRadius(loader loaderVariant, width int) int {
	frameCount := max(1, len(loader.spinner.Spinner.Frames))
	position := loader.frame
	if frameCount > 0 {
		position = position % frameCount
	}

	maxRadius := max(1, (width/2)-2)
	if maxRadius <= 1 {
		return maxRadius
	}

	if position > maxRadius {
		position = (maxRadius * 2) - position
	}
	if position < 0 {
		position = 0
	}
	return position
}

func loaderRunwayPositions(loader loaderVariant, width int) (int, int) {
	maxOffset := max(1, (width/2)-1)
	position := loader.frame
	frameCount := max(1, len(loader.spinner.Spinner.Frames))
	if frameCount > 0 {
		position = position % frameCount
	}
	if position > maxOffset {
		position = (maxOffset * 2) - position
	}
	if position < 0 {
		position = 0
	}
	return position, max(0, (width-1)-position)
}

func loaderRippleRadius(loader loaderVariant, width int) int {
	maxRadius := max(1, (width/2)-2)
	position := loader.frame
	frameCount := max(1, len(loader.spinner.Spinner.Frames))
	if frameCount > 0 {
		position = position % frameCount
	}
	if maxRadius > 0 {
		position = position % (maxRadius + 1)
	}
	return position
}

func loaderSpan(loader loaderVariant, width int) int {
	span := max(loader.minSpan, min(loader.maxSpan, width/max(1, loader.spanDiv)))
	return max(1, span)
}

func newLoaderVariants(width int) []loaderVariant {
	return []loaderVariant{
		newLoaderVariant(
			width,
			"Blue Shift",
			"fast blue sweep",
			loaderEffectSingle,
			loaderPalette{
				core: lipgloss.Color("#93f7ff"),
				near: lipgloss.Color("#41d7ff"),
				mid:  lipgloss.Color("#0f7ee8"),
				far:  lipgloss.Color("#12345e"),
				idle: lipgloss.Color("#08111f"),
			},
			lipgloss.Color("#63d6ff"),
			5,
			16,
			24,
			time.Second/60,
		),
		newLoaderVariant(
			width,
			"Knight",
			"classic red sweep",
			loaderEffectSingle,
			loaderPalette{
				core: lipgloss.Color("#ff6b8a"),
				near: lipgloss.Color("#f74a67"),
				mid:  lipgloss.Color("#8e2744"),
				far:  lipgloss.Color("#421426"),
				idle: lipgloss.Color("#12070d"),
			},
			lipgloss.Color("#ff8a8a"),
			6,
			18,
			7,
			time.Second/36,
		),
		newLoaderVariant(
			width,
			"Bloom",
			"center-out magenta bloom",
			loaderEffectBloom,
			loaderPalette{
				core: lipgloss.Color("#ffd0ff"),
				near: lipgloss.Color("#ff7de8"),
				mid:  lipgloss.Color("#9b3cff"),
				far:  lipgloss.Color("#32124f"),
				idle: lipgloss.Color("#0f0817"),
			},
			lipgloss.Color("#ff9cf0"),
			4,
			12,
			8,
			time.Second/44,
		),
		newLoaderVariant(
			width,
			"Runway",
			"crush-inspired catwalk converge",
			loaderEffectRunway,
			loaderPalette{
				core: lipgloss.Color("#fff2b5"),
				near: lipgloss.Color("#ffbf6e"),
				mid:  lipgloss.Color("#8f4d25"),
				far:  lipgloss.Color("#2c160b"),
				idle: lipgloss.Color("#0d0906"),
			},
			lipgloss.Color("#ffd98e"),
			4,
			12,
			10,
			time.Second/48,
		),
		newLoaderVariant(
			width,
			"Twin Beam",
			"my mirrored amber sweep",
			loaderEffectTwin,
			loaderPalette{
				core: lipgloss.Color("#ffd88a"),
				near: lipgloss.Color("#ffb347"),
				mid:  lipgloss.Color("#8c4e12"),
				far:  lipgloss.Color("#34210d"),
				idle: lipgloss.Color("#120d08"),
			},
			lipgloss.Color("#ffd173"),
			5,
			14,
			9,
			time.Second/42,
		),
		newLoaderVariant(
			width,
			"Ripple",
			"cool rings pulsing from center",
			loaderEffectRipple,
			loaderPalette{
				core: lipgloss.Color("#d8f8ff"),
				near: lipgloss.Color("#7ce7ff"),
				mid:  lipgloss.Color("#2f8fd8"),
				far:  lipgloss.Color("#16395f"),
				idle: lipgloss.Color("#08101d"),
			},
			lipgloss.Color("#9eeeff"),
			4,
			12,
			8,
			time.Second/40,
		),
		newLoaderVariant(
			width,
			"Aurora",
			"my violet teal wave",
			loaderEffectWave,
			loaderPalette{
				core: lipgloss.Color("#d5b9ff"),
				near: lipgloss.Color("#7bf0ff"),
				mid:  lipgloss.Color("#6e55ff"),
				far:  lipgloss.Color("#24315f"),
				idle: lipgloss.Color("#0a0d1d"),
			},
			lipgloss.Color("#b7adff"),
			8,
			22,
			6,
			time.Second/34,
		),
	}
}

func newLoaderVariant(
	width int,
	name string,
	detail string,
	effect loaderEffect,
	palette loaderPalette,
	labelColor color.Color,
	minSpan int,
	maxSpan int,
	spanDiv int,
	fps time.Duration,
) loaderVariant {
	span := max(minSpan, min(maxSpan, width/max(1, spanDiv)))
	frameCount := loaderFrameCount(effect, width, span)
	frames := make([]string, frameCount)
	for i := range frames {
		frames[i] = "•"
	}

	fpsFrames := max(1, int(time.Second/fps))
	beamStart := float64(loaderLeadPositionForFrame(effect, width, span, 0, frameCount))

	return loaderVariant{
		name:   name,
		detail: detail,
		spinner: spinner.New(
			spinner.WithSpinner(spinner.Spinner{
				Frames: frames,
				FPS:    fps,
			}),
		),
		effect:      effect,
		palette:     palette,
		minSpan:     minSpan,
		maxSpan:     maxSpan,
		spanDiv:     spanDiv,
		labelColor:  labelColor,
		gradient:    lipgloss.Blend1D(24, palette.idle, palette.far, palette.mid, palette.near, palette.core),
		spring:      harmonica.NewSpring(harmonica.FPS(fpsFrames), 11.0, 0.72),
		beamPos:     beamStart,
		prevBeamPos: beamStart,
		tailLength:  maxFloat(10, float64(span)*2.4),
		headGlow:    maxFloat(2, float64(span)/2),
	}
}

func (l *loaderVariant) advanceBeam(width int) {
	if !loaderUsesBeam(l.effect) {
		return
	}

	span := loaderSpan(*l, max(1, width))
	frameCount := max(1, len(l.spinner.Spinner.Frames))
	target := float64(loaderLeadPositionForFrame(l.effect, max(1, width), span, l.frame, frameCount))
	l.prevBeamPos = l.beamPos
	l.beamPos, l.beamVel = l.spring.Update(l.beamPos, l.beamVel, target)
}

func loaderFrameCount(effect loaderEffect, width, span int) int {
	switch effect {
	case loaderEffectBloom:
		maxRadius := max(1, (width/2)-2)
		return (maxRadius * 2) + 1
	case loaderEffectRunway:
		maxOffset := max(1, (width/2)-1)
		return (maxOffset * 2) + 1
	case loaderEffectRipple:
		maxRadius := max(1, (width/2)-2)
		return maxRadius + 1
	}

	travel := max(1, width-span)
	return (travel * 2) + 1
}

func loaderTickCmds(loaders []loaderVariant) []tea.Cmd {
	cmds := make([]tea.Cmd, 0, len(loaders))
	for _, loader := range loaders {
		cmds = append(cmds, func(l spinner.Model) tea.Cmd {
			return func() tea.Msg {
				return l.Tick()
			}
		}(loader.spinner))
	}
	return cmds
}

func loaderUsesBeam(effect loaderEffect) bool {
	switch effect {
	case loaderEffectSingle, loaderEffectTwin, loaderEffectRunway:
		return true
	default:
		return false
	}
}

func loaderLeadPositionForFrame(effect loaderEffect, width, span, frame, frameCount int) int {
	if effect == loaderEffectRunway {
		maxOffset := max(1, (width/2)-1)
		position := frame
		if frameCount > 0 {
			position = position % frameCount
		}
		if position > maxOffset {
			position = (maxOffset * 2) - position
		}
		if position < 0 {
			position = 0
		}
		return position
	}

	travel := max(1, width-span)
	if travel == 1 {
		return 0
	}

	position := frame
	if frameCount > 0 {
		position = position % frameCount
	}
	if position > travel {
		position = (travel * 2) - position
	}
	if position < 0 {
		position = 0
	}
	return position + (span / 2)
}

func loaderBeamColor(loader loaderVariant, col float64, lead float64) color.Color {
	direction := lead - loader.prevBeamPos
	if direction == 0 {
		direction = 1
	}

	frontDistance := col - lead
	if direction < 0 {
		frontDistance = lead - col
	}

	if frontDistance >= 0 {
		if frontDistance > loader.headGlow {
			return loader.palette.idle
		}
		intensity := 1 - (frontDistance / loader.headGlow)
		return loaderGradientColor(loader.gradient, 0.72+(intensity*0.28))
	}

	tailDistance := -frontDistance
	if tailDistance > loader.tailLength {
		return loader.palette.idle
	}
	intensity := 1 - (tailDistance / loader.tailLength)
	return loaderGradientColor(loader.gradient, intensity)
}

func loaderTwinBeamColor(loader loaderVariant, col float64, mirroredLead float64) color.Color {
	leftColor := loaderBeamColor(loader, col, loader.beamPos)
	rightColor := loaderBeamColor(loader, col, mirroredLead)

	leftRank := loaderColorRank(loader, leftColor)
	rightRank := loaderColorRank(loader, rightColor)
	if rightRank > leftRank {
		return rightColor
	}
	return leftColor
}

func loaderColorRank(loader loaderVariant, c color.Color) int {
	for i := len(loader.gradient) - 1; i >= 0; i-- {
		if sameColor(loader.gradient[i], c) {
			return i
		}
	}
	return -1
}

func loaderGradientColor(gradient []color.Color, intensity float64) color.Color {
	if len(gradient) == 0 {
		return color.RGBA{}
	}
	if intensity <= 0 {
		return gradient[0]
	}
	if intensity >= 1 {
		return gradient[len(gradient)-1]
	}
	index := int(intensity * float64(len(gradient)-1))
	if index < 0 {
		index = 0
	}
	if index >= len(gradient) {
		index = len(gradient) - 1
	}
	return gradient[index]
}

func tickCmd() tea.Cmd {
	return tea.Tick(tickRate, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func shouldFill(x, y int) bool {
	if y%3 == 0 {
		return x < 28 && x != 1 && x != 11 && x != 14 && x != 17 && x != 23
	}
	if y%3 == 1 {
		return x < 26 && x != 2 && x != 6 && x != 9 && x != 13 && x != 19
	}
	return x < 24 && x != 0 && x != 4 && x != 10 && x != 15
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

func sameColor(a, b color.Color) bool {
	ar, ag, ab, aa := a.RGBA()
	br, bg, bb, ba := b.RGBA()
	return ar == br && ag == bg && ab == bb && aa == ba
}

func circularDistance(a, b, width int) int {
	distance := abs(a - b)
	if width <= 0 {
		return distance
	}
	return min(distance, width-distance)
}
