package handoff

import (
	"bufio"
	"strconv"
	"strings"
	"unicode/utf8"
)

var panelSigns = map[string]string{"done": "✓", "active": "●", "blocked": "!", "todo": "○"}

// draw is the view as text, for the chat: the same cards the pane has.
func (v panelView) draw(out *bufio.Writer) {
	const inside = panelWide - 4
	for _, s := range v.Sections {
		out.WriteString("╭─ " + s.Title + " " + strings.Repeat("─", max(1, inside-1-utf8.RuneCountInString(s.Title))) + "╮\n")
		for _, p := range s.Pieces {
			for _, line := range p.lines(inside) {
				for _, part := range wrap(line, inside) {
					out.WriteString("│ " + part + strings.Repeat(" ", inside-utf8.RuneCountInString(part)) + " │\n")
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
		for _, q := range p.Questions {
			list = append(list, q.Text)
			if len(q.Answers) > 0 {
				list = append(list, "  [ "+strings.Join(q.Answers, " ]  [ ")+" ]")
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
		if across := strings.Join(steps, " → "); utf8.RuneCountInString(across) <= wide {
			return []string{across}
		}
		list = strings.Split(strings.Join(steps, "\n│\n"), "\n")
	case "tree":
		names := 0
		for _, one := range p.Items {
			names = max(names, utf8.RuneCountInString(one.Label)+3*one.Depth)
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
				line += strings.Repeat(" ", names+3-utf8.RuneCountInString(line)) + one.Detail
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

// wrap breaks a line at its spaces. What follows keeps two spaces of margin.
func wrap(line string, wide int) []string {
	var parts []string
	letters := []rune(line)
	for len(letters) > wide {
		at := wide
		for n := wide; n > wide/2; n-- {
			if letters[n] == ' ' {
				at = n
				break
			}
		}
		parts = append(parts, strings.TrimRight(string(letters[:at]), " "))
		letters = append([]rune("  "), []rune(strings.TrimLeft(string(letters[at:]), " "))...)
	}
	return append(parts, string(letters))
}
