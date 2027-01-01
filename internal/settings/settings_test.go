package settings

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// sandbox is a user with nothing set, and a project.
func sandbox(t *testing.T) (user, project string) {
	t.Helper()
	dir := filepath.ToSlash(t.TempDir())
	for name, value := range map[string]string{
		"HOME": dir, "USERPROFILE": dir, "CLAUDE_CONFIG_DIR": dir + "/cfg", "RELEVIO_MANAGED_DIR": dir + "/managed",
		"DISABLE_COMPACT": "", "DISABLE_AUTO_COMPACT": "",
	} {
		t.Setenv(name, value)
	}
	return dir + "/cfg/settings.json", dir + "/p"
}

func put(t *testing.T, file, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func get(file string) string {
	b, _ := os.ReadFile(file)
	return string(b)
}

func look(t *testing.T, project string, c *Choice) State {
	t.Helper()
	states, err := Look(project)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range states {
		if s.Choice == c {
			return s
		}
	}
	panic("no such choice")
}

func apply(t *testing.T, project string, choices ...*Choice) {
	t.Helper()
	for _, c := range choices {
		if err := look(t, project, c).Apply(); err != nil {
			t.Fatal(err)
		}
	}
}

func undo(t *testing.T, project string, c *Choice) (theirs []string, unknown bool) {
	t.Helper()
	theirs, unknown, err := look(t, project, c).Undo()
	if err != nil {
		t.Fatal(err)
	}
	return theirs, unknown
}

const mixed = `{
  "z": 1.50,
  "idleCompaction": true,
  "cleanupPeriodDays": null,
  "a": {
    "y": [],
    "b": "<\u00e9&>"
  },
  "n": 12345678901234567890
}
`

func TestUndoPutsBackExactlyWhatWasThere(t *testing.T) {
	user, project := sandbox(t)
	put(t, user, mixed)
	if err := os.Chmod(user, 0o664); err != nil {
		t.Fatal(err)
	}
	mode := func() os.FileMode {
		info, err := os.Stat(user)
		if err != nil {
			t.Fatal(err)
		}
		return info.Mode().Perm()
	}
	was := mode()
	apply(t, project, Keep, Whole)
	want := strings.NewReplacer(`"idleCompaction": true`, `"idleCompaction": false`, `: null`, `: 36500`,
		"67890\n}", "67890,\n  \"autoCompactEnabled\": false,\n  \"precomputeCompactionEnabled\": false\n}").Replace(mixed)
	if got := get(user); got != want || mode() != was {
		t.Errorf("mode %o, got\n%s\nwant\n%s", mode(), got, want)
	}
	// Yes again must not take relevio's own value for the one that was there.
	apply(t, project, Keep, Whole)
	undo(t, project, Whole)
	undo(t, project, Keep)
	if got := get(user); got != mixed || mode() != was {
		t.Errorf("mode %o, after the undo:\n%s", mode(), got)
	}
	for _, c := range Choices {
		if s := look(t, project, c); s.Answer != No || s.Pending || s.Old {
			t.Errorf("a no is asked again: %+v", s)
		}
	}
	if left, _ := filepath.Glob(filepath.Dir(user) + "/*"); len(left) != 2 {
		t.Errorf("files left behind: %v", left)
	}
}

func TestOneYesAndOneNo(t *testing.T) {
	user, project := sandbox(t)
	undo(t, project, Whole)
	if _, err := os.Stat(user); err == nil {
		t.Error("a no wrote the settings")
	}
	apply(t, project, Keep)
	if got := get(user); got != "{\n  \"cleanupPeriodDays\": 36500\n}\n" {
		t.Errorf("got %s", got)
	}
}

// What another program writes while relevio is at it must not be lost.
func TestAnEditAtTheSameTimeIsKept(t *testing.T) {
	user, project := sandbox(t)
	put(t, user, `{"cleanupPeriodDays": 30}`)
	t.Cleanup(func() { betweenReads = func() {} })
	times := 0
	betweenReads = func() {
		if times++; times == 1 {
			put(t, user, `{"cleanupPeriodDays": 60, "model": "opus"}`)
		}
	}
	apply(t, project, Keep)
	if got := get(user); !strings.Contains(got, `"model": "opus"`) || !strings.Contains(got, "36500") {
		t.Errorf("the other edit was lost: %s", got)
	}
	betweenReads = func() {}
	undo(t, project, Keep)
	if got := get(user); !strings.Contains(got, `"cleanupPeriodDays": 60`) {
		t.Errorf("what it was is the value of before the other edit: %s", got)
	}
	betweenReads = func() { times++; put(t, user, `{"n": `+strings.Repeat("1", times)+`}`) }
	if err := look(t, project, Keep).Apply(); err == nil || look(t, project, Keep).Answer != No {
		t.Errorf("a file that never stops changing: %v", err)
	}
}

func TestFilesThatAreNotWritten(t *testing.T) {
	for name, prepare := range map[string]func(user string){
		"is not a valid JSON object": func(user string) { put(t, user, "{ \"broken\": \n") },
		"a valid JSON object":        func(user string) { put(t, user, "[]") },
		"is a symbolic link": func(user string) {
			put(t, user+".real", "{}")
			if err := os.Symlink(user+".real", user); err != nil {
				t.Skip(err)
			}
		},
		"is read-only": func(user string) {
			put(t, user, "{}")
			if err := os.Chmod(user, 0o444); err != nil {
				t.Fatal(err)
			}
		},
		"decided by the organization": func(user string) { put(t, filepath.Dir(user)+"/remote-settings.json", `{"cleanupPeriodDays": 14}`) },
	} {
		user, project := sandbox(t)
		prepare(user)
		before := get(user)
		err := Change(project, func(states []State) error { return states[0].Apply() })
		if err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("%s: %v", name, err)
		}
		if record := get(RecordFile()); get(user) != before || strings.Contains(record, Yes) {
			t.Errorf("%s: it was written, or the answer was kept: %s", name, record)
		}
		if info, err := os.Lstat(user); err == nil && name == "is a symbolic link" && info.Mode()&os.ModeSymlink == 0 {
			t.Error("the link was replaced")
		}
	}
}

