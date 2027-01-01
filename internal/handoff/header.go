package handoff

import (
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

// fields of a header, in the order they are written. Any order is read, but all
// of them have to be there.
var fields = strings.Fields("Session Date Dev Branch Commits Areas Resume Topics Summary")

// record is a header that was read. path is printable, and safe to put in a
// command: a file whose name is not is refused.
type record struct {
	copy                                                                      place // where the copy that was read is; the catalog fills it in
	path, session, date, dev, branch, commits, areas, resume, topics, summary string
}

// The date in front is what makes filename order chronological.
var handoffName = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}_[^/]+\.md$`)

var (
	safeName   = regexp.MustCompile(`^[A-Za-z0-9._-]*$`)
	headerLine = regexp.MustCompile(`^([A-Za-z]+): (.+)$`)
	dateValue  = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}$`)
	hashRange  = regexp.MustCompile(`^([0-9a-f]+)\.\.([0-9a-f]+)$`)
)

const (
	headerMax = 20
	hiddenMax = 20 // places named in one file
)

// parseHeader reads the header of the handoff at a path. Handoffs are written by
// other people, and both the index and these errors end up in an agent's
// context, so an error names the file, the line or the field and the reason, and
// never repeats a word of the handoff: a planted line must not reach the agent
// in relevio's own voice.
func parseHeader(file, content string) (record, error) {
	safe, name := base.Safe(file), path.Base(file)
	refuse := func(format string, a ...any) (record, error) {
		return record{}, base.Failf("%s: %s", safe, fmt.Sprintf(format, a...))
	}
	// The name reaches commands an agent runs, and git allows names such as
	// "x$(cmd).md". Only the listed characters, so that it can never carry shell
	// syntax, quotes or invisible text.
	if !safeName.MatchString(name) {
		return refuse("filename: only letters, digits, '.', '_' and '-' are allowed after the date (rename the file)")
	}
	// First and all of them, wherever they are: whoever cleans the file does it once.
	if list := hiddenIn(content); len(list) > 0 {
		return refuse("%s", whereHidden(list))
	}
	values := map[string]string{}
	body := false
	for i, raw := range splitLines(content) {
		n := i + 1
		line := strings.TrimRight(raw, " \t\r") // blanks at the end carry no meaning
		// The body is not parsed, but the next agent reads it just the same.
		if body {
			if hasControl(line) {
				return refuse("line %d contains a control character", n)
			}
			continue
		}
		if line == "" {
			body = true
			continue
		}
		if n > headerMax {
			return refuse("header block not terminated by a blank line within %d lines", headerMax)
		}
		m := headerLine.FindStringSubmatch(line)
		if m == nil {
			return refuse("line %d is not \"Key: value\"", n)
		}
		key, value := m[1], m[2]
		_, repeated := values[key]
		switch {
		// First, so that every message below names a field relevio knows: an
		// unknown one is text from the handoff.
		case !slices.Contains(fields, key):
			return refuse("line %d has an unknown header field (allowed: %s)", n, strings.Join(fields, " "))
		case value[0] == ' ' || value[0] == '\t':
			return refuse("%s: value starts with whitespace (one space after the colon, and no wrapped lines)", key)
		case strings.Contains(value, "\t"):
			return refuse("%s: value contains a tab", key)
		case hasControl(value) || strings.Contains(value, "\r"):
			return refuse("%s: value contains a control character", key)
		case strings.Contains(value, "|"):
			return refuse("%s: value contains \"|\", which would break the index table", key)
		case strings.HasPrefix(value, "<fill in"):
			return refuse("%s: still holds the \"<fill in: ...>\" placeholder from relevio-header.sh", key)
		case repeated:
			return refuse("%s: duplicated", key)
		}
		values[key] = value
	}
	// The end of the file ends the header just as a blank line does: a handoff
	// that is only a header is bare, not malformed.
	for _, field := range fields {
		if values[field] != "" {
			continue
		}
		if field == "Areas" {
			return refuse("missing field Areas: this header predates relevio v0.22. Run relevio-migrate.sh to convert it (it derives Areas from the commit range).")
		}
		return refuse("missing field %s", field)
	}
	if why := wrongValue(values); why != "" {
		return refuse("%s", why)
	}
	if !strings.HasPrefix(name, values["Date"]+"_") {
		return refuse("Date: disagrees with the filename (the catalog is ordered by filename, so they must match)")
	}
	if !validBranch(values["Branch"]) {
		return refuse("Branch: is not a valid git branch name")
	}
	return record{
		path: safe, session: values["Session"], date: values["Date"], dev: values["Dev"],
		branch: values["Branch"], commits: values["Commits"], areas: values["Areas"],
		resume: values["Resume"], topics: values["Topics"], summary: values["Summary"],
	}, nil
}

