package hooks

import (
	"bytes"
	"encoding/json"
	"math"
	"os"
	"path"

	"github.com/compota334/relevio/internal/base"
)

// Two Claude Code defaults destroy what relevio exists to keep, and each is
// fixed by keys in the user's settings file:
//   - cleanupPeriodDays: every transcript older than it is deleted in silence (30
//     days by default), and a deleted conversation cannot be resumed. relevio
//     raises it to 100 years in BOTH ways of installing it: the sweep runs over
//     every project of the machine, so a project's own value protects no other.
//   - the three automatic compactions, all on by default (when the window fills,
//     preparing that summary in the background, and after about an hour idle).
//     install.sh turns them off in the project's settings. A plugin cannot carry
//     the keys, so for a plugin it is done here. An explicit true is switched
//     too: installing relevio IS the decision not to have conversations
//     compacted. /compact by hand still works.
//
// Rules, each for a reason: only on Claude Code (not ZCode, nor a host that
// sends no transcript); never through a symbolic link nor into a file that is
// not a JSON object; every other key kept and no value of theirs printed, since
// they can hold secrets; whatever the Claude Code version, an older one ignores
// a key it does not know; and only from a session that announces it.
const retentionDays = 36500

var noCompaction = []string{"autoCompactEnabled", "precomputeCompactionEnabled", "idleCompaction"}

// change is a key to set, with the value it had, "" when it was not there.
type change struct {
	key, value, was string
}

// neededChanges lists the keys of a settings object that are not right yet.
func neededChanges(settings object, compactionToo bool) []change {
	var todo []change
	add := func(key, value string, right bool) {
		if !right {
			was, _ := settings.get(key)
			todo = append(todo, change{key, value, safeValue(was)})
		}
	}
	// A whole number of at least that many days is kept.
	days, _ := settings.get("cleanupPeriodDays")
	var n float64
	add("cleanupPeriodDays", num(retentionDays),
		json.Unmarshal(days, &n) == nil && n >= retentionDays && n == math.Floor(n))
	if compactionToo {
		for _, key := range noCompaction {
			v, _ := settings.get(key)
			add(key, "false", string(v) == "false")
		}
	}
	return todo
}

// safeValue is a value from a settings file, to be quoted to the agent: anything
// but a short run of plain characters could carry text addressed to it.
func safeValue(raw json.RawMessage) string {
	var flat bytes.Buffer
	if json.Compact(&flat, raw) != nil {
		return ""
	}
	b := flat.Bytes()
	b = b[:min(len(b), 20)]
	for i, c := range b {
		if !plain(c) && c != '.' {
			b[i] = '?'
		}
	}
	return string(b)
}

// ensureSettings sets the keys that are missing and returns the notice for the
// agent, or nothing when they were all right already.
func ensureSettings(compactionToo bool) string {
	file := base.ConfigDir() + "/settings.json"
	info, err := os.Lstat(file)
	missing := err != nil
	link := !missing && info.Mode()&os.ModeSymlink != 0
	const linked = " is a symbolic link, usually managed by a dotfiles tool, and writing through it would replace the link with a plain file"

	var settings object
	problem := ""
	if !missing {
		data, err := os.ReadFile(file)
		var ok bool
		if settings, ok = parseObject(data); !ok {
			if err == nil && len(bytes.TrimSpace(withoutBOM(data))) == 0 {
				return "" // an empty file has always been left alone, in silence
			}
			problem = file + " is not a valid JSON object, and rewriting it could destroy settings (once it is valid, relevio does it by itself)"
			if link && os.IsNotExist(err) {
				problem = file + linked
			}
		}
	}
	todo := neededChanges(settings, compactionToo)
	if len(todo) == 0 {
		return ""
	}
	if link && problem == "" {
		problem = file + linked
	}
	if problem == "" {
		for _, c := range todo {
			settings.set(c.key, json.RawMessage(c.value))
		}
		if replaceFile(file, settings.format()) != nil {
			problem = "relevio could not write " + file
		}
	}

	pairs, parts, why, whyCompact, managed := "", "", "", "", ""
	for i, c := range todo {
		and := ""
		if i > 0 {
			and = " and"
		}
		was := ""
		if c.key == "cleanupPeriodDays" {
			was = " (it was " + c.was + ")"
			if c.was == "" {
				was = " (it was unset: 30 days)"
			}
			why = " By default Claude Code deletes conversations after 30 days."
			if from, value := managedRetention(); from != "" {
				managed = " Managed settings in " + from + " set it to " + value + " and win: say so too."
			}
		} else {
			if c.was != "" {
				was = " (it was " + c.was + ")"
			}
			whyCompact = " Automatic compaction summarizes conversations away; manual /compact still works."
		}
		pair := and + ` "` + c.key + `": ` + c.value
		pairs += pair
		parts += pair + was
	}
	why += whyCompact
	if problem != "" {
		return "SETTINGS NOT CHANGED:" + why + " relevio did not set" + pairs + " because " + problem + ". Tell the user in one line to set it in that file themselves."
	}
	return "SETTINGS CHANGED: relevio set" + parts + " in " + file + ", once." + why + managed + " Tell the user in one line."
}

// replaceFile writes a file whole or not at all, readable only by the user.
func replaceFile(file string, data []byte) error {
	if err := os.MkdirAll(path.Dir(file), 0o777); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(path.Dir(file), path.Base(file)+".relevio.")
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	if closed := tmp.Close(); err == nil {
		err = closed
	}
	if err == nil {
		err = os.Rename(tmp.Name(), file)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
	}
	return err
}

// managedRetention is the organization's settings file whose cleanupPeriodDays
// wins over the user's, and the value, or nothing.
func managedRetention() (file, value string) {
	for _, f := range managedFiles() {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		o, _ := parseObject(data)
		if v, ok := o.get("cleanupPeriodDays"); ok {
			file, value = f, safeValue(v)
		}
	}
	return file, value
}
