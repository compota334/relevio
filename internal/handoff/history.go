package handoff

import (
	"bytes"
	"container/heap"
	"strconv"
	"strings"

	"github.com/compota334/relevio/internal/base"
)

// history is the graph of commits behind some tips. Replaying a thousand commit
// ranges took a git each, half a minute in all; with the graph in memory each one
// is a short walk. Commits are numbered so that a child comes before its parents.
type history struct {
	ids     []string
	number  map[string]int
	parents [][]int
}

func loadHistory(dir string, tips []string) (*history, error) {
	h := &history{number: map[string]int{}}
	if len(tips) == 0 {
		return h, nil
	}
	out, err := base.GitBytes(dir, []byte(strings.Join(tips, "\n")+"\n"), "rev-list", "--topo-order", "--parents", "--stdin")
	if err != nil {
		return nil, base.Failf("git could not read the project's history: %v", err)
	}
	var lines [][]string
	for line := range bytes.Lines(out) {
		f := base.Words(string(line))
		h.number[f[0]] = len(lines)
		h.ids = append(h.ids, f[0])
		lines = append(lines, f[1:])
	}
	h.parents = make([][]int, len(lines))
	for i, names := range lines {
		for _, name := range names {
			if n, is := h.number[name]; is {
				h.parents[i] = append(h.parents[i], n)
			}
		}
	}
	return h, nil
}

// session is the commits of a handoff's range.
type session struct {
	commits  []int
	merges   bool
	from, to string // what git calls it: to, without what from can reach ("" is nothing)
}

// session of "first..last", which INCLUDES first: git's own first..last leaves it
// out, so what is left out here is first's parent.
func (h *history) session(first, last string) session {
	s := session{to: last}
	const wanted, unwanted = 1, 2
	marks := map[int]int{h.number[last]: wanted}
	queue := &numbers{h.number[last]}
	open := 1 // wanted commits still in the queue
	if up := h.parents[h.number[first]]; len(up) > 0 {
		s.from = h.ids[up[0]]
		if _, same := marks[up[0]]; !same {
			heap.Push(queue, up[0])
		} else {
			open--
		}
		marks[up[0]] = unwanted
	}
	// Children first: when a commit comes out, everything that leads to it has,
	// so its mark is final.
	for open > 0 {
		n := heap.Pop(queue).(int)
		mark := marks[n]
		if mark == wanted {
			open--
			s.commits = append(s.commits, n)
			s.merges = s.merges || len(h.parents[n]) > 1
		}
		for _, up := range h.parents[n] {
			old, queued := marks[up]
			switch {
			case !queued:
				marks[up] = mark
				heap.Push(queue, up)
				if mark == wanted {
					open++
				}
			case old == wanted && mark == unwanted:
				marks[up] = unwanted
				open--
			}
		}
	}
	return s
}

type numbers []int

func (n numbers) Len() int           { return len(n) }
func (n numbers) Less(i, j int) bool { return n[i] < n[j] }
func (n numbers) Swap(i, j int)      { n[i], n[j] = n[j], n[i] }
func (n *numbers) Push(x any)        { *n = append(*n, x.(int)) }
func (n *numbers) Pop() any {
	last := (*n)[len(*n)-1]
	*n = (*n)[:len(*n)-1]
	return last
}

// touching are the commits behind some tips that changed a path. The path is
// read from the folder the command runs in, as git reads every path.
func touching(tips []string, path string) (map[string]bool, error) {
	touched := map[string]bool{}
	if len(tips) == 0 {
		return touched, nil
	}
	// --full-history: git leaves out a side of a merge that ended up changing
	// nothing, and a session may have worked exactly there.
	out, err := base.GitBytes("", []byte(strings.Join(tips, "\n")+"\n"), "rev-list", "--full-history", "--stdin", "--", path)
	if err != nil {
		return nil, base.Failf("git could not look for the commits that touched %s: %v", base.Printable(path), err)
	}
	for _, id := range base.Words(string(out)) {
		touched[id] = true
	}
	return touched, nil
}

// countIn is how many commits of a session touched the path.
func (h *history) countIn(s session, touched map[string]bool, path string) (int, error) {
	hits := 0
	for _, n := range s.commits {
		if touched[h.ids[n]] {
			hits++
		}
	}
	if hits == 0 || !s.merges {
		return hits, nil
	}
	// With a merge inside, what counts depends on both its sides: git decides.
	args := []string{"rev-list", "--count", s.to}
	if s.from != "" {
		args = append(args, "^"+s.from)
	}
	out, err := base.Git("", append(args, "--", path)...)
	if err != nil {
		return 0, base.Failf("git could not count the commits that touched %s: %v", base.Printable(path), err)
	}
	return strconv.Atoi(out)
}
