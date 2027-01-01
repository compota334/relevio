package handoff

import (
	"bufio"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

const (
	publishedIndex = folder + "/INDEX.md"
	aboutFolder    = folder + "/README.md"
)

func runIndex(out *bufio.Writer, args []string) error {
	mainArg, toStdout := "", false
	for ; len(args) > 0; args = args[1:] {
		switch args[0] {
		case "--main":
			if len(args) < 2 {
				return base.Failf("--main needs a ref")
			}
			mainArg, args = args[1], args[1:]
		case "--stdout":
			toStdout = true
		case "-h", "--help":
			return errHelp
		default:
			return base.Failf("unknown argument: %s (usage: relevio-index.sh [--main <ref>] [--stdout])", base.Printable(args[0]))
		}
	}
	r, err := openRepo()
	if err != nil {
		return err
	}
	defer r.close()
	if err := r.loadRefs(); err != nil {
		return err
	}
	if err := r.resolveMain(mainArg); err != nil {
		return err
	}
	cat, err := r.loadCatalog()
	if err != nil {
		return err
	}
	rows, err := r.board(cat)
	if err != nil {
		return err
	}
	page := r.renderIndex(cat, rows)
	if toStdout {
		out.WriteString(page)
		return nil
	}

	published := r.publishes()
	path, shown := r.file(publishedIndex), publishedIndex
	if !published {
		path = filepath.Join(r.state, "INDEX.md")
		shown = base.Slash(path)
	}
	if err := base.ReplaceWith(path, 0o644, []byte(page)); err != nil {
		return base.Failf("the index could not be written: %v", err)
	}
	fmt.Fprintf(out, "relevio-index: %d handoff(s), %d active lane(s)", len(cat.records), len(rows))
	if n := cat.superseded; n == 1 {
		fmt.Fprint(out, ", 1 older copy superseded by a newer version and left out")
	} else if n > 1 {
		fmt.Fprintf(out, ", %d older copies superseded by a newer version and left out", n)
	}
	if n := len(cat.renamed); n > 0 {
		shown := cat.renamed[:min(n, 3)]
		more := ""
		if n > len(shown) {
			more = fmt.Sprintf(" and %d more", n-len(shown))
		}
		fmt.Fprintf(out, ", %d file(s) left out (%s%s): their session is listed from another file, and they have its content or %s removed them", n, strings.Join(shown, ", "), more, base.Safe(r.mainName))
	}
	if n := len(cat.needsFix); n > 0 {
		fmt.Fprintf(out, ", %d malformed handoff(s) on other developers' branches left out and listed under Needs fixing", n)
	}
	fmt.Fprintf(out, " -> %s\n", shown)

	// A copy from before v0.26 is no longer updated: left in place, it would show
	// an old board as if it were today's.
	if there, inGit := r.oldIndex(); there {
		if inGit {
			fmt.Fprintf(out, "relevio-index: %s is still in git and no longer updated. Remove it with the next commit: git rm -f %[1]s (or keep publishing it: git config relevio.publishIndex true)\n", publishedIndex)
		} else {
			fmt.Fprintf(out, "relevio-index: %s is an old copy, not in git and no longer updated: it can be deleted.\n", publishedIndex)
		}
	}
	if len(cat.records) == 0 {
		return nil
	}
	return r.explainFolder(out)
}

// oldIndex says whether this folder has a published index that is no longer updated,
// and whether git has it.
func (r *repo) oldIndex() (there, inGit bool) {
	info, err := os.Stat(r.file(publishedIndex))
	if err != nil || !info.Mode().IsRegular() || r.publishes() {
		return false, false
	}
	_, err = base.Git(r.top, "ls-files", "--error-unmatch", publishedIndex)
	return true, err == nil
}

// publishes reads relevio.publishIndex as git reads a yes or no.
func (r *repo) publishes() bool { return r.isOn("relevio.publishindex") }

// isOn reads a setting as git reads a yes or no. Git gives its name in lower case.
func (r *repo) isOn(key string) bool {
	value := strings.ToLower(r.config[key])
	n, err := strconv.Atoi(value)
	return value == "true" || value == "yes" || value == "on" || (err == nil && n != 0)
}

// explainFolder leaves a note for whoever opens the folder without knowing
// relevio. Once: a project that deleted it does not want it.
func (r *repo) explainFolder(out *bufio.Writer) error {
	about := r.file(aboutFolder)
	if _, err := os.Lstat(about); !errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	for _, dir := range []string{"docs", folder} {
		// Through a link, it would be written outside the project.
		if info, err := os.Lstat(r.file(dir)); err != nil || !info.IsDir() {
			return nil
		}
	}
	if known, _ := log(r.top, "-1", "--all", "--format=%h", "--", aboutFolder); known != "" {
		return nil
	}
	if err := os.WriteFile(about, []byte(text("about-folder.md")), 0o644); err != nil {
		return base.Failf("%s could not be written: %v", aboutFolder, err)
	}
	fmt.Fprintf(out, "relevio-index: wrote %s, which explains the folder to whoever opens it; commit it with the handoff\n", aboutFolder)
	return nil
}

func (r *repo) renderIndex(cat *catalog, rows []boardRow) string {
	var b strings.Builder
	b.WriteString(text("index-head.md"))
	switch {
	case len(rows) > 0:
		fmt.Fprintf(&b, "\nBranches with handoffs that still exist and are not yet merged into `%s`.\n\n", base.Safe(r.main))
		b.WriteString("| Branch | Dev(s) | Last handoff | Areas | Ahead of main | Note |\n")
		b.WriteString("|--------|--------|--------------|-------|---------------|------|\n")
		for _, w := range rows {
			fmt.Fprintf(&b, "| `%s` | %s | %s | %s | %d | %s |\n", w.branch, w.devs, w.file, w.areas, w.ahead, w.note)
		}
	case r.unborn:
		b.WriteString("\n_No active lanes: this repository has no commits yet._\n")
	default:
		fmt.Fprintf(&b, "\n_No active lanes: every branch with a handoff is merged into `%s`, or its branch is gone._\n", base.Safe(r.main))
	}
	if len(cat.needsFix) > 0 {
		b.WriteString("\n## Needs fixing\n\n" +
			"These handoffs exist only on other developers' branches and their header is\n" +
			"malformed, so they are left out of the catalog until they are fixed there. They do\n" +
			"not stop this index; whoever owns the branch fixes the header (a pre-v0.22 header\n" +
			"is converted by `relevio-migrate.sh`) and the session reappears on the next run.\n\n")
		for _, line := range cat.needsFix {
			b.WriteString("- " + line + "\n")
		}
	}
	b.WriteString("\n## Catalog\n\n")
	if len(cat.records) == 0 {
		b.WriteString("_No handoffs yet: this project has not closed a session._\n")
		return b.String()
	}
	fmt.Fprintf(&b, "Every session, oldest first (%d in total).\n\n", len(cat.records))
	b.WriteString("| Date | Session (conversation name) | Handoff file | Dev | Branch | Areas | Commits | Topics | Summary |\n")
	b.WriteString("|------|-----------------------------|--------------|-----|--------|-------|---------|--------|---------|\n")
	for _, c := range cat.records {
		fmt.Fprintf(&b, "| %s | %s | %s | %s | `%s` | %s | %s | %s | %s |\n", c.date, c.session,
			strings.TrimPrefix(c.path, folder+"/"), c.dev, c.branch, c.areas, c.commits, c.topics, c.summary)
	}
	return b.String()
}