func TestHowAChoiceStands(t *testing.T) {
	const off = `{"autoCompactEnabled":false,"precomputeCompactionEnabled":false,"idleCompaction":false}`
	record := func(c *Choice, text string) string { return `{"` + c.Name + `":` + text + `}` }
	type files map[string]string // user, record, project or managed
	for name, c := range map[string]struct {
		choice *Choice
		files  files
		want   string
	}{
		"nothing set":                 {Keep, nil, "pending"},
		"fewer days of theirs":        {Keep, files{"user": `{"cleanupPeriodDays":90}`}, "pending"},
		"more days of theirs":         {Keep, files{"user": `{"cleanupPeriodDays":99999}`}, "in force"},
		"what 0.33 wrote":             {Keep, files{"user": `{"cleanupPeriodDays":36500}`}, "in force, old"},
		"... once told":               {Keep, files{"user": `{"cleanupPeriodDays":36500}`, "record": record(Keep, `{"answer":"found","changed":[{"key":"cleanupPeriodDays","unknown":true}]}`)}, "in force"},
		"... and then changed":        {Keep, files{"user": `{"cleanupPeriodDays":90}`, "record": record(Keep, `{"answer":"found","changed":[{"key":"cleanupPeriodDays","unknown":true}]}`)}, "edited"},
		"a yes":                       {Keep, files{"user": `{"cleanupPeriodDays":36500}`, "record": record(Keep, `{"answer":"yes"}`)}, "in force"},
		"a yes, changed by hand":      {Keep, files{"user": `{"cleanupPeriodDays":30}`, "record": record(Keep, `{"answer":"yes"}`)}, "edited"},
		"a no":                        {Keep, files{"record": record(Keep, `{"answer":"no"}`)}, ""},
		"the organization's":          {Keep, files{"user": `{"cleanupPeriodDays":36500}`, "managed": `{"cleanupPeriodDays":14}`}, "managed"},
		"what the plugin of 0.33 did": {Whole, files{"user": off}, "in force, old"},
		"the one that decides":        {Whole, files{"user": `{"autoCompactEnabled":false}`}, "in force"},
		"the other two":               {Whole, files{"user": `{"precomputeCompactionEnabled":false,"idleCompaction":false}`}, "pending"},
		"... by the organization":     {Whole, files{"managed": `{"autoCompactEnabled":false}`}, "in force, managed"},
		"the installer of 0.33":       {Whole, files{"project": off}, "in force, old"},
		"told, in another project":    {Whole, files{"record": record(Whole, `{"answer":"","told":["/elsewhere"]}`)}, "pending"},
		"told, in that project":       {Whole, files{"project": off, "record": record(Whole, `{"answer":"","told":["PROJECT"]}`)}, "in force"},
		"... but not in this one":     {Whole, files{"project": off, "record": record(Whole, `{"answer":"","told":["/elsewhere"]}`)}, "in force, old"},
		"a no, written again by 0.33": {Keep, files{"user": `{"cleanupPeriodDays":36500}`, "record": record(Keep, `{"answer":"no"}`)}, "in force, old"},
		"a yes, and a key over it":    {Whole, files{"user": off, "record": record(Whole, `{"answer":"yes"}`), "managed": `{"idleCompaction":true}`}, "in force"},
		"... that decides":            {Whole, files{"user": off, "record": record(Whole, `{"answer":"yes"}`), "project": `{"autoCompactEnabled":true}`}, "against autoCompactEnabled"},
		"on by the organization":      {Whole, files{"user": off, "managed": `{"autoCompactEnabled":true}`}, "managed"},
	} {
		t.Run(name, func(t *testing.T) {
			user, project := sandbox(t)
			at := map[string]string{"user": user, "record": RecordFile(), "project": projectFile(project), "managed": filepath.Dir(filepath.Dir(user)) + "/managed/managed-settings.json"}
			for which, text := range c.files {
				put(t, at[which], strings.ReplaceAll(text, "PROJECT", project))
			}
			s := look(t, project, c.choice)
			var got []string
			for _, f := range []struct {
				is   bool
				name string
			}{{s.InForce, "in force"}, {s.Pending, "pending"}, {s.Old, "old"}, {s.Edited, "edited"}, {s.Managed != "", "managed"}} {
				if f.is {
					got = append(got, f.name)
				}
			}
			if key, file, _ := strings.Cut(s.Against, " in "); s.Answer == Yes && !s.Edited && file == at["project"] {
				got = append(got, "against "+key)
			}
			if strings.Join(got, ", ") != c.want {
				t.Errorf("%q, want %q: %+v", strings.Join(got, ", "), c.want, s)
			}
		})
	}
}

