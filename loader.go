package beamline

import (
	"image/color"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/harmonica"
)

type LoaderKind int

const (
	LoaderBlueShift LoaderKind = iota
	LoaderKnight
	LoaderBloom
	LoaderRunway
	LoaderTwinBeam
	LoaderRipple
	LoaderAurora
)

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

type loaderDefinition struct {
	kind       LoaderKind
	name       string
	detail     string
	effect     loaderEffect
	palette    loaderPalette
	labelColor color.Color
	minSpan    int
	maxSpan    int
	spanDiv    int
	fps        time.Duration
}

type LoaderRow struct {
	width       int
	running     bool
	text        TextLine
	definition  loaderDefinition
	spinner     spinner.Model
	frame       int
	gradient    []color.Color
	spring      harmonica.Spring
	beamPos     float64
	beamVel     float64
	prevBeamPos float64
	tailLength  float64
	headGlow    float64
}

func AvailableLoaderKinds() []LoaderKind {
	return []LoaderKind{
		LoaderBlueShift,
		LoaderKnight,
		LoaderBloom,
		LoaderRunway,
		LoaderTwinBeam,
		LoaderRipple,
		LoaderAurora,
	}
}

func DefaultLoaderText(kind LoaderKind) TextLine {
	def := loaderDefinitionFor(kind)
	return TextLine{
		Left: []Segment{
			{Text: " Ready", Foreground: defaultTextColor, Bold: true},
			{Text: " · ", Foreground: defaultMutedColor},
			{Text: "loader ", Foreground: defaultTextColor, Bold: true},
			{Text: def.name, Foreground: def.labelColor, Bold: true},
			{Text: " ", Foreground: defaultMutedColor},
			{Text: "v2", Foreground: defaultTextColor, Bold: true},
		},
		Right: []Segment{
			{Text: def.detail, Foreground: defaultTextColor, Bold: true},
		},
	}
}

func NewLoaderRow(kind LoaderKind, text TextLine) *LoaderRow {
	row := &LoaderRow{
		width:      96,
		running:    true,
		definition: loaderDefinitionFor(kind),
	}
	row.text = normalizeTextLine(text, DefaultLoaderText(kind))
	row.resetAnimation(row.width)
	return row
}

func (r *LoaderRow) SetText(text TextLine) {
	r.text = normalizeTextLine(text, DefaultLoaderText(r.definition.kind))
}

func (r *LoaderRow) InitCmd() tea.Cmd {
	if !r.running {
		return nil
	}
	return loaderTickCmd(r.spinner)
}

func (r *LoaderRow) Update(msg tea.Msg) tea.Cmd {
	if !r.running {
		return nil
	}

	updated, cmd := r.spinner.Update(msg)
	r.spinner = updated
	if cmd != nil {
		r.frame++
		if len(r.spinner.Spinner.Frames) > 0 {
			r.frame %= len(r.spinner.Spinner.Frames)
		}
		r.advanceBeam(r.width)
	}
	return cmd
}

func (r *LoaderRow) View(width int) string {
	if width != r.width {
		r.Reset(width)
	}
	return renderTextLine(width, r.text, func(col int) color.Color {
		return r.backgroundColor(col)
	})
}

func (r *LoaderRow) SetRunning(running bool) {
	r.running = running
}

func (r *LoaderRow) Reset(width int) {
	r.width = max(1, width)
	r.frame = 0
	r.beamVel = 0
	r.resetAnimation(r.width)
}

