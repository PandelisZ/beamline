package main

import (
	"strings"
	"testing"
)

func TestViewHasStableLineStructure(t *testing.T) {
	m := initialModel()
	view := m.View().Content

	if strings.Contains(view, "\n\n\n\n") {
		t.Fatal("view contains excessive blank lines")
	}

	for _, marker := range []string{"R", "e", "a", "d", "y"} {
		if !strings.Contains(view, marker) {
			t.Fatal("view is missing the ready line")
		}
	}

	if !strings.Contains(view, "space/p toggle   r reset   q quit") {
		t.Fatal("view is missing the help text")
	}
}

func TestCellGlyphUsesUnicodeDensity(t *testing.T) {
	glyphs := map[string]bool{}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			glyphs[cellGlyph(2, x, y, false)] = true
		}
	}

	required := []string{"░", "▒", "▓", "█", "▇", "▆", "▅", "▄", "▉"}
	for _, glyph := range required {
		if !glyphs[glyph] {
			t.Fatalf("expected glyph %q to be used", glyph)
		}
	}
}
