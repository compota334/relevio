package handoff

import (
	"bufio"
	"strconv"
	"strings"
	"unicode"
)

var panelSigns = map[string]string{"done": "✓", "active": "●", "blocked": "!", "todo": "○"}

// draw is the view as text, for the chat: the same cards the pane has.
func (v panelView) draw(out *bufio.Writer) {
	const inside = panelWide - 4
	for _, s := range v.Sections {
		out.WriteString("╭─ " + s.Title + " " + strings.Repeat("─", max(1, inside-1-wideOf(s.Title))) + "╮\n")
		for _, p := range s.Pieces {
			for _, line := range p.lines(inside) {
				for _, part := range wrap(line, inside) {
					out.WriteString("│ " + part + strings.Repeat(" ", inside-wideOf(part)) + " │\n")
				}
			}
		}
		out.WriteString("╰" + strings.Repeat("─", panelWide-2) + "╯\n")
	}
}

func (p panelPiece) lines(wide int) []string {
	var list []string
	switch p.Kind {
	case "text":
		list = splitLines(p.Text)
	case "questions":
		shown := p.Questions
		if p.Shown > 0 {
			shown = shown[:p.Shown]
		}
		for _, q := range shown {
			list = append(list, q.Text)
			var answers []string
			for _, one := range q.Answers {
				answers = append(answers, "[ "+one.Label+" ]")
			}
			if len(answers) > 0 {
				list = append(list, "  "+strings.Join(answers, "  "))
			}
			if q.Detail != "" {
				list = append(list, "  "+q.Detail)
			}
		}
	case "path":
		var steps []string
		for _, one := range p.Items {
			steps = append(steps, panelSigns[one.State]+" "+one.Label)
		}
		if across := strings.Join(steps, " → "); wideOf(across) <= wide {
			return []string{across}
		}
		list = strings.Split(strings.Join(steps, "\n│\n"), "\n")
	case "tree":
		names := 0
		for _, one := range p.Items {
			names = max(names, wideOf(one.Label)+3*one.Depth)
		}
		for i, one := range p.Items {
			branch := ""
			if one.Depth > 0 {
				branch = "├─ "
				if i == len(p.Items)-1 || p.Items[i+1].Depth == 0 {
					branch = "└─ "
				}
			}
			line := branch + panelSigns[one.State] + " " + one.Label
			if one.Detail != "" {
				line += strings.Repeat(" ", names+3-wideOf(line)) + one.Detail
			}
			list = append(list, line)
		}
	case "bars":
		const cells = 12
		for _, one := range p.Bars {
			filled := one.Value * cells / one.Max
			list = append(list, one.Label+" "+strings.Repeat("━", filled)+strings.Repeat("┄", cells-filled)+" "+strconv.Itoa(one.Value)+"/"+strconv.Itoa(one.Max))
		}
	}
	if p.More != "" {
		list = append(list, "  "+p.More)
	}
	return list
}

// wideOf is how many columns a text takes: a letter of Chinese or Japanese and an emoji
// take two, and an accent written apart takes none.
func wideOf(s string) int {
	n := 0
	for _, r := range s {
		n += wideRune(r)
	}
	return n
}

func wideRune(r rune) int {
	switch {
	case unicode.In(r, unicode.Mn, unicode.Me) || r == 0x200D || r >= 0xFE00 && r <= 0xFE0F:
		return 0
	case r >= 0x1100 && r <= 0x115F, r >= 0x2E80 && r <= 0xA4CF, r >= 0xAC00 && r <= 0xD7A3, r >= 0xF900 && r <= 0xFAFF,
		r >= 0xFE30 && r <= 0xFE6F, r >= 0xFF00 && r <= 0xFF60, r >= 0xFFE0 && r <= 0xFFE6, r >= 0x1F300 && r <= 0x1FAFF, r >= 0x20000 && r <= 0x3FFFD,
		strings.ContainsRune("⌚⌛⏩⏪⏫⏬⏰⏳⚡⚪⚫⛔✅✊✋✨❌❎❓❔❕❗➕➖➗⭐⭕", r):
		return 2
	}
	return 1
}

// wrap breaks a line at its spaces. What follows keeps two spaces of margin.
func wrap(line string, wide int) []string {
	var parts []string
	for wideOf(line) > wide {
		// Where the last space that fits is, else where the room ends.
		end, space, used := 0, 0, 0
		for i, r := range line {
			if used += wideRune(r); used > wide {
				break
			}
			if end = i + len(string(r)); r == ' ' && used > wide/2 {
				space = i
			}
		}
		if space > 0 && line[end] != ' ' {
			end = space
		}
		parts = append(parts, strings.TrimRight(line[:end], " "))
		line = "  " + strings.TrimLeft(line[end:], " ")
	}
	return append(parts, line)
}