func (r *LoaderRow) resetAnimation(width int) {
	span := loaderSpan(r.definition, width)
	frameCount := loaderFrameCount(r.definition.effect, width, span)
	frames := make([]string, frameCount)
	for i := range frames {
		frames[i] = "•"
	}

	fpsFrames := max(1, int(time.Second/r.definition.fps))
	beamStart := float64(loaderLeadPositionForFrame(r.definition.effect, width, span, 0, frameCount))

	r.spinner = spinner.New(
		spinner.WithSpinner(spinner.Spinner{
			Frames: frames,
			FPS:    r.definition.fps,
		}),
	)
	r.gradient = lipgloss.Blend1D(24, r.definition.palette.idle, r.definition.palette.far, r.definition.palette.mid, r.definition.palette.near, r.definition.palette.core)
	r.spring = harmonica.NewSpring(harmonica.FPS(fpsFrames), 11.0, 0.72)
	r.beamPos = beamStart
	r.prevBeamPos = beamStart
	r.tailLength = maxFloat(10, float64(span)*2.4)
	r.headGlow = maxFloat(2, float64(span)/2)
}

func (r *LoaderRow) advanceBeam(width int) {
	if !loaderUsesBeam(r.definition.effect) {
		return
	}

	span := loaderSpan(r.definition, max(1, width))
	frameCount := max(1, len(r.spinner.Spinner.Frames))
	target := float64(loaderLeadPositionForFrame(r.definition.effect, max(1, width), span, r.frame, frameCount))
	r.prevBeamPos = r.beamPos
	r.beamPos, r.beamVel = r.spring.Update(r.beamPos, r.beamVel, target)
}

func (r *LoaderRow) backgroundColor(col int) color.Color {
	width := max(1, r.width)
	span := loaderSpan(r.definition, width)
	lead := loaderLeadPosition(r.frame, len(r.spinner.Spinner.Frames), width, span)

	switch r.definition.effect {
	case loaderEffectTwin:
		otherLead := maxFloat(0, float64(width-1)-r.beamPos)
		return loaderTwinBeamColor(r.gradient, r.definition.palette.idle, r.beamPos, otherLead, r.prevBeamPos, r.tailLength, r.headGlow, float64(col))
	case loaderEffectWave:
		secondLead := (lead + max(6, width/4)) % width
		distance := min(abs(col-lead), circularDistance(col, secondLead, width))
		if (col+r.frame)%9 == 0 && distance > 4 {
			return lipgloss.Lighten(r.definition.palette.far, 0.08)
		}
		return loaderPaletteColor(r.definition.palette, distance)
	case loaderEffectBloom:
		return bloomColor(r.definition.palette, loaderBloomRadius(r.frame, len(r.spinner.Spinner.Frames), width), width, col)
	case loaderEffectRipple:
		return rippleColor(r.definition.palette, loaderRippleRadius(r.frame, len(r.spinner.Spinner.Frames), width), width, col)
	case loaderEffectRunway:
		mirroredLead := maxFloat(0, float64(width-1)-r.beamPos)
		return loaderTwinBeamColor(r.gradient, r.definition.palette.idle, r.beamPos, mirroredLead, r.prevBeamPos, r.tailLength, r.headGlow, float64(col))
	default:
		return loaderBeamColor(r.gradient, r.definition.palette.idle, r.beamPos, r.prevBeamPos, r.tailLength, r.headGlow, float64(col))
	}
}

