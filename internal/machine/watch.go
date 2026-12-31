package machine

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/compota334/relevio/internal/base"
)

const (
	// LowBattery is the charge at which work has to be put away, in percent, when
	// the user sets no other.
	LowBattery = 20
	// hot is how much of the time since the last look the processor has to have
	// spent slowed down by heat. Measured on a laptop with an old fan: 17% under
	// a load that kept it over 85 C, and near 0 with spikes to 97 C that passed.
	hot = 10
	// short is the share of a minute that programs waited for memory.
	short = 10
	// fullDisk is room that a build, a test run or a push can use up by itself.
	fullDisk = 2_000_000_000

	betweenLooks = time.Minute
)

// Watch says what changed for the worse since the last look, once for each thing
// until it gets better. It remembers in file, and looks at most once a minute: it
// is asked after every tool call. low is the battery charge to warn at.
func Watch(file string, now time.Time, low int, look func() Reading) string {
	old := func(name string) bool {
		info, err := os.Stat(name)
		return err != nil || now.Sub(info.ModTime()).Abs() >= betweenLooks
	}
	if !old(file) {
		return ""
	}
	// Tool calls that end together ask at the same moment, and only one may answer.
	lock := file + ".lock"
	f, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) && old(lock) {
			_ = os.Remove(lock) // of one that was killed: the next call looks
		}
		return ""
	}
	f.Close()
	defer os.Remove(lock)
	if !old(file) { // another one looked between the question and the lock
		return ""
	}
	is, message := recall(file).next(look(), now, low)
	if os.WriteFile(file, []byte(is.String()), 0o600) != nil {
		return "" // what cannot be remembered would be said every time
	}
	_ = os.Chtimes(file, now, now)
	return message
}

// memory is what was already said, and where the heat count stood.
type memory struct {
	at     int64 // when it was written, 0 at the first look
	slowed int64
	said   string // one letter for each thing already said
}

func (m memory) String() string { return fmt.Sprintf("%d %d %s\n", m.at, m.slowed, m.said) }

func recall(file string) memory {
	content, _ := os.ReadFile(file)
	f := base.Words(string(content))
	if len(f) < 2 {
		return memory{}
	}
	at, err := strconv.ParseInt(f[0], 10, 64)
	slowed, err2 := strconv.ParseInt(f[1], 10, 64)
	if err != nil || err2 != nil {
		return memory{}
	}
	m := memory{at: at, slowed: slowed}
	if len(f) > 2 {
		m.said = f[2]
	}
	return m
}

func (m memory) next(r Reading, now time.Time, low int) (memory, string) {
	is := memory{at: now.Unix(), slowed: r.Slowed}
	var news []string
	tell := func(letter string, bad bool, message string) {
		if !bad {
			return
		}
		is.said += letter
		if !strings.Contains(m.said, letter) {
			news = append(news, message)
		}
	}
	onBattery := r.Plugged == 0 && r.Battery >= 0
	empty := onBattery && r.Battery <= low
	tell("l", empty, fmt.Sprintf("the battery is at %d%% and the computer is NOT plugged in, so it may turn off. Save the work now, in this order: commit what is in progress, even half done, saying so in the message; stop what you left running in the background; push, and if there is no network leave it committed. Tell the user in one line, and start nothing long until it is plugged in.", r.Battery))
	// Said even when the battery is already low, so that it is not news later.
	if onBattery {
		is.said += "u"
		if !empty && !strings.Contains(m.said, "u") {
			news = append(news, fmt.Sprintf("the computer is running on battery, %d%% left. Nothing to do now: keep it in mind before starting something long, and commit often.", r.Battery))
		}
	}
	elapsed := (now.Unix() - m.at) * 1000
	slowed := r.Slowed - m.slowed
	share := int64(0)
	if m.at > 0 && elapsed > 0 && r.Slowed >= 0 && m.slowed >= 0 && slowed > 0 {
		share = min(slowed*100/elapsed, 100)
	}
	tell("h", share >= hot, fmt.Sprintf("the processor slowed itself down because of heat for %d%% of the time since the last look. Run heavy things (builds, test suites) one at a time and with few processors, and wait with the ones that can wait. What is heating it may not be yours: stop only what you started.", share))
	tell("m", r.Stalled >= short, "programs are waiting because memory is short. Close what you started and no longer need, and start nothing big.")
	tell("d", r.DiskFree >= 0 && r.DiskFree < fullDisk, fmt.Sprintf("only %s GB of disk are free where the project is. Builds, tests and commits can fail: tell the user, and delete nothing you did not create.", gb(r.DiskFree)))
	if len(news) == 0 {
		return is, ""
	}
	return is, "COMPUTER: " + strings.Join(news, "\nCOMPUTER: ")
}
