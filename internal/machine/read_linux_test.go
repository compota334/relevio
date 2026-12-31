package machine

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadFromTheKernelsFiles(t *testing.T) {
	root := t.TempDir()
	put := func(name, content string) {
		t.Helper()
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(content+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := readFrom(root); got != unread() {
		t.Errorf("an empty system reads as %+v", got)
	}
	supply := "sys/class/power_supply/"
	put(supply+"AC/type", "Mains")
	put(supply+"AC/online", "0")
	if got := readFrom(root); got.Plugged != -1 {
		t.Error("a computer with no battery has nothing to warn about")
	}
	put(supply+"BAT0/type", "Battery")
	put(supply+"BAT0/capacity", "80")
	put(supply+"BAT0/status", "Discharging")
	put(supply+"mouse/type", "Battery")
	put(supply+"mouse/scope", "Device")
	put(supply+"mouse/capacity", "3")
	put(supply+"usb/type", "USB")
	put(supply+"usb/online", "0")
	put("sys/class/hwmon/hwmon0/name", "nvme")
	put("sys/class/hwmon/hwmon0/temp1_input", "33000")
	put("sys/class/hwmon/hwmon4/name", "coretemp")
	put("sys/class/hwmon/hwmon4/temp1_input", "71500")
	put("sys/devices/system/cpu/cpu0/thermal_throttle/package_throttle_total_time_ms", "77407")
	put("proc/pressure/cpu", "some avg10=26.58 avg60=21.28 avg300=31.11 total=414708797\nfull avg10=0.00 avg60=99.00 avg300=0.00 total=0")
	put("proc/pressure/memory", "some avg10=0.16 avg60=0.15 avg300=0.07 total=904163")
	put("proc/meminfo", "MemTotal:       16264368 kB\nMemFree:          500000 kB\nMemAvailable:    8413924 kB")
	want := Reading{Plugged: 0, Battery: 80, Celsius: 71, Waited: 21, Stalled: 0, Slowed: 77407, MemFree: 8413924 * 1024, MemTotal: 16264368 * 1024, DiskFree: -1}
	if got := readFrom(root); got != want {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
	put(supply+"usb/online", "1")
	if got := readFrom(root); got.Plugged != 1 {
		t.Error("a charger on USB counts as plugged in")
	}
	put(supply+"BAT0/capacity", "garbage")
	if got := readFrom(root); got.Battery != -1 {
		t.Error("a charge that cannot be read was made up")
	}
}

func TestStarted(t *testing.T) {
	file := filepath.Join(t.TempDir(), "stat")
	if !startedIn(file).IsZero() {
		t.Error("a start was made up")
	}
	if err := os.WriteFile(file, []byte("cpu  1 2 3\nbtime 1798664000\nprocesses 9\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := startedIn(file).Unix(); got != 1798664000 {
		t.Errorf("got %d", got)
	}
}
