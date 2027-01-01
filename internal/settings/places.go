package settings

import (
	"os"
	"runtime"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

// Place is one file Claude Code takes settings from.
type Place struct {
	Name string // legacy, user, project, local or managed
	File string
}

// Read reads it, and refuses what a repository may have put in the place of its own.
func (p Place) Read() ([]byte, error) {
	return base.ReadSettings(p.File, p.Name != "project" && p.Name != "local")
}

// Places are all of them, the one that wins last. The legacy file has only
// autoCompactEnabled.
func Places(project string) []Place {
	places := []Place{
		{"legacy", base.EnvPath("CLAUDE_CONFIG_DIR", base.HomeDir()) + "/.claude.json"},
		{"user", userFile()},
	}
	if project != "" {
		places = append(places, Place{"project", projectFile(project)}, Place{"local", project + "/.claude/settings.local.json"})
	}
	for _, f := range managedFiles() {
		places = append(places, Place{"managed", f})
	}
	return places
}

func userFile() string { return base.ConfigDir() + "/settings.json" }

func projectFile(project string) string { return project + "/.claude/settings.json" }

// SummariesDisabled says whether a variable turns the automatic summaries off,
// whatever the files say.
func SummariesDisabled() bool { return truthy("DISABLE_COMPACT") || truthy("DISABLE_AUTO_COMPACT") }

func truthy(variable string) bool {
	switch strings.ToLower(os.Getenv(variable)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

// managedFiles are the places an organization's Claude Code settings come from
// (code.claude.com/docs/en/managed-settings, 2026-11-04), the one that wins
// last: drop-ins over managed-settings.json, and the admin console's cached
// remote-settings.json over both. RELEVIO_MANAGED_DIR is for tests.
func managedFiles() []string {
	dir := "/etc/claude-code"
	switch {
	case base.OnWindows:
		dir = "C:/Program Files/ClaudeCode"
	case runtime.GOOS == "darwin":
		dir = "/Library/Application Support/ClaudeCode"
	}
	dir = base.EnvPath("RELEVIO_MANAGED_DIR", dir)
	files := []string{dir + "/managed-settings.json"}
	entries, _ := os.ReadDir(dir + "/managed-settings.d") // sorted by name
	for _, e := range entries {
		if n := e.Name(); strings.HasSuffix(n, ".json") && !strings.HasPrefix(n, ".") {
			files = append(files, dir+"/managed-settings.d/"+n)
		}
	}
	return append(files, base.ConfigDir()+"/remote-settings.json")
}