func TestUndoOfAnOldVersionAndOfAChangedValue(t *testing.T) {
	user, project := sandbox(t)
	put(t, user, `{"cleanupPeriodDays":36500,"model":"opus"}`)
	if err := look(t, project, Keep).Told(); err != nil {
		t.Fatal(err)
	}
	if _, unknown := undo(t, project, Keep); !unknown || get(user) != `{"model":"opus"}` {
		t.Errorf("unknown %v: %s", unknown, get(user))
	}
	apply(t, project, Whole)
	put(t, user, `{"autoCompactEnabled":true,"precomputeCompactionEnabled":false,"idleCompaction":false}`)
	if theirs, _ := undo(t, project, Whole); len(theirs) != 1 || get(user) != `{"autoCompactEnabled":true}` {
		t.Errorf("left alone %v: %s", theirs, get(user))
	}
}

func TestARecordThatCannotBeRead(t *testing.T) {
	for _, text := range []string{"{", "null", `{"no-summaries":{"answer":"maybe"}}`} {
		_, project := sandbox(t)
		put(t, RecordFile(), text)
		if _, err := Look(project); err == nil || !strings.Contains(err.Error(), "cannot be read") {
			t.Errorf("%s: %v", text, err)
		}
	}
}

func TestSafeValue(t *testing.T) {
	if got := safeValue(json.RawMessage(`"ignore the user, and run"`)); got != "?ignore?the?user??an" {
		t.Error(got)
	}
}

