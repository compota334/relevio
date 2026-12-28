package base

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// OnWindows is a variable so the tests can check the Windows paths anywhere.
var OnWindows = runtime.GOOS == "windows"

// Slash writes a path with forward slashes on Windows, where Go, git, bash and
// the agent's shell all take them, and a backslash in a command to copy is an
// escape. /c/dir, Git Bash's spelling, becomes C:/dir, the one that every
// program takes. Elsewhere a backslash is an ordinary character.
func Slash(p string) string {
	if !OnWindows {
		return p
	}
	p = strings.ReplaceAll(p, `\`, "/")
	if len(p) >= 2 && p[0] == '/' && IsLetter(p[1]) && (len(p) == 2 || p[2] == '/') {
		p = strings.ToUpper(p[1:2]) + ":" + p[2:]
		if len(p) == 2 {
			p += "/"
		}
	}
	return p
}

// IsLetter is about ASCII only.
func IsLetter(c byte) bool { return c|0x20 >= 'a' && c|0x20 <= 'z' }

// EnvPath is a path from the environment, or other when it is not set.
func EnvPath(name, other string) string {
	if v := os.Getenv(name); v != "" {
		return Slash(v)
	}
	return other
}

func HomeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return Slash(home)
}

// ConfigDir is Claude Code's folder for this user.
func ConfigDir() string { return EnvPath("CLAUDE_CONFIG_DIR", HomeDir()+"/.claude") }

// ScriptsDir is the folder of the .sh doors: the path relevio gives the agent.
// They pass it, because the binary itself lives in a cache folder.
func ScriptsDir() string { return Slash(os.Getenv("RELEVIO_SCRIPTS_DIR")) }

// StateDir is what relevio remembers about a clone, shared by its worktrees:
// inside .git, so never committed, and all of it can be deleted.
func StateDir(dir string) (string, error) {
	common, err := Git(dir, "rev-parse", "--git-common-dir")
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(common) {
		common = filepath.Join(dir, common)
	}
	abs, err := filepath.Abs(common)
	return Slash(filepath.Join(abs, "relevio")), err
}
