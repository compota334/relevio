package handoff

import (
	"fmt"
	"strings"
	"testing"
)

func TestPendingSection(t *testing.T) {
	long := "## Pending\n" + strings.Repeat("- x\n", pendingMax+1)
	for name, c := range map[string]struct{ content, want string }{
		"whole words, and code is not a heading": {"## 1. Todo lo que se hizo\nno\n```\n## Pending\nno\n```\n## 2. Pendiente, por prioridad\n\n1. a\n### 2.1 b\n2. c\n## 3. Lessons\nno\n", "1. a\n### 2.1 b\n2. c"},
		"starting with it wins":                  {"## PR 3, review pending\nno\n## 5. Next steps\nyes\n", "yes"},
		"mentioning it is enough":                {"## PR 3, review pending\nyes\n# End\nno\n", "yes"},
		"TODO in capitals":                       {"# TODO: soon\nyes\n", "yes"},
		"Windows line breaks":                    {"## Pending\r\n\r\n- a\r\n", "- a\r"},
		"none":                                   {"## Suspending\nno\n", ""},
		"cut":                                    {long, strings.Repeat("- x\n", pendingMax) + "[cut here: the section goes on in the file]"},
	} {
		if got := pendingSection(c.content); got != c.want {
			t.Errorf("%s: got %q", name, got)
		}
	}
}

func TestFirstPage(t *testing.T) {
	head := "Session: s\nDev: x\n\n"
	if got := firstPage(head + "## Where it stands\n\nhalf\n\n## Decided by the user\n\n## Not verified\nspeed\n\n## Detail\n\nlong\n"); got != "## Where it stands\nhalf\n## Not verified\nspeed" {
		t.Errorf("got %q", got)
	}
	for _, none := range []string{"## Pending\n\nx\n", "## Pending\nx\n```\n## Detail\n```\n", "## Detailed plan\nx\n", "## Pending\n## Detail\n"} {
		if got := firstPage(head + none); got != "" {
			t.Errorf("%q gives %q", none, got)
		}
	}
	var many strings.Builder
	for i := range pageMax + 5 {
		fmt.Fprintf(&many, "- %d\n", i)
	}
	got := strings.Split(firstPage(head+many.String()+"## Detalle\n"), "\n")
	if len(got) != pageMax+1 || got[pageMax] != "[cut here: the first page goes on in the file]" {
		t.Errorf("%d lines, the last one %q", len(got), got[len(got)-1])
	}
}
