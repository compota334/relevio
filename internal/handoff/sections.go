package handoff

import (
	"regexp"
	"strings"
)

const (
	pageMax    = 100
	pendingMax = 60
)

var (
	fenceLine     = regexp.MustCompile("^(```|~~~)")
	headingLine   = regexp.MustCompile(`^(#+) `)
	detailHeading = regexp.MustCompile(`^## +([Dd]etails?|[Dd]etalles?)[ \t\r]*$`)

	headingLead = regexp.MustCompile(`^#+[ \t]*[0-9.)]*[ \t]*`)
	todoHeading = regexp.MustCompile(`^TODO([^A-Za-z]|$)`)
	notLetters  = regexp.MustCompile(`[^a-z\x{80}-\x{10FFFF}]+`)
	pendingName = regexp.MustCompile(`^ (pending|pendientes?|next steps?|remaining|what is left|what s left|left to do|to do|falta|lo que falta|trabajo pendiente) `)
	pendingWord = regexp.MustCompile(` (pending|pendientes?|remaining) `)
)

func blank(line string) bool { return strings.Trim(line, " \t\r") == "" }

// firstPage is everything between the header and the heading "Detail", without
// the headings nobody filled in. A handoff from before relevio wrote that outline
// has none.
func firstPage(content string) string {
	var page []string
	body, fence, ends := false, false, false
	for _, line := range splitLines(content) {
		if !body {
			body = blank(line)
			continue
		}
		if fenceLine.MatchString(line) {
			fence = !fence
		}
		if !fence && detailHeading.MatchString(line) {
			ends = true
			break
		}
		page = append(page, line)
	}
	if !ends {
		return ""
	}
	var shown []string
	heading := ""
	for _, line := range page {
		if strings.HasPrefix(line, "## ") {
			heading = line
			continue
		}
		if blank(line) {
			continue
		}
		if heading != "" {
			shown = append(shown, heading)
			heading = ""
		}
		shown = append(shown, line)
	}
	return cutAt(pageMax, shown, "[cut here: the first page goes on in the file]")
}

// cutAt keeps the first lines, and says so when there were more.
func cutAt(limit int, lines []string, notice string) string {
	if len(lines) > limit {
		lines = append(lines[:limit:limit], notice)
	}
	return strings.Join(lines, "\n")
}

// pendingSection is what a handoff says is left, down to the next heading of the
// same level or higher. A heading that STARTS with such words ("5. Pending, in
// order") wins over one that only mentions them ("PR #3, review pending").
func pendingSection(content string) string {
	return cutAt(pendingMax, pendingLines(content), "[cut here: the section goes on in the file]")
}

// pendingLines is that section whole, and nil when there is none.
func pendingLines(content string) []string {
	lines := splitLines(content)
	level := make([]int, len(lines)) // 0 where there is no heading
	fence := false
	for i, line := range lines {
		if fenceLine.MatchString(line) {
			fence = !fence
		}
		if m := headingLine.FindStringSubmatch(line); m != nil && !fence {
			level[i] = len(m[1])
		}
	}
	from := -1
	for _, strict := range []bool{true, false} {
		for i := range lines {
			if from < 0 && level[i] > 0 && saysPending(lines[i], strict) {
				from = i
			}
		}
	}
	if from < 0 {
		return nil
	}
	section := []string{}
	for i := from + 1; i < len(lines) && (level[i] == 0 || level[i] > level[from]); i++ {
		if len(section) > 0 || !blank(lines[i]) {
			section = append(section, lines[i])
		}
	}
	return section
}

// saysPending looks for whole words only: "todo" is a common word in Spanish, so
// that one counts in capitals and at the start.
func saysPending(heading string, strict bool) bool {
	name := headingLead.ReplaceAllString(heading, "")
	if todoHeading.MatchString(name) {
		return true
	}
	words := notLetters.ReplaceAllString(" "+strings.ToLower(name)+" ", " ")
	return pendingName.MatchString(words) || (!strict && pendingWord.MatchString(words))
}

// sectionNamed is what stands under a "## " heading of the first page, without
// blank lines, and nothing when all it says is that there is nothing.
func sectionNamed(content, heading string) []string {
	var section []string
	inside, fence := false, false
	for _, line := range splitLines(content) {
		if fenceLine.MatchString(line) {
			fence = !fence
		}
		if !fence && strings.HasPrefix(line, "## ") {
			inside = strings.TrimSpace(line[3:]) == heading
			continue
		}
		if inside && !blank(line) {
			section = append(section, line)
		}
	}
	if len(section) == 1 && strings.EqualFold(strings.Trim(section[0], " .\t\r"), "none") {
		return nil
	}
	return section
}
