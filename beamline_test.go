package beamline

import (
	"regexp"
	"strings"
	"testing"
)

var testANSIPattern = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSITest(value string) string {
	return testANSIPattern.ReplaceAllString(value, "")
}

func TestLoaderRowUsesCustomText(t *testing.T) {
	row := NewLoaderRow(LoaderBlueShift, TextLine{
		Left: []Segment{
			{Text: " Status", Foreground: defaultTextColor, Bold: true},
		},
		Right: []Segment{
			{Text: "custom loader", Foreground: defaultTextColor, Bold: true},
		},
	})

	view := stripANSITest(row.View(80))
	if !strings.Contains(view, "Status") {
		t.Fatal("loader row is missing custom left text")
	}
	if !strings.Contains(view, "custom loader") {
		t.Fatal("loader row is missing custom right text")
	}
}

func TestDefragRowUsesCustomText(t *testing.T) {
	row := NewDefragRow(TextLine{
		Left: []Segment{
			{Text: " Queue", Foreground: defaultTextColor, Bold: true},
		},
		Right: []Segment{
			{Text: "metrics", Foreground: defaultTextColor, Bold: true},
		},
	})

	view := stripANSITest(row.View(80))
	if !strings.Contains(view, "Queue") {
		t.Fatal("defrag row is missing custom left text")
	}
	if !strings.Contains(view, "metrics") {
		t.Fatal("defrag row is missing custom right text")
	}
}

func TestStackRendersInputLine(t *testing.T) {
	stack := NewStack(
		NewLoaderRow(LoaderKnight, DefaultLoaderText(LoaderKnight)),
		NewDefragRow(DefaultDefragText()),
	)
	stack.Input.Text = "demo input"

	view := stripANSITest(stack.View(80))
	if !strings.Contains(view, "demo input") {
		t.Fatal("stack view is missing the input line")
	}
}
