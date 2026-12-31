package logview

import (
	"regexp"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
)

// SetSearchPattern sets the Go regular expression used for search highlighting.
// An empty pattern clears the search. An invalid pattern leaves the current
// search unchanged. Changes apply on the next draw, including existing events.
func (lv *LogView) SetSearchPattern(pattern string) error {
	var re *regexp.Regexp
	if pattern != "" {
		var err error
		re, err = regexp.Compile(pattern)
		if err != nil {
			return err
		}
	}

	lv.Lock()
	defer lv.Unlock()
	lv.searchPattern = re
	return nil
}

// GetSearchPattern returns the current search expression, or "" if unset.
func (lv *LogView) GetSearchPattern() string {
	lv.RLock()
	defer lv.RUnlock()

	if lv.searchPattern == nil {
		return ""
	}
	return lv.searchPattern.String()
}

// SetSearchHighlighting shows or hides matches without clearing the pattern.
func (lv *LogView) SetSearchHighlighting(enabled bool) {
	lv.Lock()
	defer lv.Unlock()

	lv.searchHighlighting = enabled
}

// IsSearchHighlightingEnabled reports whether search matches are highlighted.
func (lv *LogView) IsSearchHighlightingEnabled() bool {
	lv.RLock()
	defer lv.RUnlock()

	return lv.searchHighlighting
}

// SetSearchBgColor sets the background of search matches. It takes precedence
// over the current event, log level and named highlight groups.
func (lv *LogView) SetSearchBgColor(color tcell.Color) {
	lv.Lock()
	defer lv.Unlock()

	lv.searchBgColor = color
}

// GetSearchBgColor returns the background color of search matches.
func (lv *LogView) GetSearchBgColor() tcell.Color {
	lv.RLock()
	defer lv.RUnlock()

	return lv.searchBgColor
}

// Match the complete message so a hit can span multiple screen lines.
// regexp returns byte offsets, while wrapped lines use rune offsets.
func (lv *LogView) searchMatches(event *logEventLine) []bool {
	if !lv.searchHighlighting || lv.searchPattern == nil {
		return nil
	}
	text := event.message()
	matches := lv.searchPattern.FindAllStringIndex(text, -1)
	if len(matches) == 0 {
		return nil
	}

	hits := make([]bool, len(event.Runes))
	bytePos, runePos := 0, 0
	for _, match := range matches {
		runePos += utf8.RuneCountInString(text[bytePos:match[0]])
		for range text[match[0]:match[1]] {
			hits[runePos] = true
			runePos++
		}
		bytePos = match[1]
	}
	return hits
}

func (lv *LogView) searchStyle(style tcell.Style, hits []bool, pos int) tcell.Style {
	if hits != nil && hits[pos] {
		return style.Background(lv.searchBgColor)
	}
	return style
}
