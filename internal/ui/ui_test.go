package ui

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	coreglib "github.com/diamondburned/gotk4/pkg/core/glib"
	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"

	"hotspothc/internal/devices"
	"hotspothc/internal/hotspot"
)

// fakeSystem is a machine with one radio connected to "Home". Nothing here is
// executed; the manager only sees the canned command output.
type fakeSystem struct {
	mu       sync.Mutex
	apState  string
	apStats  string
	freq     string
	stations string // iw station dump of hcap0
	neigh    string // ip -4 neigh of hcap0
	calls    []string
	stdin    string
	runs     int // hotspot starts; each gets its own session token
}

const phoneMAC, laptopMAC = "7a:bb:8c:b7:36:86", "3c:22:fb:10:aa:01"

func newFake(d string) *fakeSystem {
	return &fakeSystem{
		apState: filepath.Join(d, "apsta.json"), apStats: filepath.Join(d, "stats.json"), freq: "2412",
		stations: "Station " + phoneMAC + " (on hcap0)\n\trx bytes:\t2048\n\ttx bytes:\t5242880\n\tauthorized:\tyes\n",
		neigh:    "192.168.12.34 lladdr " + phoneMAC + " REACHABLE\n",
	}
}

func (f *fakeSystem) manager(d string) *hotspot.Manager {
	helper := filepath.Join(d, "helper")
	os.WriteFile(helper, nil, 0o755)
	return &hotspot.Manager{Run: f, StateDir: filepath.Join(d, "state"), Helper: helper, HelperState: filepath.Join(d, "h.json"),
		UFWConf: filepath.Join(d, "ufw.conf"), Sleep: func(time.Duration) {}, APState: f.apState, APReason: filepath.Join(d, "reason"),
		APStats: f.apStats, APLeases: filepath.Join(d, "leases")}
}

func (f *fakeSystem) Run(stdin, name string, args ...string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	line := name + " " + strings.Join(args, " ")
	f.calls = append(f.calls, line)
	switch {
	case line == "iw dev":
		return "phy#0\n\tInterface wlan0\n\t\tssid Home\n\t\ttype managed\n\t\tchannel 1 (" + f.freq + " MHz)\n", nil
	case line == "iw dev hcap0 info":
		return "type AP\n", nil
	case line == "iw dev hcap0 station dump":
		f.watch()
		return f.stations, nil
	case line == "ip -4 neigh show dev hcap0":
		return f.neigh, nil
	case strings.HasPrefix(line, "iw phy"):
		data, err := os.ReadFile("../hotspot/testdata/ax201.txt")
		return string(data), err
	case line == "nmcli -t -f RUNNING general":
		return "running\n", nil
	case line == "nmcli radio wifi":
		return "enabled\n", nil
	case strings.HasPrefix(line, "nmcli -g GENERAL.STATE"):
		return "100 (connected)\nHome\n", nil
	case strings.HasPrefix(line, "nmcli -g GENERAL.TYPE"):
		return "wifi\n", nil
	case strings.HasPrefix(line, "ip -4 route"):
		return "default via 10.0.0.1 dev wlan0\n", nil
	case name == "pkexec" && args[len(args)-1] == "ap-start":
		f.stdin = stdin
		f.runs++
		os.WriteFile(f.apState, []byte(fmt.Sprintf(`{"ssid":"Test","share":true,"ready":true,"token":"run%d"}`, f.runs)), 0o644)
	case name == "pkexec" && args[len(args)-1] == "ap-stop":
		f.watch() // the watcher's final sample
		os.Remove(f.apState)
	}
	return "", nil
}

// watch does what the root watcher does while a hotspot runs: it adds the
// stations' counters to its file, which belongs to the current run.
func (f *fakeSystem) watch() {
	if _, err := os.Stat(f.apState); err != nil {
		return
	}
	l := &devices.Ledger{}
	if data, err := os.ReadFile(f.apStats); err == nil {
		json.Unmarshal(data, l)
	}
	l.Update(fmt.Sprint("run", f.runs), devices.ParseStations(f.stations), devices.ParseLeases(""))
	data, _ := json.Marshal(l)
	os.WriteFile(f.apStats, data, 0o644)
}

func (f *fakeSystem) ran(part string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.ContainsFunc(f.calls, func(c string) bool { return strings.Contains(c, part) })
}

// click presses a button at once (Activate would wait for the press animation).
func click(b *gtk.Button) { coreglib.InternObject(b).Emit("clicked") }