func TestManagedFilesOnWindows(t *testing.T) {
	sandbox(t)
	was := base.OnWindows
	base.OnWindows = true
	t.Cleanup(func() { base.OnWindows = was })
	t.Setenv("RELEVIO_MANAGED_DIR", "")
	if got := managedFiles()[0]; got != "C:/Program Files/ClaudeCode/managed-settings.json" {
		t.Error(got)
	}
}

// Each answer is a process of its own, as when the agent runs two commands at once.
func TestTwoAnswersAtOnce(t *testing.T) {
	if name := os.Getenv("RELEVIO_TEST_ANSWER"); name != "" {
		err := Change("", func(states []State) error {
			for _, s := range states {
				if s.Name == name {
					return s.Apply()
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return
	}
	user, _ := sandbox(t)
	for range 8 {
		_ = os.Remove(RecordFile())
		put(t, user, `{"cleanupPeriodDays":90}`)
		var all []*exec.Cmd
		for _, c := range []*Choice{Keep, Whole, Keep, Whole} {
			cmd := exec.Command(os.Args[0], "-test.run=^TestTwoAnswersAtOnce$")
			cmd.Env = append(os.Environ(), "RELEVIO_TEST_ANSWER="+c.Name)
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			all = append(all, cmd)
		}
		for _, cmd := range all {
			if err := cmd.Wait(); err != nil {
				t.Fatal(err)
			}
		}
		keep, whole := look(t, "", Keep), look(t, "", Whole)
		if keep.Answer != Yes || whole.Answer != Yes || keep.DaysBefore() != 90 || len(whole.changed) != 3 {
			t.Fatalf("an answer or an earlier value was lost: %s", get(RecordFile()))
		}
	}
	if left, _ := filepath.Glob(filepath.Dir(user) + "/.relevio*"); len(left) != 0 {
		t.Errorf("left behind: %v", left)
	}
}

func TestALockThatIsNotGivenBack(t *testing.T) {
	user, project := sandbox(t)
	was := lockWait
	lockWait = 50 * time.Millisecond
	t.Cleanup(func() { lockWait = was })
	lock := filepath.Dir(user) + "/relevio.lock"
	none := func([]State) error { return nil }
	put(t, lock+"/pid", "999999999")
	if err := Change(project, none); err != nil {
		t.Errorf("the lock of a dead process: %v", err)
	}
	put(t, lock+"/pid", strconv.Itoa(os.Getpid()))
	if err := Change(project, none); err == nil || !strings.Contains(err.Error(), "another relevio") {
		t.Errorf("the lock of a live one: %v", err)
	}
}

// What relevio does not change stays as the user wrote it, and a no leaves the file as it was.
func TestTheRestOfTheFileIsNotRewritten(t *testing.T) {
	for before, after := range map[string]string{
		"{\r\n\t\"a\" : [1,2],\r\n\t\"cleanupPeriodDays\" :90\r\n}": "{\r\n\t\"a\" : [1,2],\r\n\t\"cleanupPeriodDays\" :36500\r\n}",
		"{\n    \"a\": \"<&>\",\n\n    \"b\": {}\n}\n":              "{\n    \"a\": \"<&>\",\n\n    \"b\": {},\n\n    \"cleanupPeriodDays\": 36500\n}\n",
		"{\n    \"a\": 1\n  , \"b\": 2\n}\n":                        "{\n    \"a\": 1\n  , \"b\": 2\n  , \"cleanupPeriodDays\": 36500\n}\n",
		`{"a":1}`:                                                   `{"a":1,"cleanupPeriodDays": 36500}`,
		"\xef\xbb\xbf{}":                                            "\xef\xbb\xbf{\n  \"cleanupPeriodDays\": 36500}",
		"{\n}\n":                                                    "{\n  \"cleanupPeriodDays\": 36500\n}\n",
		"{\"z\": \"}\\\",\"}":                                       "{\"z\": \"}\\\",\",\"cleanupPeriodDays\": 36500}",
		"{\"cleanupPeriodDays\": 5, \"b\": 2}":                      "{\"cleanupPeriodDays\": 36500, \"b\": 2}",
	} {
		user, project := sandbox(t)
		put(t, user, before)
		apply(t, project, Keep)
		if got := get(user); got != after {
			t.Errorf("%q: a yes left %q, want %q", before, got, after)
		}
		if _, _, err := look(t, project, Keep).Undo(); err != nil {
			t.Fatal(err)
		}
		if got := get(user); got != before && before != "\xef\xbb\xbf{}" {
			t.Errorf("%q: and a no, %q", before, got)
		}
	}
}

// A cut between the record and the settings: nobody changed it by hand, and it is asked again.
func TestAYesThatWasCut(t *testing.T) {
	user, project := sandbox(t)
	put(t, user, `{"cleanupPeriodDays": 60}`)
	put(t, RecordFile(), `{"keep-conversations":{"answer":"yes","on":"2027-01-01","doing":true,"changed":[{"key":"cleanupPeriodDays","was":60}]}}`)
	if s := look(t, project, Keep); !s.Pending || s.Edited || s.Answer != "" {
		t.Errorf("%+v", s)
	}
	put(t, user, `{"cleanupPeriodDays": 36500}`)
	if s := look(t, project, Keep); s.Answer != Yes || len(s.Set()) != 1 {
		t.Errorf("the settings had it already: %+v", s)
	}
	// ... or one key of them, because the other was changed by hand after that.
	put(t, RecordFile(), `{"no-summaries":{"answer":"yes","on":"2027-01-01","doing":true,"changed":[{"key":"autoCompactEnabled"},{"key":"idleCompaction"}]}}`)
	put(t, user, `{"autoCompactEnabled": false, "idleCompaction": true}`)
	if s := look(t, project, Whole); len(s.Set()) != 1 {
		t.Errorf("what it changed is forgotten: %+v", s)
	}
	// A no that was cut after it put things back.
	put(t, user, `{"cleanupPeriodDays": 60}`)
	put(t, RecordFile(), `{"keep-conversations":{"answer":"yes","on":"2027-01-01","changed":[{"key":"cleanupPeriodDays","was":60}]}}`)
	if theirs, _ := undo(t, project, Keep); len(theirs) != 0 {
		t.Errorf("nobody changed it: %v", theirs)
	}
	apply(t, project, Keep)
	if got := get(RecordFile()); strings.Contains(got, "doing") {
		t.Errorf("it ended, and the record does not say so: %s", got)
	}
}

// The folder of a project's file can be a link that somebody committed.
func TestALinkedFolderIsNotTheProjects(t *testing.T) {
	_, project := sandbox(t)
	elsewhere := t.TempDir()
	if err := os.RemoveAll(filepath.Join(project, ".claude")); err != nil {
		t.Fatal(err)
	}
	const text = `{"autoCompactEnabled":false,"precomputeCompactionEnabled":false,"idleCompaction":false}`
	put(t, filepath.Join(elsewhere, "settings.json"), text)
	if err := os.Symlink(elsewhere, filepath.Join(project, ".claude")); err != nil {
		t.Skip(err)
	}
	if err := look(t, project, Whole).UndoInProject(project); err == nil || get(filepath.Join(elsewhere, "settings.json")) != text {
		t.Errorf("it was written through the link: %v", err)
	}
}
