package handoff

import (
	"reflect"
	"testing"
)

func TestWindowsPaths(t *testing.T) {
	for _, c := range [][3]string{{"windows", "/C:/a/v", "C:/a/v"}, {"linux", "/C:/a/v", "/C:/a/v"}, {"windows", "/tmp/v", "/tmp/v"}} {
		if got := fileOfURL(c[0], c[1]); got != c[2] {
			t.Errorf("file URL on %s: %q", c[0], got)
		}
	}
	line := []byte(`{"cwd":"C:\\Users\\me\\app","gitBranch":"pay","message":"says \"gitBranch\":\"decoy\""}`)
	if got := lastField(line, "cwd"); got != `C:\Users\me\app` {
		t.Errorf("cwd %q", got)
	}
	if got := lastField(line, "gitBranch"); got != "pay" {
		t.Errorf("gitBranch %q", got)
	}
}

func TestParseStatus(t *testing.T) {
	got := parseStatus("?? my file\x00R  new.md\x00old.md\x00 M docs/handoff/INDEX.md\x00 M a\x00")
	want := []change{{"??", "my file", ""}, {"R ", "new.md", "old.md"}, {" M", "a", ""}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	if got[1].String() != "R  old.md -> new.md" {
		t.Errorf("got %q", got[1])
	}
}

func TestMigrationKeepsLineBreaks(t *testing.T) {
	l := legacy{branch: "main", commits: "none", areas: "none", note: "x"}
	for in, want := range map[string]string{
		"Branch: main (x)\nCommits: none\n\nB.\n":       "Branch: main\nCommits: none\nAreas: none\n\nBranch note: x\n\nB.\n",
		"Branch: main (x)\r\nCommits: none\r\n\r\nB.\r": "Branch: main\r\nCommits: none\r\nAreas: none\r\n\r\nBranch note: x\r\n\r\nB.\r\n",
	} {
		if got := l.rewrite(in); got != want {
			t.Errorf("got %q", got)
		}
	}
}

func TestOlder(t *testing.T) {
	if !older("0.9.9", "0.25.4") || older("0.25.4", "0.25.4") || older("1.0.0", "0.99.0") {
		t.Error("versions compared wrongly")
	}
}

func TestSessionWalk(t *testing.T) {
	// 0 is a merge of 1 and 2, and both come from 3, whose parent is 4.
	h := &history{ids: []string{"m", "a", "b", "c", "r"}, parents: [][]int{{1, 2}, {3}, {3}, {4}, {}}}
	h.number = map[string]int{}
	for i, id := range h.ids {
		h.number[id] = i
	}
	for _, c := range []struct {
		first, last string
		want        []int
		merges      bool
	}{{"a", "m", []int{0, 1, 2}, true}, {"a", "a", []int{1}, false}, {"m", "m", []int{0, 2}, true}, {"r", "a", []int{1, 3, 4}, false}, {"m", "a", nil, false}} {
		if s := h.session(c.first, c.last); !reflect.DeepEqual(s.commits, c.want) || s.merges != c.merges {
			t.Errorf("%s..%s: %+v", c.first, c.last, s)
		}
	}
}

func TestStartRecordNamesItsHost(t *testing.T) {
	for in, want := range map[string][2]string{"12 abc\n": {"abc", ""}, "12 abc codex\n": {"abc", "codex"}, "12 codex\n": {"", "codex"}, "12\n": {}} {
		if start, commit, host, ok := startRecord(in); !ok || start != 12 || commit != want[0] || host != want[1] {
			t.Errorf("%q: %d %q %q %v", in, start, commit, host, ok)
		}
	}
}
