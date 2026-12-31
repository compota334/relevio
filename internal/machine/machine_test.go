package machine

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func reading(change func(*Reading)) Reading {
	r := unread()
	change(&r)
	return r
}

func TestLineLeavesOutWhatWasNotRead(t *testing.T) {
	for _, c := range []struct {
		r    Reading
		want string
	}{
		{unread(), ""},
		{Reading{1, 80, 80, 26, 0, 5, 8_400_000_000, 16_600_000_000, 35_900_000_000}, "COMPUTER: plugged in, battery 80%; processor 80 C, busy; 8.4 of 16 GB of memory free; 35 GB of disk free."},
		{reading(func(r *Reading) { r.Plugged, r.Battery = 0, 0 }), "COMPUTER: ON BATTERY, 0% left."},
		{reading(func(r *Reading) { r.Waited = 60 }), "COMPUTER: processor very busy."},
		{reading(func(r *Reading) { r.Celsius = 50 }), "COMPUTER: processor 50 C."},
		{reading(func(r *Reading) { r.DiskFree = 950_000_000 }), "COMPUTER: 0.9 GB of disk free."},
	} {
		if got := c.r.Line(); got != c.want {
			t.Errorf("got  %q\nwant %q", got, c.want)
		}
	}
}

// Each thing is said when it starts, not again while it lasts, and again if it
// comes back.
func TestWatchSaysEachChangeOnce(t *testing.T) {
	file, now := filepath.Join(t.TempDir(), "computer"), time.Unix(1_800_000_000, 0)
	step := func(name, want string, change func(*Reading)) {
		t.Helper()
		now = now.Add(2 * time.Minute)
		got := Watch(file, now, LowBattery, func() Reading { return reading(change) })
		if want == "" && got != "" || !strings.Contains(got, want) {
			t.Errorf("%s: got %q, want %q", name, got, want)
		}
	}
	battery := func(plugged, charge int) func(*Reading) {
		return func(r *Reading) { r.Plugged, r.Battery = plugged, charge }
	}
	step("plugged in", "", battery(1, 15))
	step("unplugged", "running on battery, 79% left", battery(0, 79))
	step("still unplugged", "", battery(0, 60))
	step("low", "commit what is in progress", battery(0, 20))
	step("still low", "", battery(0, 12))
	step("plugged in again", "", battery(1, 12))
	step("unplugged while low", "NOT plugged in", battery(0, 11))
	step("nothing can be read", "", func(*Reading) {})

	slowed := func(ms int64) func(*Reading) { return func(r *Reading) { r.Slowed = ms } }
	step("the count alone says nothing", "", slowed(900_000))
	step("a spike", "", slowed(905_000))
	step("heat that lasts", "slowed itself down because of heat for 17%", slowed(925_400))
	step("it goes on", "", slowed(950_000))
	step("it cooled down", "", slowed(950_000))
	step("the computer restarted", "", slowed(10))

	step("short memory", "memory is short", func(r *Reading) { r.Stalled = 10 })
	step("full disk", "only 1.9 GB of disk", func(r *Reading) { r.DiskFree = 1_999_000_000 })
}

// Tool calls that end together ask at the same time.
func TestWatchSaysItOnceToManyAtOnce(t *testing.T) {
	battery := func() Reading {
		time.Sleep(2 * time.Millisecond)
		return reading(func(r *Reading) { r.Plugged, r.Battery = 0, 50 })
	}
	for round := range 40 {
		file := filepath.Join(t.TempDir(), "computer")
		if round%2 == 1 { // with a memory from before, already old
			Watch(file, time.Now().Add(-time.Hour), LowBattery, func() Reading { return unread() })
		}
		var said atomic.Int32
		var wg sync.WaitGroup
		for range 8 {
			wg.Go(func() {
				if Watch(file, time.Now(), LowBattery, battery) != "" {
					said.Add(1)
				}
			})
		}
		wg.Wait()
		if said.Load() != 1 {
			t.Fatalf("round %d: said %d times", round, said.Load())
		}
	}
}

func TestWatchSurvivesOneThatWasKilled(t *testing.T) {
	file, now := filepath.Join(t.TempDir(), "computer"), time.Now()
	if err := os.WriteFile(file+".lock", nil, 0o600); err != nil {
		t.Fatal(err)
	}
	look := func() Reading { return reading(func(r *Reading) { r.Plugged, r.Battery = 0, 50 }) }
	Watch(file, now.Add(2*time.Minute), LowBattery, look)
	if Watch(file, now.Add(2*time.Minute), LowBattery, look) == "" {
		t.Error("an old lock silences it for good")
	}
}

func TestWatchLooksOnceAMinute(t *testing.T) {
	file, now, looks := filepath.Join(t.TempDir(), "computer"), time.Now(), 0
	look := func() Reading { looks++; return reading(func(r *Reading) { r.Plugged, r.Battery = 0, 50 }) }
	for _, after := range []time.Duration{0, time.Second, 59 * time.Second, 61 * time.Second} {
		Watch(file, now.Add(after), LowBattery, look)
	}
	if looks != 2 {
		t.Errorf("looked %d times", looks)
	}
}