// parentIs compares widgets by their GTK object, not their Go wrapper.
func parentIs(child, parent gtk.Widgetter) bool {
	p := gtk.BaseWidget(child).Parent()
	return p != nil && coreglib.InternObject(p).Native() == coreglib.InternObject(parent).Native()
}

type step struct {
	name  string
	ready func() bool
	act   func()
}

// drive runs the steps on the GTK main loop: each waits for its condition,
// then acts. When the loop ends, *stuck names the step that never became
// ready, or is "" when all ran.
func drive(app *gtk.Application, w **window, stuck *string, steps []step) {
	*stuck = "" // set once the steps run; a step that never runs sets it again
	i, ticks := 0, 0
	glib.TimeoutAdd(100, func() bool {
		ticks++
		if i < len(steps) && steps[i].ready() {
			steps[i].act()
			i, ticks = i+1, 0
		} else if i < len(steps) && ticks%20 == 0 {
			(*w).refresh()
		}
		if i == len(steps) || ticks > 150 {
			if i < len(steps) {
				*stuck = steps[i].name
			}
			app.Quit()
			return false
		}
		return true
	})
}

func readSettings(t *testing.T, w *window) string {
	data, err := os.ReadFile(w.path)
	if err != nil {
		t.Error("settings:", err)
	}
	return string(data)
}

