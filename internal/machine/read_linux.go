package machine

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/compota334/relevio/internal/base"
)

// Read looks at the computer. folder is where the project is.
func Read(folder string) Reading {
	r := readFrom("/")
	var disk syscall.Statfs_t
	if syscall.Statfs(folder, &disk) == nil {
		r.DiskFree = int64(disk.Bavail) * disk.Bsize
	}
	return r
}

// readFrom takes the kernel's own files, below a root that a test can make.
func readFrom(root string) Reading {
	r := unread()
	r.power(root + "/sys/class/power_supply")
	r.heat(root + "/sys")
	r.Waited = stalled(root + "/proc/pressure/cpu")
	r.Stalled = stalled(root + "/proc/pressure/memory")
	r.memory(root + "/proc/meminfo")
	return r
}

func text(file string) string {
	content, _ := os.ReadFile(file)
	return strings.TrimSpace(string(content))
}

func whole(file string) int64 {
	n, err := strconv.ParseInt(text(file), 10, 64)
	if err != nil || n < 0 {
		return -1
	}
	return n
}

// power adds up the computer's own batteries. A mouse or a headset has one too,
// whose scope is Device.
func (r *Reading) power(dir string) {
	supplies, _ := os.ReadDir(dir)
	sum, batteries, discharging := int64(0), int64(0), false
	for _, s := range supplies {
		d := dir + "/" + s.Name()
		if text(d+"/scope") == "Device" {
			continue
		}
		switch text(d + "/type") {
		case "Battery":
			if charge := whole(d + "/capacity"); charge >= 0 && charge <= 100 {
				sum, batteries = sum+charge, batteries+1
				discharging = discharging || text(d+"/status") == "Discharging"
			}
		case "Mains", "USB":
			// Several can be there, and one that gives power is enough.
			if on := whole(d + "/online"); on == 1 || on == 0 && r.Plugged < 0 {
				r.Plugged = int(on)
			}
		}
	}
	if batteries == 0 {
		r.Plugged = -1 // nothing to run out of
		return
	}
	r.Battery = int(sum / batteries)
	if r.Plugged < 0 && discharging {
		r.Plugged = 0
	}
}

func (r *Reading) heat(sys string) {
	// Intel, then AMD: the sensor of the whole processor.
	sensors, _ := filepath.Glob(sys + "/class/hwmon/hwmon*/temp1_input")
	for _, s := range sensors {
		switch text(filepath.Dir(s) + "/name") {
		case "coretemp", "k10temp", "zenpower", "cpu_thermal":
			if milli := whole(s); milli > 0 {
				r.Celsius = int(milli / 1000)
			}
		}
	}
	r.Slowed = whole(sys + "/devices/system/cpu/cpu0/thermal_throttle/package_throttle_total_time_ms")
}

// stalled reads the "some" line of a pressure file: its share of the last minute.
func stalled(file string) int {
	first, _, _ := strings.Cut(text(file), "\n")
	for _, field := range base.Words(first) {
		if v, ok := strings.CutPrefix(field, "avg60="); ok {
			if share, err := strconv.ParseFloat(v, 64); err == nil && share >= 0 {
				return int(share)
			}
		}
	}
	return -1
}

func (r *Reading) memory(file string) {
	for line := range strings.Lines(text(file)) {
		f := base.Words(line)
		if len(f) < 2 {
			continue
		}
		n, err := strconv.ParseInt(f[1], 10, 64)
		if err != nil {
			continue
		}
		switch f[0] {
		case "MemTotal:":
			r.MemTotal = n * 1024
		case "MemAvailable:":
			r.MemFree = n * 1024
		}
	}
}

// Started is when the computer started, or the zero time when that is not known.
func Started() time.Time { return startedIn("/proc/stat") }

func startedIn(file string) time.Time {
	for line := range strings.Lines(text(file)) {
		if f := base.Words(line); len(f) == 2 && f[0] == "btime" {
			if at, err := strconv.ParseInt(f[1], 10, 64); err == nil && at > 0 {
				return time.Unix(at, 0)
			}
		}
	}
	return time.Time{}
}
