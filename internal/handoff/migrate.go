package handoff

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

var anyRange = regexp.MustCompile(`[0-9a-f]{7,40}\.\.[0-9a-f]{7,40}`)

// runMigrate converts headers written up to v0.21, which people read and no
// program did: Branch could carry prose and Commits a "(10 commits)".
func runMigrate(out *bufio.Writer, args []string) error {
	dry := false
	for _, a := range args {
		switch a {
		case "--dry-run", "-n":
			dry = true
		case "-h", "--help":
			return errHelp
		default:
			return base.Failf("unknown argument: %s (usage: relevio-migrate.sh [--dry-run])", base.Printable(a))
		}
	}
	r, err := openRepo()
	if err != nil {
		return err
	}
	defer r.close()
	if info, err := os.Stat(r.file(folder)); err != nil || !info.IsDir() {
		return base.Failf("docs/handoff/ does not exist: nothing to migrate")
	}
	names, err := r.onDisk()
	if err != nil {
		return err
	}
	converted, current, problems := 0, 0, 0
	for _, name := range names {
		path, shown := folder+"/"+name, base.Printable(name)
		problem := func(format string, a ...any) {
			out.Flush() // in the order things happened
			fmt.Fprintf(os.Stderr, "  PROBLEM   %s%s\n", shown, fmt.Sprintf(format, a...))
			problems++
		}
		content, err := r.read(place{path: path})
		if err != nil {
			return err
		}
		if _, err := parseHeader(path, content); err == nil {
			current++
			fmt.Fprintf(out, "  ok        %s (already a v0.22 header)\n", shown)
			continue
		}
		old, why := r.readLegacy(content)
		if why != "" {
			problem("%s", why)
			continue
		}
		if dry {
			fmt.Fprintf(out, "  would fix %s: Branch: %s | Commits: %s | Areas: %s\n", shown, base.Printable(old.branch), old.commits, base.Printable(old.areas))
			if old.note != "" {
				fmt.Fprintf(out, "              (moves to the body: \"%s\")\n", base.Printable(old.note))
			}
			converted++
			continue
		}
		content = old.rewrite(content)
		info, err := os.Lstat(r.file(path))
		if err == nil {
			err = base.ReplaceWith(r.file(path), info.Mode().Perm(), []byte(content))
		}
		if err != nil {
			return base.Failf("%s could not be written: %v", base.Safe(path), err)
		}
		if _, err := parseHeader(path, content); err != nil {
			out.Flush()
			fmt.Fprintln(os.Stderr, "ERROR: "+err.Error())
			problem(": converted but the result still does not parse (see the error above)")
			continue
		}
		fmt.Fprintf(out, "  fixed     %s: Branch: %s | Commits: %s | Areas: %s\n", shown, base.Printable(old.branch), old.commits, base.Printable(old.areas))
		converted++
	}
	fmt.Fprintf(out, "relevio-migrate: %d converted, %d already current, %d need a hand\n", converted, current, problems)
	if problems > 0 {
		return errReported
	}
	return nil
}

// legacy is what an old header turns into.
type legacy struct {
	branch, commits, areas string
	note                   string // what Branch said besides the name
}

// readLegacy reads an old header, or says why it cannot be converted.
func (r *repo) readLegacy(content string) (legacy, string) {
	// Only the block above the first blank line, so that a line of the body
	// starting with "Branch:" cannot win.
	values := map[string]string{}
	for _, line := range splitLines(content) {
		line = strings.TrimRight(line, " \t\r")
		if line == "" {
			break
		}
		key, value, is := strings.Cut(line, ": ")
		if _, repeated := values[key]; is && !repeated {
			values[key] = value
		}
	}
	if values["Branch"] == "" || values["Commits"] == "" {
		return legacy{}, ": no Branch or no Commits line in the header; this is not a pre-v0.22 handoff, fix it by hand"
	}
	var l legacy
	l.branch, l.note, _ = strings.Cut(values["Branch"], " ")
	// It was in parentheses because it sat inside a field.
	if len(l.note) > 1 && l.note[0] == '(' && strings.HasSuffix(l.note, ")") {
		l.note = l.note[1 : len(l.note)-1]
	}
	if !validBranch(l.branch) {
		return l, fmt.Sprintf(`: Branch starts with "%s", which is not a valid branch name; fix it by hand`, base.Printable(l.branch))
	}
	l.commits = "none"
	if raw := values["Commits"]; raw != "none" {
		if l.commits = anyRange.FindString(raw); l.commits == "" {
			return l, fmt.Sprintf(`: Commits is "%s", which holds no <first>..<last> range; set it by hand (or to "none")`, base.Printable(raw))
		}
	}
	// Areas comes from git or not at all: an invented one would be a wrong answer
	// in the field the board uses to say what a branch is touching.
	if l.areas = values["Areas"]; l.areas == "" {
		var found bool
		if l.areas, found = r.areasOfRange(l.commits); !found {
			return l, fmt.Sprintf(`: the range %s no longer resolves (rebased or squashed?), so Areas cannot be derived; add an "Areas:" line by hand (or "Areas: none")`, l.commits)
		}
	}
	return l, ""
}

// rewrite puts the new fields in the header and leaves the body as it was. The
// file keeps its own line endings.
func (l legacy) rewrite(content string) string {
	var b strings.Builder
	header := true
	for _, raw := range splitLines(content) {
		if !header {
			b.WriteString(raw + "\n")
			continue
		}
		line := strings.TrimRight(raw, " \t\r")
		end := "\n"
		if strings.HasSuffix(raw, "\r") {
			end = "\r\n"
		}
		switch {
		case line == "":
			header = false
			b.WriteString(end)
			if l.note != "" {
				b.WriteString("Branch note: " + l.note + end + end)
			}
		case strings.HasPrefix(line, "Areas: "): // written again after Commits
		case strings.HasPrefix(line, "Branch: "):
			b.WriteString("Branch: " + l.branch + end)
		case strings.HasPrefix(line, "Commits: "):
			b.WriteString("Commits: " + l.commits + end + "Areas: " + l.areas + end)
		default:
			b.WriteString(line + end)
		}
	}
	return b.String()
}