// TestInteraction presses the real buttons. Run with "make uitest".
func TestInteraction(t *testing.T) {
	os.Setenv("GTK_THEME", "Default:dark") // as Run does
	if os.Getenv("HOTSPOTHC_UI_TEST") == "" {
		t.Skip("needs a headless GTK display: make uitest")
	}
	d := t.TempDir()
	f := newFake(d)
	mgr := f.manager(d)

	app := gtk.NewApplication(appID+".test", gio.ApplicationNonUnique)
	var w *window
	stuck := "never activated"
	app.ConnectActivate(func() {
		w = build(app, mgr)
		w.win.Present()
		w.ssid.SetText("Test")
		w.password.SetText("s3cret-pass")

		drive(app, &w, &stuck, []step{
			{"Start is available beside Wi-Fi", func() bool { return w.plan.Concurrent && w.toggle.Sensitive() }, func() {
				theme := gtk.IconThemeGetForDisplay(gdk.DisplayGetDefault())
				for _, n := range []string{"hotspot", "hotspot-off", "qr", "sparkle", "copy", "lock", "warning"} {
					if !theme.HasIcon(ic(n)) {
						t.Error("icon not installed:", ic(n))
					}
				}
				if !strings.Contains(w.qrSSID.Text(), "«Test»") {
					t.Error("QR steps:", w.qrSSID.Text())
				}
				if w.errBox.Visible() || w.count.Text() != "0/8" {
					t.Error("unexpected message or count:", w.errLabel.Text(), w.count.Text())
				}
				if w.heroTitle.Text() != "Hotspot söndürülüb" || !w.chips[0].Visible() || w.chips[0].Text() != "Wi-Fi ilə yanaşı" ||
					w.chips[1].Text() != "2.4 GHz · kanal 1" {
					t.Error("status card:", w.heroTitle.Text(), w.chips[0].Text(), w.chips[1].Text())
				}
				if !w.planBox.Visible() || !strings.Contains(w.planLabel.Text(), "wlan0 bağlantısı saxlanılacaq") {
					t.Error("plan panel:", w.planBox.Visible(), w.planLabel.Text())
				}
				if !w.qrFrame.Visible() || w.qrEmpty.Visible() || !strings.Contains(w.qrShown, "S:Test;P:s3cret-pass") {
					t.Error("QR:", w.qrFrame.Visible(), w.qrShown)
				}

				// An unusable password: no code, a reason, no Start.
				w.password.SetText("short")
				if w.qrFrame.Visible() || !w.qrEmpty.Visible() || w.toggle.Sensitive() ||
					!w.hint.Visible() || !strings.Contains(w.hint.Text(), "8–63") || !w.password.HasCSSClass("invalid") {
					t.Error("invalid password accepted:", w.qrFrame.Visible(), w.toggle.Sensitive(), w.hint.Text())
				}
				w.password.SetText("s3cret-pass")
				if w.hint.Visible() || !w.toggle.Sensitive() || w.password.HasCSSClass("invalid") {
					t.Error("valid password still flagged:", w.hint.Text())
				}

				// Options are saved at once and reach the QR code.
				w.hidden.SetActive(true)
				if !strings.Contains(w.qrShown, "H:true;") || !strings.Contains(readSettings(t, w), `"hidden": true`) {
					t.Error("hidden network:", w.qrShown)
				}
				w.hidden.SetActive(false)
				w.share.SetActive(false)
				if !strings.Contains(readSettings(t, w), `"share": false`) || w.config().Share {
					t.Error("share switch not saved")
				}
				w.share.SetActive(true)
				w.remember.SetActive(false)
				if s := readSettings(t, w); strings.Contains(s, "s3cret") || !strings.Contains(s, `"remember_password": false`) {
					t.Error("password stored although not remembered:", s)
				}
				w.remember.SetActive(true)
				if !strings.Contains(readSettings(t, w), "s3cret-pass") {
					t.Error("password not remembered")
				}
				w.band.SetSelected(2)
				if w.config().Band != "a" || !strings.Contains(readSettings(t, w), `"band": "a"`) {
					t.Error("band:", w.config().Band)
				}
				w.band.SetSelected(0)

				// The generated password is valid and replaces the old one.
				click(w.generate)
				if p := w.password.Text(); p == "s3cret-pass" || w.config().Validate() != nil {
					t.Error("generated password:", p)
				}
				click(w.copyPass)
				if !w.toast.RevealChild() || w.toastLabel.Text() != "Parol kopyalandı" {
					t.Error("no confirmation of the copy")
				}
				w.password.SetText("s3cret-pass")
			}},
			{"plan checked again after the options", func() bool { return !w.polling && w.toggle.Sensitive() && w.plan.Concurrent }, func() {
				click(w.toggle)
				if !w.busy || w.toggleLabel.Text() != "Başladılır…" || !w.spinner.Visible() || w.ssid.Sensitive() || w.toggle.Sensitive() {
					t.Error("not shown as working:", w.toggleLabel.Text())
				}
			}},
			{"shows running with a device", func() bool { return !w.busy && !w.settle && w.status.Active && w.rows[phoneMAC] != nil }, func() {
				r := w.rows[phoneMAC]
				if !strings.Contains(f.stdin, `"password":"s3cret-pass"`) || f.ran("s3cret") {
					t.Error("password path:", f.stdin)
				}
				if w.toggleLabel.Text() != "Dayandır" || !w.toggle.HasCSSClass("stop") || w.count.Text() != "1/8" || r.name.Text() != phoneMAC ||
					r.state.Text() != "Qoşulu" || r.down.Text() != "5.0 MB" || w.up.Text() != "2.0 KB" ||
					w.down.Text() != "5.0 MB" || w.ssid.Sensitive() || w.password.Sensitive() || w.share.Sensitive() {
					t.Error(w.toggleLabel.Text(), w.count.Text(), r.name.Text(), r.state.Text(), r.down.Text(), w.up.Text(), w.down.Text())
				}
				if r.ip.Text() != "192.168.12.34" || r.address.Text() != phoneMAC || r.avatar.Text() != "86" ||
					!w.slots[0].HasCSSClass("on") || w.slots[1].HasCSSClass("on") {
					t.Error("row:", r.address.Text(), r.avatar.Text())
				}
				if w.heroTitle.Text() != "Hotspot aktivdir" || !w.hero.HasCSSClass("on") || w.subtitle.Text() != "Aktiv · Test" ||
					w.planBox.Visible() || w.chips[0].Text() != "İnternet paylaşılır" || w.chips[1].Text() != "hcap0" {
					t.Error("status card:", w.heroTitle.Text(), w.subtitle.Text(), w.chips[0].Text())
				}
				r.name.StartEditing()
				r.name.SetText("Mənim telefonum")
				r.name.StopEditing(true)
			}},
			{"name is saved", func() bool { r := w.rows[phoneMAC]; return r != nil && r.shown.Custom == "Mənim telefonum" }, func() {
				if r := w.rows[phoneMAC]; r.avatar.Text() != "M" || r.name.Text() != "Mənim telefonum" {
					t.Error("renamed row:", r.avatar.Text(), r.name.Text())
				}
				w.toggle.Activate()
			}},
			{"stopping empties the device list", func() bool {
				return !w.busy && !w.settle && !w.status.Active && w.toggleLabel.Text() == "Başlat" && w.toggle.Sensitive()
			}, func() {
				if ph, ok := w.list.FirstChild().(*gtk.Box); !ok || !ph.HasCSSClass("empty") || !ph.Visible() || w.renameHint.Visible() {
					t.Error("the empty list shows no placeholder")
				}
				if len(w.rows) != 0 || w.list.RowAtIndex(0) != nil || w.count.Text() != "0/8" || w.listedBadge.Text() != "0" ||
					w.down.Text() != "0 B" || w.up.Text() != "0 B" || !strings.Contains(w.total.Text(), "Cəmi 0 B") || !w.ssid.Sensitive() {
					t.Error("devices of the stopped run still shown:", len(w.rows), w.count.Text(), w.down.Text(), w.total.Text())
				}
				// Another device joins the next run.
				f.mu.Lock()
				f.stations = "Station " + laptopMAC + " (on hcap0)\n\trx bytes:\t100\n\ttx bytes:\t3000\n\tauthorized:\tyes\n"
				f.neigh = ""
				f.mu.Unlock()
				click(w.toggle)
			}},
			{"a new run lists only its own devices", func() bool {
				return !w.busy && !w.settle && w.status.Active && w.rows[laptopMAC] != nil
			}, func() {
				if len(w.rows) != 1 || w.rows[phoneMAC] != nil || w.down.Text() != "2.9 KB" || w.up.Text() != "100 B" ||
					w.count.Text() != "1/8" || w.listedBadge.Text() != "1" {
					t.Error("earlier run still listed:", len(w.rows), w.down.Text(), w.up.Text(), w.count.Text())
				}
				// A device that leaves during the run stays listed as gone.
				f.mu.Lock()
				f.stations = ""
				f.mu.Unlock()
				w.refresh()
			}},
			{"a device that left this run stays", func() bool {
				r := w.rows[laptopMAC]
				return !w.polling && r != nil && r.state.Text() == "Ayrılıb"
			}, func() {
				if !w.rows[laptopMAC].box.HasCSSClass("gone") || w.count.Text() != "0/8" || w.down.Text() != "2.9 KB" {
					t.Error("left device:", w.count.Text(), w.down.Text())
				}
				w.toggle.Activate()
			}},
			{"stopped again", func() bool {
				return !w.busy && !w.settle && !w.status.Active && w.toggleLabel.Text() == "Başlat" && len(w.rows) == 0
			}, func() {
				f.mu.Lock()
				f.freq = "5500" // DFS channel: nothing safe is possible
				f.mu.Unlock()
				w.refresh()
			}},
			{"blocks on DFS", func() bool { return !w.toggle.Sensitive() && w.planBox.Visible() && w.planBox.HasCSSClass("warn") }, func() {
				if !strings.Contains(w.planLabel.Text(), "5500") || w.errBox.Visible() {
					t.Error("no reason shown:", w.planLabel.Text(), w.errLabel.Text())
				}
				if !strings.Contains(w.heroSub.Text(), "mümkün deyil") {
					t.Error("status card:", w.heroSub.Text())
				}
				// An error can be closed and stays closed.
				w.opError = "Sınaq xətası"
				w.showError(w.opError)
				if !w.errBox.Visible() {
					t.Error("error not shown")
				}
				click(w.errBox.LastChild().(*gtk.Button))
				if w.errBox.Visible() {
					t.Error("error not closed")
				}
				w.refresh()
			}},
			{"closed error stays closed", func() bool { return !w.polling }, func() {
				if w.errBox.Visible() {
					t.Error("closed error came back:", w.errLabel.Text())
				}
				if w.width <= 0 {
					t.Error("window width never measured")
				}
				// Layouts: phone, tablet, desktop, very wide.
				w.layout(380)
				if !w.compact || w.wide || w.colR.Visible() || !parentIs(w.toggle, w.hero) ||
					!parentIs(w.devCard, w.colL) {
					t.Error("phone layout")
				}
				if _, _, wd, _ := w.stats.QueryChild(w.tiles[0]); wd != 2 {
					t.Error("count tile should span the row on a phone:", wd)
				}
				if w.qrBody.Orientation() != gtk.OrientationVertical {
					t.Error("QR should be above its steps on a phone")
				}
				w.layout(720)
				if w.compact || w.wide || !parentIs(w.toggle, w.heroTop) {
					t.Error("tablet layout")
				}
				w.layout(1100)
				if !w.wide || !w.colR.Visible() || !parentIs(w.devCard, w.colR) ||
					!parentIs(w.qrCard, w.colR) || !parentIs(w.setCard, w.colL) || w.qrBody.Orientation() != gtk.OrientationHorizontal || w.content.MarginStart() != 20 {
					t.Error("desktop layout", w.content.MarginStart())
				}
				w.layout(1920)
				if !w.wide || w.content.MarginStart() <= 300 {
					t.Error("wide screens should get side margins:", w.content.MarginStart())
				}
			}},
		})
	})
	app.Run(nil)
	if stuck != "" {
		t.Fatalf("stuck at step %q; log calls: %v", stuck, f.calls)
	}
	if f.ran("disconnect") || f.ran("connection ") {
		t.Fatal("touched NetworkManager connections", f.calls)
	}
}

