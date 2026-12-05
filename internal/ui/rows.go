package ui

import (
	"hash/fnv"
	"strings"
	"unicode"

	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/diamondburned/gotk4/pkg/pango"

	"hotspothc/internal/devices"
	"hotspothc/internal/hotspot"
)

// row is one device. Rows are kept per MAC and updated in place, so a name
// being typed isn't destroyed by a refresh.
type row struct {
	box                   *gtk.ListBoxRow
	avatar                *gtk.Label
	name                  *gtk.EditableLabel
	state, address, usage *gtk.Label // usage: "IP · ↓ … ↑ …"
	ip, down, up          *gtk.Label
	shown                 hotspot.Device
}

// initials is what the round badge of a device shows: the first letter of a
// real name, otherwise the last byte of its MAC.
func initials(d hotspot.Device) string {
	if d.Name != "" && d.Name != d.MAC {
		for _, r := range d.Name {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				return strings.ToUpper(string(r))
			}
		}
	}
	if i := strings.LastIndex(d.MAC, ":"); i >= 0 && i+1 < len(d.MAC) {
		return strings.ToUpper(d.MAC[i+1:])
	}
	return "?"
}

// avatarClass gives each MAC a stable colour.
func avatarClass(mac string) string {
	h := fnv.New32a()
	h.Write([]byte(mac))
	return []string{"av0", "av1", "av2", "av3", "av4", "av5"}[h.Sum32()%6]
}

func (w *window) newRow(mac string) *row {
	r := &row{box: gtk.NewListBoxRow(), name: gtk.NewEditableLabel(""),
		state: gtk.NewLabel(""), address: label("", "addr", "mono"), usage: label("", "usage")}
	r.box.SetActivatable(false)
	r.box.SetFocusable(false)

	r.avatar = gtk.NewLabel("")
	r.avatar.AddCSSClass("avatar")
	r.avatar.AddCSSClass(avatarClass(mac))
	r.avatar.SetVAlign(gtk.AlignStart)

	r.name.SetHExpand(true)
	r.name.SetTooltipText("Adı dəyişmək üçün klikləyin, Enter ilə saxlayın. Boş buraxsanız standart ad qayıdır.")
	r.name.NotifyProperty("editing", func() {
		if r.name.Editing() {
			return
		}
		typed := devices.Clean(r.name.Text())
		if typed == r.shown.Name {
			return
		}
		if typed == r.shown.MAC {
			typed = ""
		}
		if err := w.mgr.Rename(mac, typed); err != nil {
			w.opError = "Ad saxlanmadı: " + err.Error()
			w.showError(w.opError)
		} else {
			w.toastf("Ad saxlanıldı")
		}
		w.refresh()
	})
	r.state.AddCSSClass("pill")
	r.state.SetVAlign(gtk.AlignCenter)
	r.address.SetEllipsize(pango.EllipsizeEnd)
	r.address.SetWrap(false)
	r.address.SetSelectable(true)
	r.ip, r.down, r.up = label("", "usage"), label("", "usage"), label("", "usage")
	for _, l := range []*gtk.Label{r.ip, r.down, r.up} {
		l.SetWrap(false)
	}
	r.ip.SetSelectable(true)
	r.ip.SetEllipsize(pango.EllipsizeEnd)
	stats := hbox(6, "usage")
	appendAll(stats, r.ip, icon(ic("arrow-down"), 12), r.down, icon(ic("arrow-up"), 12), r.up)
	r.ip.SetMarginEnd(6)
	r.up.SetHExpand(true)

	top := hbox(8)
	appendAll(top, r.name, r.state)
	text := vbox(3)
	text.SetHExpand(true)
	appendAll(text, top, r.address, stats)
	box := hbox(12, "device")
	appendAll(box, r.avatar, text)
	r.box.SetChild(box)
	return r
}

func (r *row) update(d hotspot.Device) {
	r.shown = d
	if !r.name.Editing() && r.name.Text() != d.Name {
		r.name.SetText(d.Name)
	}
	r.avatar.SetText(initials(d))
	if d.Connected {
		r.state.SetText("Qoşulu")
		setClass(r.state, "on", "on", "off")
		r.box.RemoveCSSClass("gone")
	} else {
		r.state.SetText("Ayrılıb")
		setClass(r.state, "off", "on", "off")
		r.box.AddCSSClass("gone")
	}
	ip := d.IP
	if ip == "" {
		ip = "IP məlum deyil"
	}
	r.address.SetText(d.MAC)
	r.ip.SetText(ip)
	r.down.SetText(size(d.Down))
	r.up.SetText(size(d.Up))
	r.usage.SetText(ip + " · ↓ " + size(d.Down) + " ↑ " + size(d.Up))
}
