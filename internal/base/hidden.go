package base

import (
	"slices"
	"strings"
	"unicode"
)

// hidden reports a character that a human reader does not see, or that disguises the
// ones around it, while a model still reads it. By Unicode property and not by a list,
// which was always missing some: everything a program may leave undrawn
// (Default_Ignorable_Code_Point), every format character, the line and paragraph
// separators, the noncharacters and the C1 controls.
func hidden(r rune) bool {
	if r < 0x80 {
		return false
	}
	return unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp, unicode.Cc, unicode.Variation_Selector,
		unicode.Other_Default_Ignorable_Code_Point, unicode.Noncharacter_Code_Point) &&
		!unicode.Is(unicode.Prepended_Concatenation_Mark, r) // format characters that are drawn
}

const (
	nonJoiner = '\u200C'
	joiner    = '\u200D'
)

// joining are the scripts whose spelling needs the joiners: Persian and Kurdish words
// are written with one, and Hindi, Bengali, Sinhala or Malayalam choose a letter's form.
var joining = []*unicode.RangeTable{
	unicode.Arabic, unicode.Syriac, unicode.Nko, unicode.Mandaic, unicode.Mongolian,
	unicode.Devanagari, unicode.Bengali, unicode.Gurmukhi, unicode.Gujarati, unicode.Oriya, unicode.Tamil,
	unicode.Telugu, unicode.Kannada, unicode.Malayalam, unicode.Sinhala, unicode.Khmer, unicode.Myanmar, unicode.Tibetan,
}

// symbol is what an emoji can be made of. The range is for emoji newer than Go's tables.
func symbol(r rune) bool {
	return r >= 0x1F000 && r <= 0x1FAFF || unicode.In(r, unicode.So, unicode.Sm) ||
		slices.Contains([]rune{0x203C, 0x2049, 0x2139, 0x3030}, r) // ‼ ⁉ ℹ 〰
}

// needed says whether the hidden character at i is one that real text needs there: one
// joiner after a letter of a script that uses them, one between two emoji, or the
// selector that gives a symbol its emoji or its text form. Never two in a row, so what
// is allowed cannot carry a message of its own.
func needed(text []rune, i int) bool {
	before := i - 1
	if before < 0 {
		return false
	}
	switch text[i] {
	case 0xFE0E, 0xFE0F:
		return symbol(text[before]) ||
			i+1 < len(text) && text[i+1] == 0x20E3 && strings.ContainsRune("0123456789#*", text[before])
	case nonJoiner, joiner:
		if text[i] == joiner && i+1 < len(text) && symbol(text[i+1]) &&
			(symbol(text[before]) || text[before] == 0xFE0F && needed(text, before)) {
			return true
		}
		for before > 0 && unicode.Is(unicode.Mn, text[before]) && unicode.Is(unicode.Inherited, text[before]) {
			before-- // a vowel sign that every script shares
		}
		return unicode.In(text[before], joining...) && unicode.In(text[before], unicode.L, unicode.M)
	}
	return false
}

// Hides says whether a text has anything that a human reader would not see.
func Hides(s string) bool {
	if !strings.ContainsFunc(s, hidden) {
		return false
	}
	text := []rune(s)
	for i, r := range text {
		if hidden(r) && !needed(text, i) {
			return true
		}
	}
	return false
}

// Printable keeps the user's own words readable in a message, without anything
// in them that could hide text or break the line.
func Printable(s string) string {
	text := []rune(s)
	shown := slices.Clone(text)
	for i, r := range text {
		if r < 0x20 || r == 0x7F || hidden(r) && !needed(text, i) {
			shown[i] = '?'
		}
	}
	return string(shown)
}