// TestScreenshots saves pictures of the window in several states and sizes
// to $HOTSPOTHC_SHOTS. It needs an X display (Xvfb) and ImageMagick.
func TestScreenshots(t *testing.T) {
	os.Setenv("GTK_THEME", "Default:dark")
	dir := os.Getenv("HOTSPOTHC_SHOTS")
	if dir == "" {
		t.Skip("set HOTSPOTHC_SHOTS to a directory")
	}
	width, height := 1100, 820
	fmt.Sscanf(os.Getenv("HOTSPOTHC_SIZE"), "%dx%d", &width, &height)
	d := t.TempDir()
	f := newFake(d)
	f.stations = ""
	for i, s := range []struct {
		mac    string
		rx, tx int
	}{{phoneMAC, 18_400_000, 734_003_200}, {"3c:22:fb:10:aa:01", 2_100_000, 96_500_000}, {"d2:5e:91:4c:07:bb", 640_000, 12_800_000}} {
		f.stations += fmt.Sprintf("Station %s (on hcap0)\n\trx bytes:\t%d\n\ttx bytes:\t%d\n\tconnected time:\t%d seconds\n\tauthorized:\tyes\n", s.mac, s.rx, s.tx, 100+i)
	}
	f.neigh = "192.168.12.34 lladdr " + phoneMAC + " REACHABLE\n192.168.12.51 lladdr 3c:22:fb:10:aa:01 REACHABLE\n192.168.12.77 lladdr d2:5e:91:4c:07:bb STALE\n"
	mgr := f.manager(d)
	os.WriteFile(filepath.Join(d, "leases"), []byte("0 3c:22:fb:10:aa:01 192.168.12.51 Nurlan-Laptop *\n"), 0o644)
	old := &devices.Ledger{Session: "old", Devices: map[string]*devices.Entry{
		"a4:83:e7:5c:19:2f": {Up: 3_400_000, Down: 210_000_000, IP: "192.168.12.20", Hostname: "iPad"}}}
	data, _ := json.Marshal(old)
	os.WriteFile(f.apStats, data, 0o644)
	mgr.Rename(phoneMAC, "Nurlanın telefonu")

	shot := func(name string) {
		path := filepath.Join(dir, fmt.Sprintf("%s-%dx%d.png", name, width, height))
		if out, err := exec.Command("import", "-window", "root", "-crop", fmt.Sprintf("%dx%d+0+0", width, height), path).CombinedOutput(); err != nil {
			t.Error(string(out), err)
		}
	}
	app := gtk.NewApplication(appID+".shots", gio.ApplicationNonUnique)
	var w *window
	stuck := "never activated"
	app.ConnectActivate(func() {
		w = build(app, mgr)
		w.win.SetDefaultSize(width, height)
		w.win.Present()
		w.ssid.SetText("NV Studio")
		w.password.SetText("kq7m2xv9tp4wz3hd")
		settle := func() func() bool {
			n := 0
			return func() bool { n++; return n > 8 } // let a few frames draw
		}
		drive(app, &w, &stuck, []step{
			{"idle", func() bool { return w.checked && w.toggle.Sensitive() }, func() {}},
			{"idle drawn", settle(), func() { shot("1-idle"); w.toggle.Activate() }},
			{"running", func() bool { return !w.busy && !w.settle && w.status.Active && len(w.rows) == 3 }, func() {
				if w.rows["a4:83:e7:5c:19:2f"] != nil {
					t.Error("a device of an earlier run is listed")
				}
			}},
			{"running drawn", settle(), func() { shot("2-running") }},
			{"invalid", func() bool { return true }, func() {
				w.toggle.Activate()
			}},
			{"stopped", func() bool { return !w.busy && !w.settle && !w.status.Active && w.checked }, func() {
				w.password.SetText("qısa")
				f.mu.Lock()
				f.freq = "5500"
				f.mu.Unlock()
				w.opError = "hostapd yayıma başlamadı: Device or resource busy"
				w.refresh()
			}},
			{"blocked", func() bool { return w.planBox.HasCSSClass("warn") }, func() {}},
			{"blocked drawn", settle(), func() { shot("3-blocked") }},
		})
	})
	app.Run(nil)
	if stuck != "" {
		t.Fatalf("stuck at %q", stuck)
	}
}