func loaderDefinitionFor(kind LoaderKind) loaderDefinition {
	switch kind {
	case LoaderBlueShift:
		return loaderDefinition{
			kind:       kind,
			name:       "Blue Shift",
			detail:     "fast blue sweep",
			effect:     loaderEffectSingle,
			labelColor: lipgloss.Color("#63d6ff"),
			palette: loaderPalette{
				core: lipgloss.Color("#93f7ff"),
				near: lipgloss.Color("#41d7ff"),
				mid:  lipgloss.Color("#0f7ee8"),
				far:  lipgloss.Color("#12345e"),
				idle: lipgloss.Color("#08111f"),
			},
			minSpan: 5,
			maxSpan: 16,
			spanDiv: 24,
			fps:     time.Second / 60,
		}
	case LoaderKnight:
		return loaderDefinition{
			kind:       kind,
			name:       "Knight",
			detail:     "classic red sweep",
			effect:     loaderEffectSingle,
			labelColor: lipgloss.Color("#ff8a8a"),
			palette: loaderPalette{
				core: lipgloss.Color("#ff6b8a"),
				near: lipgloss.Color("#f74a67"),
				mid:  lipgloss.Color("#8e2744"),
				far:  lipgloss.Color("#421426"),
				idle: lipgloss.Color("#12070d"),
			},
			minSpan: 6,
			maxSpan: 18,
			spanDiv: 7,
			fps:     time.Second / 36,
		}
	case LoaderBloom:
		return loaderDefinition{
			kind:       kind,
			name:       "Bloom",
			detail:     "center-out magenta bloom",
			effect:     loaderEffectBloom,
			labelColor: lipgloss.Color("#ff9cf0"),
			palette: loaderPalette{
				core: lipgloss.Color("#ffd0ff"),
				near: lipgloss.Color("#ff7de8"),
				mid:  lipgloss.Color("#9b3cff"),
				far:  lipgloss.Color("#32124f"),
				idle: lipgloss.Color("#0f0817"),
			},
			minSpan: 4,
			maxSpan: 12,
			spanDiv: 8,
			fps:     time.Second / 44,
		}
	case LoaderRunway:
		return loaderDefinition{
			kind:       kind,
			name:       "Runway",
			detail:     "crush-inspired catwalk converge",
			effect:     loaderEffectRunway,
			labelColor: lipgloss.Color("#ffd98e"),
			palette: loaderPalette{
				core: lipgloss.Color("#fff2b5"),
				near: lipgloss.Color("#ffbf6e"),
				mid:  lipgloss.Color("#8f4d25"),
				far:  lipgloss.Color("#2c160b"),
				idle: lipgloss.Color("#0d0906"),
			},
			minSpan: 4,
			maxSpan: 12,
			spanDiv: 10,
			fps:     time.Second / 48,
		}
	case LoaderTwinBeam:
		return loaderDefinition{
			kind:       kind,
			name:       "Twin Beam",
			detail:     "my mirrored amber sweep",
			effect:     loaderEffectTwin,
			labelColor: lipgloss.Color("#ffd173"),
			palette: loaderPalette{
				core: lipgloss.Color("#ffd88a"),
				near: lipgloss.Color("#ffb347"),
				mid:  lipgloss.Color("#8c4e12"),
				far:  lipgloss.Color("#34210d"),
				idle: lipgloss.Color("#120d08"),
			},
			minSpan: 5,
			maxSpan: 14,
			spanDiv: 9,
			fps:     time.Second / 42,
		}
	case LoaderRipple:
		return loaderDefinition{
			kind:       kind,
			name:       "Ripple",
			detail:     "cool rings pulsing from center",
			effect:     loaderEffectRipple,
			labelColor: lipgloss.Color("#9eeeff"),
			palette: loaderPalette{
				core: lipgloss.Color("#d8f8ff"),
				near: lipgloss.Color("#7ce7ff"),
				mid:  lipgloss.Color("#2f8fd8"),
				far:  lipgloss.Color("#16395f"),
				idle: lipgloss.Color("#08101d"),
			},
			minSpan: 4,
			maxSpan: 12,
			spanDiv: 8,
			fps:     time.Second / 40,
		}
	default:
		return loaderDefinition{
			kind:       kind,
			name:       "Aurora",
			detail:     "my violet teal wave",
			effect:     loaderEffectWave,
			labelColor: lipgloss.Color("#b7adff"),
			palette: loaderPalette{
				core: lipgloss.Color("#d5b9ff"),
				near: lipgloss.Color("#7bf0ff"),
				mid:  lipgloss.Color("#6e55ff"),
				far:  lipgloss.Color("#24315f"),
				idle: lipgloss.Color("#0a0d1d"),
			},
			minSpan: 8,
			maxSpan: 22,
			spanDiv: 6,
			fps:     time.Second / 34,
		}
	}
}

func loaderUsesBeam(effect loaderEffect) bool {
	switch effect {
	case loaderEffectSingle, loaderEffectTwin, loaderEffectRunway:
		return true
	default:
		return false
	}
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
	default:
		travel := max(1, width-span)
		return (travel * 2) + 1
	}
}