// wrongValue checks the four fields with a form of their own.
func wrongValue(values map[string]string) string {
	if !dateValue.MatchString(values["Date"]) {
		return "Date: is not YYYY-MM-DD"
	}
	branch := values["Branch"]
	if strings.HasPrefix(branch, "origin/") || strings.HasPrefix(branch, "refs/") {
		return "Branch: must be a bare branch name, not a ref path such as origin/x"
	}
	if strings.ContainsAny(branch, " ()") {
		return "Branch: must be a bare branch name, with no spaces or parentheses; move the explanation into the body. A header written before relevio v0.22 is converted by relevio-migrate.sh."
	}
	if commits := values["Commits"]; commits != "none" {
		m := hashRange.FindStringSubmatch(commits)
		if m == nil {
			return `Commits: must be <first>..<last> with bare hashes, or exactly "none" (a suffix such as "(10 commits)" is the pre-v0.22 form: run relevio-migrate.sh)`
		}
		for _, hash := range m[1:] {
			if len(hash) < 7 || len(hash) > 40 {
				return "Commits: hashes must be 7 to 40 hex characters"
			}
		}
	}
	// The items are real folder names ("backend chacras", "diseño"), so nothing
	// else is asked of them: what would break a record was refused above.
	if areas := values["Areas"]; areas != "none" {
		for i, item := range strings.Split(areas, ",") {
			item = strings.Trim(item, " \t")
			if item == "" {
				return fmt.Sprintf("Areas: item %d is empty (a stray comma?)", i+1)
			}
			if item[0] == '/' {
				return fmt.Sprintf("Areas: item %d must be a path relative to the repository root", i+1)
			}
		}
	}
	return ""
}

// splitLines without the empty piece a final line break leaves.
func splitLines(content string) []string {
	return strings.Split(strings.TrimSuffix(content, "\n"), "\n")
}

// inLine is something hidden, and its line.
type inLine struct {
	line int
	base.Found
}

func hiddenIn(content string) []inLine {
	var list []inLine
	for i, line := range splitLines(content) {
		for _, f := range base.Hidden(line) {
			list = append(list, inLine{i + 1, f})
		}
	}
	return list
}

// whereHidden tells somebody who may not be a programmer what to look for and what to do.
func whereHidden(list []inLine) string {
	var b strings.Builder
	b.WriteString("has characters that nobody can see, and they can hide text from whoever reviews it:\n")
	for _, f := range list[:min(hiddenMax, len(list))] {
		fmt.Fprintf(&b, "      line %d, %s\n", f.line, f)
	}
	if more := len(list) - hiddenMax; more > 0 {
		fmt.Fprintf(&b, "      ... and %d more\n", more)
	}
	b.WriteString("      What to do: in each place, delete from that word to the next one and type it again. If somebody else wrote the file, ask them to do it")
	return b.String()
}

// hasControl: a tab and a carriage return are the only control characters a text
// file has a reason to carry.
func hasControl(s string) bool {
	return strings.ContainsFunc(s, func(r rune) bool { return (r < 0x20 && r != '\t' && r != '\r') || r == 0x7F })
}

// validBranch says what `git check-ref-format --branch` says, without starting
// git once per handoff. Its shorthand for "the branch before this one", @{-1},
// is refused: it names a different branch in every clone.
func validBranch(name string) bool {
	if name == "" || name == "HEAD" || name[0] == '-' ||
		strings.HasSuffix(name, ".") || strings.Contains(name, "..") || strings.Contains(name, "@{") ||
		strings.ContainsAny(name, " ~^:?*[\\") {
		return false
	}
	for i := range len(name) {
		if name[i] < 0x20 || name[i] == 0x7F {
			return false
		}
	}
	for part := range strings.SplitSeq(name, "/") {
		if part == "" || part[0] == '.' || strings.HasSuffix(part, ".lock") {
			return false
		}
	}
	return true
}

// identity is what tells one session from another: two people may choose the
// same filename on different branches, and both sessions count.
type identity struct{ date, session, dev string }

func (r record) identity() identity { return identity{r.date, r.session, r.dev} }

func (i identity) complete() bool { return i.date != "" && i.session != "" && i.dev != "" }

// looseIdentity reads it from a header the strict parser refused.
func looseIdentity(content string) identity {
	var id identity
	for _, line := range splitLines(content) {
		line = strings.TrimRight(line, " \t\r")
		if line == "" {
			break
		}
		if v, is := strings.CutPrefix(line, "Date: "); is {
			id.date = v
		} else if v, is := strings.CutPrefix(line, "Session: "); is {
			id.session = v
		} else if v, is := strings.CutPrefix(line, "Dev: "); is {
			id.dev = v
		}
	}
	return id
}
