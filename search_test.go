package logview

import (
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestSearchHighlighting(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	lv := NewLogView()
	if !lv.IsSearchHighlightingEnabled() || lv.GetSearchPattern() != "" {
		t.Fatal("expected search highlighting to start enabled with no pattern")
	}
	lv.SetRect(0, 0, 16, 2)
	lv.SetHighlightCurrentEvent(true)
	lv.SetLevelHighlighting(true)
	lv.SetHighlightPattern(`(?P<red>hit)`)
	lv.AppendEvent(&LogEvent{Level: LogLevelError, Message: "éhit hit"})
	lv.Draw(screen)

	// Searching already buffered events should not require RefreshHighlights.
	if err := lv.SetSearchPattern("hit"); err != nil {
		t.Fatal(err)
	}
	lv.SetSearchBgColor(tcell.ColorBlue)
	lv.SetSearchHighlighting(true)
	if !lv.IsSearchHighlightingEnabled() || lv.GetSearchPattern() != "hit" || lv.GetSearchBgColor() != tcell.ColorBlue {
		t.Fatal("search settings did not round-trip")
	}
	check := func(matched, other tcell.Color) {
		t.Helper()
		lv.Draw(screen)
		for x := 0; x <= 8; x++ {
			_, _, style, _ := screen.GetContent(x, 0)
			fg, bg, _ := style.Decompose()
			want := other
			if x >= 1 && x <= 3 || x >= 5 && x <= 7 {
				want = matched
				if fg != tcell.ColorRed {
					t.Errorf("cell %d lost its foreground: %v", x, fg)
				}
			}
			if bg != want {
				t.Errorf("cell %d background = %v, want %v", x, bg, want)
			}
		}
	}
	check(tcell.ColorBlue, lv.currentBgColor)
	lv.SetHighlightCurrentEvent(false)
	check(tcell.ColorBlue, lv.errorBgColor)
	lv.SetSearchHighlighting(false)
	check(lv.errorBgColor, lv.errorBgColor)
	if lv.IsSearchHighlightingEnabled() || lv.GetSearchPattern() != "hit" {
		t.Fatal("disabling search should keep the pattern")
	}
	lv.SetSearchHighlighting(true)
	if err := lv.SetSearchPattern("["); err == nil || lv.GetSearchPattern() != "hit" {
		t.Fatal("invalid expression should leave the last valid search active")
	}
	lv.SetSearchBgColor(tcell.ColorGreen)
	check(tcell.ColorGreen, lv.errorBgColor)
	if err := lv.SetSearchPattern("missing"); err != nil {
		t.Fatal(err)
	}
	check(lv.errorBgColor, lv.errorBgColor)
	if err := lv.SetSearchPattern(""); err != nil {
		t.Fatal(err)
	}
	if lv.GetSearchPattern() != "" {
		t.Fatal("empty pattern should clear search")
	}
	check(lv.errorBgColor, lv.errorBgColor)
}

func TestSearchAcrossWrappedLines(t *testing.T) {
	screen := tcell.NewSimulationScreen("UTF-8")
	if err := screen.Init(); err != nil {
		t.Fatal(err)
	}
	defer screen.Fini()
	lv := NewLogView()
	lv.SetHighlighting(false)
	lv.SetSearchHighlighting(true)
	lv.SetSearchBgColor(tcell.ColorBlue)
	if err := lv.SetSearchPattern(`abcde|ab|$`); err != nil {
		t.Fatal(err)
	}
	lv.AppendEvent(NewLogEvent("1", "éabcdeab"))
	const left = 2
	for _, height := range []int{2, 1} {
		lv.SetRect(left, 0, 4, height)
		lv.Draw(screen)
		for y := 0; y < height; y++ {
			for x := 0; x < 4; x++ {
				_, _, style, _ := screen.GetContent(left+x, y)
				_, bg, _ := style.Decompose()
				// Only the initial é lies outside the two matches.
				want := height == 1 || y > 0 || x > 0
				if (bg == tcell.ColorBlue) != want {
					t.Errorf("height %d, cell (%d, %d): background = %v", height, x, y, bg)
				}
			}
		}
	}
}
