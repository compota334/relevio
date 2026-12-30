package base

import (
	"bytes"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Claude Code marks what an agent's commands start with its session id, and the
// mark outlives the session: it is still there when the process was detached. The
// second mark tells those commands from the tool servers, which the host starts
// and stops by itself.
const (
	sessionMark = "CLAUDE_CODE_SESSION_ID="
	commandMark = "CLAUDE_CODE_CHILD_SESSION="
	ticks       = 100 // per second, in what /proc shows (USER_HZ)
)

type process struct {
	pid, parent int
	name        string
	session     string
	started     float64 // seconds since the computer did
}

// LaunchedBySessions lists what the commands of any agent session left running,
// one entry for each tree of processes. The command that is asking is not one.
func LaunchedBySessions() (list []Launched, known bool) {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return nil, false
	}
	all := map[int]process{}
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		if p, ok := readProcess(pid); ok {
			all[pid] = p
		}
	}
	// The top of a tree is the first one that has the mark.
	top := func(p process) process {
		for {
			up, ok := all[p.parent]
			if !ok || up.session != p.session {
				return p
			}
			p = up
		}
	}
	asking := 0
	if me, ok := all[os.Getpid()]; ok {
		asking = top(me).pid
	}
	trees := map[int][]process{}
	for _, p := range all {
		if root := top(p).pid; root != asking {
			trees[root] = append(trees[root], p)
		}
	}
	uptime := secondsUp()
	for root, tree := range trees {
		slices.SortFunc(tree, func(a, b process) int { return a.pid - b.pid })
		names := []string{all[root].name}
		for _, p := range tree {
			if !slices.Contains(names, p.name) {
				names = append(names, p.name)
			}
		}
		folder, _ := os.Readlink("/proc/" + strconv.Itoa(root) + "/cwd")
		list = append(list, Launched{
			PID: root, Names: names[:min(len(names), 4)], Folder: folder, Session: all[root].session,
			Age: time.Duration(max(uptime-all[root].started, 0) * float64(time.Second)),
		})
	}
	slices.SortFunc(list, func(a, b Launched) int { return a.PID - b.PID })
	return list, true
}

// readProcess is false for one without the marks, of another user, or already gone.
func readProcess(pid int) (process, bool) {
	dir := "/proc/" + strconv.Itoa(pid)
	environ, err := os.ReadFile(dir + "/environ")
	if err != nil {
		return process{}, false
	}
	p, command := process{pid: pid}, false
	for entry := range bytes.SplitSeq(environ, []byte{0}) {
		if v, ok := bytes.CutPrefix(entry, []byte(sessionMark)); ok {
			p.session = string(v)
		}
		command = command || bytes.HasPrefix(entry, []byte(commandMark))
	}
	stat, err := os.ReadFile(dir + "/stat")
	if err != nil || p.session == "" || !command {
		return process{}, false
	}
	// "pid (name) state parent ...": the name may hold spaces and parentheses.
	open, end := bytes.IndexByte(stat, '('), bytes.LastIndexByte(stat, ')')
	if open < 0 || end < open {
		return process{}, false
	}
	fields := Words(string(stat[end+1:]))
	if len(fields) < 20 || fields[0] == "Z" {
		return process{}, false
	}
	p.name = string(stat[open+1 : end])
	p.parent, _ = strconv.Atoi(fields[1])
	started, _ := strconv.ParseFloat(fields[19], 64)
	p.started = started / ticks
	return p, true
}

func secondsUp() float64 {
	content, _ := os.ReadFile("/proc/uptime")
	first, _, _ := strings.Cut(string(content), " ")
	seconds, _ := strconv.ParseFloat(first, 64)
	return seconds
}
