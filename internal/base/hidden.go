package base

import (
	"fmt"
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

var rightToLeft = []*unicode.RangeTable{
	unicode.Hebrew, unicode.Arabic, unicode.Syriac, unicode.Thaana, unicode.Nko, unicode.Mandaic, unicode.Samaritan, unicode.Adlam,
}

// flags are the three that are not a pair of letters, each written with tags after a black flag.
var flags = [][]rune{tagged("gbeng"), tagged("gbsct"), tagged("gbwls")}

func tagged(region string) []rune {
	flag := []rune{0x1F3F4}
	for _, c := range region {
		flag = append(flag, 0xE0000+c)
	}
	return append(flag, 0xE007F)
}

// needed says whether the hidden character at i is one that real text needs there. Never
// two in a row, aside from the tags of a flag, so what is allowed is hard to write a
// message with.
func needed(text []rune, i int) bool {
	before, after := rune(0), rune(0)
	if i > 0 {
		before = text[i-1]
	}
	if i+1 < len(text) {
		after = text[i+1]
	}
	switch r := text[i]; {
	case r == 0xFE0E || r == 0xFE0F:
		return symbol(before) || after == 0x20E3 && strings.ContainsRune("0123456789#*", before)
	case r == joiner && symbol(after) && (symbol(before) || before == 0xFE0F && needed(text, i-1)):
		return true
	case r == nonJoiner && unicode.Is(unicode.Arabic, after) && unicode.IsLetter(after) &&
		(before == '`' || unicode.IsDigit(before) || unicode.Is(unicode.Latin, before)):
		return true // the plural of a foreign word, as in "PDF" and its Persian ending
	case r == nonJoiner || r == joiner:
		at := i - 1
		for at > 0 && unicode.Is(unicode.Mn, text[at]) && unicode.Is(unicode.Inherited, text[at]) {
			at-- // a vowel sign that every script shares
		}
		return at >= 0 && unicode.In(text[at], joining...) && unicode.In(text[at], unicode.L, unicode.M)
	case r == 0x200E || r == 0x200F:
		return !hidden(before) && !hidden(after) && besideRightToLeft(text, i)
	case r >= 0xE0100 && r <= 0xE011F: // the ones that the registry of ideographs uses (2025-07-14)
		return unicode.Is(unicode.Ideographic, before)
	case r >= 0xFE00 && r <= 0xFE02: // where the sign sits in its square
		return unicode.Is(unicode.P, before) && (before >= 0x3001 && before <= 0x303F || before >= 0xFF01 && before <= 0xFF65 ||
			before >= 0x2018 && before <= 0x201D)
	case r >= 0xE0020 && r <= 0xE007F:
		start := i
		for start > 0 && i-start < len(flags[0]) && text[start] != flags[0][0] {
			start--
		}
		for _, flag := range flags {
			if end := start + len(flag); i < end && end <= len(text) && slices.Equal(text[start:end], flag) {
				return true
			}
		}
	}
	return false
}

// besideRightToLeft: a direction mark keeps a foreign word or a sign in its place, so the
// nearest letter on one side is of a right-to-left script, or the one before that word is.
func besideRightToLeft(text []rune, i int) bool {
	const far = 64 // a line with no letters must not be read again for each mark
	letter := func(at, step int) bool {
		for n := 0; at >= 0 && at < len(text) && text[at] != '\n' && n < far; at, n = at+step, n+1 {
			if unicode.IsLetter(text[at]) {
				return unicode.In(text[at], rightToLeft...)
			}
		}
		return false
	}
	word := i - 1
	for word >= 0 && i-word < far && !unicode.IsSpace(text[word]) {
		word--
	}
	return letter(i+1, 1) || letter(i-1, -1) || word >= 0 && text[word] != '\n' && letter(word, -1)
}

// Found is one or more hidden characters in a row.
type Found struct {
	Rune   rune // the first
	Count  int
	at     int    // its place in the line, from 1
	before string // the word it comes after, printable and short
}

// Hidden finds everything in a line that a human reader would not see.
func Hidden(line string) []Found {
	if !strings.ContainsFunc(line, hidden) {
		return nil
	}
	var found []Found
	text := []rune(line)
	last := -2
	for i, r := range text {
		if !hidden(r) || needed(text, i) {
			continue
		}
		if last == i-1 {
			found[len(found)-1].Count++
		} else {
			found = append(found, Found{r, 1, i + 1, wordBefore(text[:i])})
		}
		last = i
	}
	return found
}

func wordBefore(text []rune) string {
	const most = 20
	end := len(text)
	for end > 0 && unicode.IsSpace(text[end-1]) {
		end--
	}
	start := end
	for start > 0 && end-start < most && !unicode.IsSpace(text[start-1]) {
		start--
	}
	return strings.ReplaceAll(Printable(string(text[start:end])), `"`, "'")
}

// Harmless says whether it is a stray sign of the kind that comes with text copied from a
// web page or a PDF. The rest can carry a text of its own or show a line in another order.
func (f Found) Harmless() bool {
	return f.Count == 1 && strings.ContainsRune("\u00AD\u200B\u200C\u200D\u200E\u200F\u2028\u2029\u2060\uFEFF", f.Rune)
}

func (f Found) String() string {
	where := "at the start of the line"
	if f.before != "" {
		where = `after "` + f.before + `"`
	}
	what := fmt.Sprintf("%s (U+%04X)", nameOf(f.Rune), f.Rune)
	if f.Count > 1 {
		what = fmt.Sprintf("%d invisible characters in a row, the first one %s", f.Count, what)
	}
	return fmt.Sprintf("character %d, %s: %s", f.at, where, what)
}

var names = map[rune]string{
	0x00AD: "a soft hyphen", 0x061C: "an Arabic letter mark", 0x200B: "a zero-width space", 0x200C: "a zero-width non-joiner",
	0x200D: "a zero-width joiner", 0x200E: "a left-to-right mark", 0x200F: "a right-to-left mark", 0x2028: "a line separator",
	0x2029: "a paragraph separator", 0x202A: "a left-to-right embedding", 0x202B: "a right-to-left embedding",
	0x202C: "the end of a change of direction", 0x202D: "a left-to-right override", 0x202E: "a right-to-left override",
	0x2060: "a word joiner", 0x2066: "a left-to-right isolate", 0x2067: "a right-to-left isolate",
	0x2068: "a first strong isolate", 0x2069: "the end of an isolate", 0x3164: "a Hangul filler", 0xFEFF: "a byte order mark",
}

func nameOf(r rune) string {
	switch name := names[r]; {
	case name != "":
		return name
	case unicode.Is(unicode.Variation_Selector, r):
		return "a variation selector"
	case r >= 0xE0000 && r <= 0xE007F:
		return "a tag, which is a letter that is not drawn"
	case unicode.IsControl(r):
		return "a control character"
	}
	return "an invisible character"
}

// Hides says whether a text has anything that a human reader would not see.
func Hides(s string) bool { return len(Hidden(s)) > 0 }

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