func loaderLeadPosition(frame, frameCount, width, span int) int {
	travel := max(1, width-span)
	if travel == 1 {
		return 0
	}

	position := frame
	if frameCount > 0 {
		position %= frameCount
	}
	if position > travel {
		position = (travel * 2) - position
	}
	if position < 0 {
		position = 0
	}
	return position + (span / 2)
}

func loaderLeadPositionForFrame(effect loaderEffect, width, span, frame, frameCount int) int {
	if effect == loaderEffectRunway {
		maxOffset := max(1, (width/2)-1)
		position := frame
		if frameCount > 0 {
			position %= frameCount
		}
		if position > maxOffset {
			position = (maxOffset * 2) - position
		}
		if position < 0 {
			position = 0
		}
		return position
	}
	return loaderLeadPosition(frame, frameCount, width, span)
}

func loaderSpan(def loaderDefinition, width int) int {
	span := max(def.minSpan, min(def.maxSpan, width/max(1, def.spanDiv)))
	return max(1, span)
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

func loaderTickCmd(m spinner.Model) tea.Cmd {
	return func() tea.Msg {
		return m.Tick()
	}
}

func loaderBeamColor(gradient []color.Color, idle color.Color, lead, previous, tailLength, headGlow, col float64) color.Color {
	direction := lead - previous
	if direction == 0 {
		direction = 1
	}

	frontDistance := col - lead
	if direction < 0 {
		frontDistance = lead - col
	}

	if frontDistance >= 0 {
		if frontDistance > headGlow {
			return idle
		}
		intensity := 1 - (frontDistance / headGlow)
		return loaderGradientColor(gradient, 0.72+(intensity*0.28))
	}

	tailDistance := -frontDistance
	if tailDistance > tailLength {
		return idle
	}
	intensity := 1 - (tailDistance / tailLength)
	return loaderGradientColor(gradient, intensity)
}

func loaderTwinBeamColor(gradient []color.Color, idle color.Color, primary, mirrored, previous, tailLength, headGlow, col float64) color.Color {
	leftColor := loaderBeamColor(gradient, idle, primary, previous, tailLength, headGlow, col)
	rightColor := loaderBeamColor(gradient, idle, mirrored, 0, tailLength, headGlow, col)

	leftRank := gradientRank(gradient, leftColor)
	rightRank := gradientRank(gradient, rightColor)
	if rightRank > leftRank {
		return rightColor
	}
	return leftColor
}

func bloomColor(p loaderPalette, radius, width, col int) color.Color {
	center := width / 2
	distance := abs(col - center)
	if distance > radius {
		if distance-radius <= 2 {
			return p.far
		}
		return p.idle
	}

	edgeDistance := radius - distance
	switch {
	case edgeDistance == 0:
		return p.core
	case edgeDistance <= 2:
		return p.near
	case edgeDistance <= 5:
		return p.mid
	default:
		return p.far
	}
}

func rippleColor(p loaderPalette, radius, width, col int) color.Color {
	center := width / 2
	distance := abs(col - center)
	wavefront := abs(distance - radius)
	secondary := abs(distance - max(0, radius/2))
	switch {
	case wavefront == 0:
		return p.core
	case wavefront <= 2:
		return p.near
	case wavefront <= 5:
		return p.mid
	case secondary <= 1 && radius > 4:
		return p.far
	default:
		return p.idle
	}
}

func loaderBloomRadius(frame, frameCount, width int) int {
	position := frame
	if frameCount > 0 {
		position %= frameCount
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

func loaderRippleRadius(frame, frameCount, width int) int {
	maxRadius := max(1, (width/2)-2)
	position := frame
	if frameCount > 0 {
		position %= frameCount
	}
	if maxRadius > 0 {
		position %= maxRadius + 1
	}
	return position
}

func gradientRank(gradient []color.Color, c color.Color) int {
	for i := len(gradient) - 1; i >= 0; i-- {
		if sameColor(gradient[i], c) {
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
