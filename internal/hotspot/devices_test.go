package hotspot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// stations answers `iw ... station dump` and the neighbour table.
type stations struct{ dump, neigh string }

func (s *stations) Run(_, name string, args ...string) (string, error) {
	if name == "iw" && args[len(args)-1] == "dump" {
		return s.dump, nil
	}
	if name == "ip" {
		return s.neigh, nil
	}
	return "", nil
}

func station(mac string, rx, tx, secs string, authorized string) string {
	return "Station " + mac + " (on hcap0)\n\trx bytes:\t" + rx + "\n\ttx bytes:\t" + tx +
		"\n\tauthorized:\t" + authorized + "\n\tconnected time:\t" + secs + " seconds\n"
}

const phone, laptop = "7a:bb:8c:b7:36:86", "aa:bb:cc:dd:ee:01"

func deviceManager(t *testing.T) (*Manager, *stations) {
	d := t.TempDir()
	f := &stations{}
	m := &Manager{Run: f, StateDir: filepath.Join(d, "user"), APStats: filepath.Join(d, "root.json"), APLeases: filepath.Join(d, "leases")}
	os.WriteFile(m.APLeases, []byte("1 "+phone+" 10.42.42.162 telefon *\n1 "+laptop+" 10.42.42.7 * *\n"), 0o644)
	return m, f
}

func TestDevicesConcurrent(t *testing.T) {
	m, f := deviceManager(t)
	st := Status{Active: true, State: State{Interface: "hcap0", Concurrent: true, Session: "s1"}}
	// The root watcher's file of an earlier run: not shown in this one.
	os.WriteFile(m.APStats, []byte(`{"session":"old","devices":{"`+phone+`":{"up":100,"down":1000,"ip":"10.0.0.1","hostname":"telefon"}}}`), 0o644)
	// The laptop has a lease but only the phone is associated and authorised.
	f.dump = station(phone, "5", "50", "3", "yes") + station(laptop, "9", "9", "1", "no")
	r, err := m.Devices(st)
	if err != nil || r.Connected != 1 || len(r.Devices) != 1 {
		t.Fatalf("a lease or failed password must not count: %+v %v", r, err)
	}
	d := r.Devices[0]
	if d.Name != "telefon" || d.IP != "10.42.42.162" || d.Up != 5 || d.Down != 50 || r.Down != 50 || !d.Connected {
		t.Fatalf("%+v", d)
	}
	if _, err := os.Stat(m.statsPath()); err == nil {
		t.Fatal("the app must not duplicate the watcher's history")
	}
	// The watcher's file of this run: a device that left is still listed.
	os.WriteFile(m.APStats, []byte(`{"session":"s1","devices":{"`+phone+`":{"up":7,"down":70,"live":true,"last_rx":7,"last_tx":70,"seconds":3},"`+laptop+`":{"up":1,"down":2}}}`), 0o644)
	f.dump = station(phone, "7", "70", "3", "yes")
	if r, _ = m.Devices(st); r.Connected != 1 || len(r.Devices) != 2 || r.Up != 8 || r.Devices[1].Connected {
		t.Fatalf("this run's history: %+v", r)
	}
	// Stopped: nothing is listed.
	if r, err = m.Devices(Status{}); err != nil || r.Connected != 0 || len(r.Devices) != 0 || r.Up != 0 || r.Down != 0 {
		t.Fatalf("a stopped hotspot lists devices: %+v %v", r, err)
	}
	// Started again: the earlier run is gone.
	st.State.Session = "s2"
	f.dump = station(laptop, "3", "4", "1", "yes")
	if r, _ = m.Devices(st); len(r.Devices) != 1 || r.Devices[0].MAC != laptop || r.Up != 3 || r.Down != 4 {
		t.Fatalf("the earlier run is still listed: %+v", r)
	}
}

func TestDevicesNetworkManagerPerRun(t *testing.T) {
	m, f := deviceManager(t)
	st := Status{Active: true, State: State{Interface: "wlan1", UUID: "u1"}}
	f.dump = station(laptop, "10", "20", "5", "yes")
	f.neigh = "10.42.0.9 lladdr " + laptop + " REACHABLE\n"
	os.Remove(m.APLeases)
	r, err := m.Devices(st)
	if err != nil || r.Devices[0].Name != laptop || r.Devices[0].IP != "10.42.0.9" {
		t.Fatalf("%+v %v", r, err)
	}
	f.dump = ""
	if r, _ = m.Devices(st); len(r.Devices) != 1 || r.Connected != 0 || r.Up != 10 {
		t.Fatalf("a device that left this run must stay listed: %+v", r)
	}
	st.State.UUID = "u2" // stopped and started again
	f.dump = station(laptop, "1", "2", "9", "yes")
	if r, _ = m.Devices(st); r.Up != 1 || r.Down != 2 || len(r.Devices) != 1 {
		t.Fatalf("the earlier run was added: %+v", r)
	}
}

func TestRename(t *testing.T) {
	m, f := deviceManager(t)
	f.dump = station(phone, "1", "1", "1", "yes")
	st := Status{Active: true, State: State{Interface: "hcap0", Concurrent: true, Session: "s"}}
	if err := m.Rename(strings.ToUpper(phone), "  Anamın telefonu\n"); err != nil {
		t.Fatal(err)
	}
	if info, _ := os.Stat(m.namesPath()); info.Mode().Perm() != 0o600 {
		t.Fatal(info.Mode())
	}
	if r, _ := m.Devices(st); r.Devices[0].Name != "Anamın telefonu" {
		t.Fatal(r.Devices[0].Name)
	}
	m.Rename(phone, "")
	if r, _ := m.Devices(st); r.Devices[0].Name != "telefon" {
		t.Fatal(r.Devices[0].Name)
	}
}
