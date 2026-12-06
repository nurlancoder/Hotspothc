// Package ui is the GTK4 window. Backend calls run in goroutines; widgets are
// touched only on the GTK main loop.
package ui

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/diamondburned/gotk4/pkg/pango"

	"hotspothc/internal/devices"
	"hotspothc/internal/hotspot"
	"hotspothc/internal/settings"
)

const appID = "io.github.hotspothc"

// bands are the choices of the band menu, in menu order.
var bands = []struct{ value, label string }{
	{"auto", "Avtomatik"},
	{"bg", "2.4 GHz"},
	{"a", "5 GHz"},
}

type window struct {
	win   *gtk.ApplicationWindow
	mgr   *hotspot.Manager
	path  string
	prefs settings.Settings

	status  hotspot.Status
	plan    hotspot.Plan
	blocked error // why Start would refuse, from the last poll
	checked bool  // at least one poll has finished
	busy    bool
	settle  bool   // an operation finished; shown as running until the next poll
	working string // what the running operation is doing
	polling bool
	again   bool // a setting changed while polling: poll once more

	// header
	subtitle *gtk.Label

	// status card
	hero               *gtk.Box
	heroTop            *gtk.Box
	heroIcon           *gtk.Image
	heroTitle, heroSub *gtk.Label
	chips              [3]*gtk.Label
	chipSlots          [3]*gtk.FlowBoxChild
	toggle             *gtk.Button
	toggleLabel        *gtk.Label
	spinner            *gtk.Spinner

	// messages
	errBox    *gtk.Box
	errLabel  *gtk.Label
	planBox   *gtk.Box
	planIcon  *gtk.Image
	planLabel *gtk.Label
	opError   string // from the last Start/Stop; kept until the next one
	dismissed string // a message the user closed

	// statistics
	stats       *gtk.Grid
	tiles       [3]*gtk.Box
	count       *gtk.Label
	meter       *gtk.Box
	slots       [devices.MaxClients]*gtk.Box
	down, up    *gtk.Label
	total       *gtk.Label
	listedBadge *gtk.Label

	// settings
	ssid     *gtk.Entry
	password *gtk.PasswordEntry
	hint     *gtk.Label
	generate *gtk.Button
	copyPass *gtk.Button
	share    *gtk.Switch
	hidden   *gtk.Switch
	remember *gtk.Switch
	band     *gtk.DropDown
	loading  bool // settings are being put into the widgets

	// QR code
	qrCode  *gtk.Image
	qrFrame *gtk.Box
	qrEmpty *gtk.Box
	qrShown string
	qrSSID  *gtk.Label
	qrBody  *gtk.Box

	// devices
	list       *gtk.ListBox
	rows       map[string]*row
	shown      []*gtk.ListBoxRow // in the list, in order
	renameHint *gtk.Label
	order      string

	// layout
	content          *gtk.Box
	colL, colR       *gtk.Box
	top, statsCard   *gtk.Box
	devCard, setCard *gtk.Box
	qrCard           *gtk.Box
	width            int
	wide, compact    bool
	below            bool // the Start button is under the status text
	laidOut          bool

	toast      *gtk.Revealer
	toastLabel *gtk.Label
	toastGen   int
}

// Run starts the application. It is always dark: GTK_THEME overrides the
// desktop's theme, and our CSS outranks the user's gtk.css.
func Run() int {
	os.Setenv("GTK_THEME", "Default:dark")
	app := gtk.NewApplication(appID, gio.ApplicationFlagsNone)
	var w *window
	app.ConnectActivate(func() {
		if w == nil {
			w = build(app, hotspot.New(nil))
		}
		w.win.Present()
	})
	return app.Run(nil)
}

// ---------------------------------------------------------------- helpers

func label(text string, classes ...string) *gtk.Label {
	l := gtk.NewLabel(text)
	l.SetWrap(true)
	l.SetXAlign(0)
	for _, c := range classes {
		l.AddCSSClass(c)
	}
	return l
}

func vbox(spacing int, classes ...string) *gtk.Box {
	b := gtk.NewBox(gtk.OrientationVertical, spacing)
	for _, c := range classes {
		b.AddCSSClass(c)
	}
	return b
}

func hbox(spacing int, classes ...string) *gtk.Box {
	b := gtk.NewBox(gtk.OrientationHorizontal, spacing)
	for _, c := range classes {
		b.AddCSSClass(c)
	}
	return b
}

func icon(name string, size int, classes ...string) *gtk.Image {
	i := gtk.NewImageFromIconName(name)
	i.SetPixelSize(size)
	for _, c := range classes {
		i.AddCSSClass(c)
	}
	return i
}

// iconTile is an icon centred in a styled square.
func iconTile(name string, px int, classes ...string) *gtk.Box {
	b := hbox(0, classes...)
	b.SetHAlign(gtk.AlignCenter)
	b.SetVAlign(gtk.AlignCenter)
	// Centred without expanding: expansion would spread to every parent.
	b.SetHomogeneous(true)
	i := icon(name, px)
	i.SetHAlign(gtk.AlignCenter)
	i.SetVAlign(gtk.AlignCenter)
	b.Append(i)
	return b
}

func appendAll(b *gtk.Box, children ...gtk.Widgetter) {
	for _, c := range children {
		b.Append(c)
	}
}

// setClass makes exactly one of the given classes present (or none for "").
func setClass(w interface {
	AddCSSClass(string)
	RemoveCSSClass(string)
}, want string, all ...string) {
	for _, c := range all {
		if c != want {
			w.RemoveCSSClass(c)
		}
	}
	if want != "" {
		w.AddCSSClass(want)
	}
}

// cardHeader is the icon, title and optional caption at the top of a card.
func cardHeader(iconName, title string, end gtk.Widgetter) (*gtk.Box, *gtk.Label) {
	head := hbox(10)
	head.Append(iconTile(iconName, 16, "section-icon"))
	t := label(title, "card-title")
	t.SetHExpand(true)
	head.Append(t)
	if end != nil {
		head.Append(end)
	}
	return head, t
}

// ---------------------------------------------------------------- build

func build(app *gtk.Application, mgr *hotspot.Manager) *window {
	w := &window{win: gtk.NewApplicationWindow(app), mgr: mgr, rows: map[string]*row{}}

	provider := gtk.NewCSSProvider()
	provider.LoadFromString(css)
	gtk.StyleContextAddProviderForDisplay(gdk.DisplayGetDefault(), provider, gtk.STYLE_PROVIDER_PRIORITY_USER+1)
	if err := installIcons(gdk.DisplayGetDefault()); err != nil {
		fmt.Fprintln(os.Stderr, "hotspothc: icons:", err)
	}

	var loadErr error
	w.path, loadErr = settings.Path()
	w.prefs = settings.Defaults()
	if loadErr == nil {
		w.prefs, loadErr = settings.LoadOrImport(w.path)
	}

	w.win.SetTitle("Hotspothc")
	w.win.SetDefaultSize(1000, 740)
	w.win.SetSizeRequest(340, 480)
	w.win.SetTitlebar(w.buildHeader())

	w.top = w.buildStatus()
	w.statsCard = w.buildStats()
	w.devCard = w.buildDevices()
	w.setCard = w.buildSettings()
	w.qrCard = w.buildQR()

	w.colL, w.colR = vbox(16), vbox(16)
	w.colL.SetHExpand(true)
	w.colR.SetHExpand(true)
	w.content = hbox(16)
	w.content.SetMarginTop(18)
	w.content.SetMarginBottom(24)
	appendAll(w.content, w.colL, w.colR)

	scroll := gtk.NewScrolledWindow()
	// External: the content never forces the window wider; the layout is
	// switched to one column before it would need to.
	scroll.SetPolicy(gtk.PolicyExternal, gtk.PolicyAutomatic)
	scroll.SetChild(w.content)
	scroll.SetVExpand(true)

	// The sensor reports the window's real width, independent of the content.
	sensor := gtk.NewDrawingArea()
	sensor.SetCanTarget(false)
	sensor.SetHExpand(true)
	sensor.SetVAlign(gtk.AlignStart)
	sensor.SetSizeRequest(-1, 1)
	sensor.ConnectResize(func(width, _ int) {
		glib.IdleAdd(func() { w.layout(width) })
	})

	w.toastLabel = label("", "toast")
	w.toast = gtk.NewRevealer()
	w.toast.SetTransitionType(gtk.RevealerTransitionTypeSlideUp)
	w.toast.SetHAlign(gtk.AlignCenter)
	w.toast.SetVAlign(gtk.AlignEnd)
	w.toast.SetCanTarget(false)
	w.toast.SetChild(w.toastLabel)

	overlay := gtk.NewOverlay()
	overlay.SetChild(scroll)
	overlay.AddOverlay(sensor)
	overlay.AddOverlay(w.toast)
	w.win.SetChild(overlay)

	w.layout(1000)
	w.loadPrefs()

	w.win.ConnectCloseRequest(func() bool {
		if w.busy {
			w.showError("Əməliyyat bitənə qədər gözləyin.")
			return true
		}
		w.save()
		return false
	})

	if loadErr != nil {
		w.opError = "Parametrlər oxunmadı: " + loadErr.Error()
	}
	w.render()
	w.refresh()
	glib.TimeoutSecondsAdd(3, func() bool {
		w.refresh()
		return true
	})
	return w
}

func (w *window) buildHeader() *gtk.HeaderBar {
	bar := gtk.NewHeaderBar()
	logo := iconTile(ic("hotspot"), 17, "app-logo")
	titles := vbox(0)
	titles.SetVAlign(gtk.AlignCenter)
	titles.Append(label("Hotspothc", "app-title"))
	w.subtitle = label("Yoxlanılır…", "app-subtitle")
	w.subtitle.SetWrap(false)
	titles.Append(w.subtitle)
	title := hbox(10)
	appendAll(title, logo, titles)
	bar.SetTitleWidget(title)

	reload := gtk.NewButtonFromIconName(ic("refresh"))
	reload.SetTooltipText("Vəziyyəti yenilə")
	reload.ConnectClicked(w.refresh)
	bar.PackStart(reload)
	return bar
}

func (w *window) buildStatus() *gtk.Box {
	w.heroIcon = icon(ic("hotspot"), 32)
	badge := hbox(0, "hero-badge")
	badge.SetVAlign(gtk.AlignStart)
	badge.SetHomogeneous(true)
	w.heroIcon.SetHAlign(gtk.AlignCenter)
	w.heroIcon.SetVAlign(gtk.AlignCenter)
	badge.Append(w.heroIcon)

	w.heroTitle = label("Yoxlanılır…", "hero-title")
	w.heroSub = label("", "hero-sub")
	// A flow box: the chips wrap instead of making the card wider.
	chips := gtk.NewFlowBox()
	chips.SetSelectionMode(gtk.SelectionNone)
	chips.SetColumnSpacing(6)
	chips.SetRowSpacing(6)
	chips.SetMaxChildrenPerLine(uint(len(w.chips)))
	chips.SetHomogeneous(false)
	chips.SetCanTarget(false)
	chips.SetHAlign(gtk.AlignStart) // natural width: chips stay packed to the left
	chips.SetFocusable(false)
	for i := range w.chips {
		w.chips[i] = gtk.NewLabel("")
		w.chips[i].AddCSSClass("chip")
		w.chips[i].SetHAlign(gtk.AlignStart)
		w.chipSlots[i] = gtk.NewFlowBoxChild()
		w.chipSlots[i].SetChild(w.chips[i])
		w.chipSlots[i].SetFocusable(false)
		w.chipSlots[i].SetVisible(false)
		chips.Append(w.chipSlots[i])
	}
	text := vbox(6)
	text.SetHExpand(true)
	text.SetVAlign(gtk.AlignCenter)
	appendAll(text, w.heroTitle, w.heroSub, chips)

	w.spinner = gtk.NewSpinner()
	w.spinner.SetVisible(false)
	w.toggleLabel = gtk.NewLabel("Başlat")
	inner := hbox(8)
	inner.SetHAlign(gtk.AlignCenter)
	appendAll(inner, w.spinner, w.toggleLabel)
	w.toggle = gtk.NewButton()
	w.toggle.SetChild(inner)
	w.toggle.AddCSSClass("power")
	w.toggle.AddCSSClass("start")
	w.toggle.SetVAlign(gtk.AlignCenter)
	w.toggle.SetSensitive(false)
	w.toggle.ConnectClicked(w.onToggle)

	w.heroTop = hbox(16)
	appendAll(w.heroTop, badge, text)
	w.hero = vbox(16, "hero")
	w.hero.Append(w.heroTop)

	// Messages sit right under the status they explain.
	w.errLabel = label("")
	w.errLabel.SetSelectable(true)
	w.errLabel.SetHExpand(true)
	closeErr := gtk.NewButtonFromIconName(ic("close"))
	closeErr.AddCSSClass("flat")
	closeErr.AddCSSClass("small")
	closeErr.SetVAlign(gtk.AlignStart)
	closeErr.SetTooltipText("Bağla")
	closeErr.ConnectClicked(func() {
		w.dismissed = w.errLabel.Text()
		w.opError = ""
		w.errBox.SetVisible(false)
	})
	w.errBox = hbox(10, "banner", "error")
	errIcon := icon(ic("error"), 18)
	errIcon.SetVAlign(gtk.AlignStart)
	appendAll(w.errBox, errIcon, w.errLabel, closeErr)
	w.errBox.SetVisible(false)

	w.planIcon = icon(ic("check"), 18)
	w.planIcon.SetVAlign(gtk.AlignStart)
	w.planLabel = label("")
	w.planLabel.SetSelectable(true)
	w.planLabel.SetHExpand(true)
	w.planBox = hbox(10, "banner", "ok")
	appendAll(w.planBox, w.planIcon, w.planLabel)
	w.planBox.SetVisible(false)

	top := vbox(12)
	appendAll(top, w.hero, w.errBox, w.planBox)
	return top
}

func (w *window) tile(iconName, caption string, value *gtk.Label, extra gtk.Widgetter, class string) *gtk.Box {
	t := vbox(6, "tile", class)
	t.SetHExpand(true)
	head := hbox(6)
	cap := label(caption, "tile-label")
	cap.SetWrap(false)
	cap.SetEllipsize(pango.EllipsizeEnd)
	cap.SetHExpand(true)
	appendAll(head, icon(iconName, 15, "tile-icon"), cap)
	value.AddCSSClass("tile-value")
	value.SetWrap(false)
	value.SetEllipsize(pango.EllipsizeEnd)
	appendAll(t, head, value)
	if extra != nil {
		t.Append(extra)
	}
	return t
}

func (w *window) buildStats() *gtk.Box {
	w.count = gtk.NewLabel(fmt.Sprintf("0/%d", devices.MaxClients))
	w.count.SetXAlign(0)
	// One segment per allowed device.
	w.meter = hbox(4, "slots")
	w.meter.SetHomogeneous(true)
	w.meter.SetMarginTop(6)
	w.meter.SetVAlign(gtk.AlignStart)
	for i := range w.slots {
		w.slots[i] = hbox(0, "slot")
		w.meter.Append(w.slots[i])
	}
	w.down = gtk.NewLabel(size(0))
	w.down.SetXAlign(0)
	w.up = gtk.NewLabel(size(0))
	w.up.SetXAlign(0)
	w.tiles = [3]*gtk.Box{
		w.tile(ic("users"), "QOŞULU", w.count, w.meter, "count"),
		w.tile(ic("arrow-down"), "YÜKLƏNƏN", w.down, nil, "down"),
		w.tile(ic("arrow-up"), "GÖNDƏRİLƏN", w.up, nil, "up"),
	}
	w.down.SetTooltipText("Hotspot-dan cihazlara ötürülən məlumat (kernel sayğacları)")
	w.up.SetTooltipText("Cihazlardan hotspot-a ötürülən məlumat (kernel sayğacları)")
	w.stats = gtk.NewGrid()
	w.stats.SetColumnSpacing(12)
	w.stats.SetRowSpacing(12)
	w.stats.SetColumnHomogeneous(true)
	box := vbox(0)
	box.Append(w.stats)
	return box
}

func (w *window) buildDevices() *gtk.Box {
	w.listedBadge = gtk.NewLabel("0")
	w.listedBadge.AddCSSClass("count-badge")
	w.listedBadge.SetVAlign(gtk.AlignCenter)
	head, _ := cardHeader(ic("device"), "Cihazlar", w.listedBadge)
	w.total = label(usage(0, 0), "card-caption")

	empty := vbox(6, "empty")
	empty.SetHAlign(gtk.AlignCenter)
	ei := icon(ic("device"), 44, "empty-icon")
	et := label("Hələ cihaz qoşulmayıb", "empty-title")
	es := label("Hotspot-u başladın və telefonla QR kodu skan edin.", "empty-sub")
	for _, l := range []*gtk.Label{et, es} {
		l.SetXAlign(0.5)
		l.SetJustify(gtk.JustifyCenter)
	}
	appendAll(empty, ei, et, es)

	w.list = gtk.NewListBox()
	w.list.AddCSSClass("devices")
	w.list.SetSelectionMode(gtk.SelectionNone)
	w.list.SetPlaceholder(empty)

	w.renameHint = label("Adı dəyişmək üçün cihazın adına klikləyin, yazın və Enter basın.", "card-caption")
	w.renameHint.SetVisible(false)

	card := vbox(12, "card")
	appendAll(card, head, w.total, w.list, w.renameHint)
	return card
}

func (w *window) option(iconName, title, sub string, control gtk.Widgetter) *gtk.Box {
	row := hbox(12, "option")
	tile := iconTile(iconName, 17, "option-icon")
	tile.SetVAlign(gtk.AlignCenter)
	row.Append(tile)
	text := vbox(2)
	text.SetHExpand(true)
	appendAll(text, label(title, "option-title"), label(sub, "option-sub"))
	row.Append(text)
	if c, ok := control.(interface{ SetVAlign(gtk.Align) }); ok {
		c.SetVAlign(gtk.AlignCenter)
	}
	row.Append(control)
	return row
}

func (w *window) buildSettings() *gtk.Box {
	head, _ := cardHeader(ic("sliders"), "Şəbəkə parametrləri", nil)

	w.ssid = gtk.NewEntry()
	w.ssid.SetPlaceholderText("Şəbəkə adı")
	w.ssid.SetHExpand(true)
	w.password = gtk.NewPasswordEntry()
	w.password.SetShowPeekIcon(true)
	w.password.SetHExpand(true)
	w.password.SetObjectProperty("placeholder-text", "8–63 simvol")

	w.generate = gtk.NewButtonFromIconName(ic("sparkle"))
	w.generate.AddCSSClass("icon")
	w.generate.SetTooltipText("Yeni təsadüfi parol yarat")
	w.generate.ConnectClicked(func() {
		w.password.SetText(newPassword())
		w.toastf("Yeni parol yaradıldı")
	})
	w.copyPass = gtk.NewButtonFromIconName(ic("copy"))
	w.copyPass.AddCSSClass("icon")
	w.copyPass.SetTooltipText("Parolu kopyala")
	w.copyPass.ConnectClicked(func() {
		w.win.Clipboard().SetText(w.password.Text())
		w.toastf("Parol kopyalandı")
	})
	passRow := hbox(8)
	appendAll(passRow, w.password, w.generate, w.copyPass)

	w.hint = label("", "hint")
	w.hint.SetVisible(false)

	w.share = gtk.NewSwitch()
	w.hidden = gtk.NewSwitch()
	w.remember = gtk.NewSwitch()
	names := make([]string, len(bands))
	for i, b := range bands {
		names[i] = b.label
	}
	w.band = gtk.NewDropDownFromStrings(names)

	for _, s := range []*gtk.Switch{w.share, w.hidden, w.remember} {
		s.NotifyProperty("active", w.onOption)
	}
	w.band.NotifyProperty("selected", w.onOption)

	w.ssid.ConnectChanged(w.onFields)
	w.password.ConnectChanged(w.onFields)
	// Enter in either field is the Start button.
	start := func() {
		if w.toggle.Sensitive() && !w.status.Active && !w.status.Stale {
			w.onToggle()
		}
	}
	w.ssid.ConnectActivate(start)
	w.password.ConnectActivate(start)

	options := vbox(0)
	for i, o := range []*gtk.Box{
		w.option(ic("globe"), "İnterneti paylaş", "Qoşulan cihazlar bu kompüterin internetindən istifadə etsin. Söndürsəniz, yalnız lokal şəbəkə olur.", w.share),
		w.option(ic("eye-off"), "Gizli şəbəkə", "Şəbəkə adı yayımlanmır; QR kod və ya əl ilə qoşulmaq olar.", w.hidden),
		w.option(ic("antenna"), "Diapazon", "Wi-Fi ilə yanaşı rejimdə həmişə Wi-Fi-ın öz kanalı istifadə olunur.", w.band),
		w.option(ic("lock"), "Parolu yadda saxla", "Yalnız sizin oxuya biləcəyiniz faylda (~/.config/hotspothc) saxlanılır.", w.remember),
	} {
		if i > 0 {
			o.AddCSSClass("divided")
		}
		options.Append(o)
	}

	ssidLabel := label("Şəbəkə adı (SSID)", "field-label")
	passLabel := label("Parol", "field-label")
	passLabel.SetMarginTop(4)

	card := vbox(8, "card")
	head.SetMarginBottom(6)
	appendAll(card, head, ssidLabel, w.ssid, passLabel, passRow, w.hint, options)
	options.SetMarginTop(10)
	return card
}

func (w *window) buildQR() *gtk.Box {
	head, _ := cardHeader(ic("qr"), "Telefonla qoşulun", nil)

	w.qrCode = gtk.NewImage()
	w.qrFrame = hbox(0, "qr-frame")
	w.qrFrame.SetHAlign(gtk.AlignCenter)
	w.qrFrame.SetVAlign(gtk.AlignStart)
	w.qrFrame.Append(w.qrCode)

	w.qrEmpty = vbox(10, "qr-empty")
	w.qrEmpty.SetHAlign(gtk.AlignCenter)
	w.qrEmpty.SetVAlign(gtk.AlignStart)
	ei := icon(ic("qr"), 36)
	ei.SetMarginTop(58)
	el := label("Düzgün ad və parol\ndaxil edin", "card-caption")
	el.SetXAlign(0.5)
	el.SetJustify(gtk.JustifyCenter)
	appendAll(w.qrEmpty, ei, el)
	w.qrEmpty.SetVisible(false)

	// What the code is for, in three steps.
	w.qrSSID = label("", "qr-ssid")
	w.qrSSID.SetWrap(true)
	steps := vbox(10)
	steps.Append(w.qrSSID)
	for i, text := range []string{
		"Telefonda kameranı açın.",
		"Kameranı bu QR koda tutun.",
		"Çıxan bildirişdə «Qoşul» seçin.",
	} {
		n := gtk.NewLabel(fmt.Sprint(i + 1))
		n.AddCSSClass("step-num")
		n.SetVAlign(gtk.AlignStart)
		t := label(text, "step-text")
		t.SetHExpand(true)
		row := hbox(10)
		appendAll(row, n, t)
		steps.Append(row)
	}
	secret := hbox(8, "secret")
	si := icon(ic("warning"), 15)
	si.SetVAlign(gtk.AlignStart)
	st := label("QR kodda parol var. Ekranı başqalarına göstərərkən diqqətli olun.")
	st.SetHExpand(true)
	appendAll(secret, si, st)
	steps.Append(secret)
	steps.SetHExpand(true)
	steps.SetVAlign(gtk.AlignCenter)

	codes := vbox(0)
	appendAll(codes, w.qrFrame, w.qrEmpty)
	w.qrBody = hbox(20)
	appendAll(w.qrBody, codes, steps)

	card := vbox(14, "card")
	appendAll(card, head, w.qrBody)
	return card
}

// ---------------------------------------------------------------- layout

const (
	wideFrom    = 900  // two columns from this window width
	compactUpTo = 560  // below this: stacked tiles, button under the status
	maxContent  = 1240 // wider windows get side margins instead
)

// layout arranges the cards for a window width. It only moves widgets when the
// arrangement changes; otherwise it adjusts the side margins.
func (w *window) layout(width int) {
	if width <= 0 {
		return
	}
	w.width = width
	wide, compact := width >= wideFrom, width < compactUpTo

	pad := 20
	if compact {
		pad = 12
	}
	if extra := (width - 2*pad - maxContent) / 2; extra > 0 {
		pad += extra
	}
	w.content.SetMarginStart(pad)
	w.content.SetMarginEnd(pad)

	// The status card's button goes under the text when the card is narrow.
	heroWidth := width - 2*pad
	if wide {
		heroWidth = (heroWidth - 16) / 2
	}
	w.placeButton(heroWidth < 500)

	if w.laidOut && wide == w.wide && compact == w.compact {
		return
	}
	w.wide, w.compact, w.laidOut = wide, compact, true

	for _, card := range []*gtk.Box{w.top, w.statsCard, w.devCard, w.setCard, w.qrCard} {
		detach(card)
	}
	if wide {
		w.content.SetHomogeneous(true)
		appendAll(w.colL, w.top, w.setCard)
		appendAll(w.colR, w.statsCard, w.devCard, w.qrCard)
		w.colR.SetVisible(true)
	} else {
		w.content.SetHomogeneous(false)
		appendAll(w.colL, w.top, w.statsCard, w.devCard, w.setCard, w.qrCard)
		w.colR.SetVisible(false)
	}

	// QR code beside its steps, or above them on a phone.
	if compact {
		w.qrBody.SetOrientation(gtk.OrientationVertical)
	} else {
		w.qrBody.SetOrientation(gtk.OrientationHorizontal)
	}

	// Tiles: one row, or the device count above the two traffic tiles.
	for _, t := range w.tiles {
		detach(t)
	}
	if compact {
		w.stats.Attach(w.tiles[0], 0, 0, 2, 1)
		w.stats.Attach(w.tiles[1], 0, 1, 1, 1)
		w.stats.Attach(w.tiles[2], 1, 1, 1, 1)
	} else {
		for i, t := range w.tiles {
			w.stats.Attach(t, i, 0, 1, 1)
		}
	}
}

func (w *window) placeButton(below bool) {
	if w.toggle.Parent() != nil && below == w.below {
		return
	}
	w.below = below
	detach(w.toggle)
	if below {
		w.toggle.SetHAlign(gtk.AlignFill)
		w.hero.Append(w.toggle)
	} else {
		w.toggle.SetHAlign(gtk.AlignEnd)
		w.heroTop.Append(w.toggle)
	}
}

// detach removes a widget from its container, if it has one.
func detach(child gtk.Widgetter) {
	switch p := gtk.BaseWidget(child).Parent().(type) {
	case nil:
	case *gtk.Box:
		p.Remove(child)
	case *gtk.Grid:
		p.Remove(child)
	default:
		gtk.BaseWidget(child).Unparent()
	}
}

// ---------------------------------------------------------------- settings

func (w *window) loadPrefs() {
	w.loading = true
	defer func() { w.loading = false }()
	w.ssid.SetText(w.prefs.SSID)
	w.password.SetText(w.prefs.Password)
	w.share.SetActive(w.prefs.Share)
	w.hidden.SetActive(w.prefs.Hidden)
	w.remember.SetActive(w.prefs.RememberPassword)
	w.band.SetSelected(0)
	for i, b := range bands {
		if b.value == w.prefs.Band {
			w.band.SetSelected(uint(i))
		}
	}
	w.onFields()
}

func newPassword() string {
	// 16 characters of base32: about 80 bits, easy to type on a phone.
	return strings.ToLower(rand.Text()[:16])
}

// config is what Start uses. The interface is always chosen automatically.
func (w *window) config() hotspot.Config {
	band := "auto"
	if i := int(w.band.Selected()); i >= 0 && i < len(bands) {
		band = bands[i].value
	}
	return hotspot.Config{SSID: w.ssid.Text(), Password: w.password.Text(), Band: band,
		Share: w.share.Active(), Hidden: w.hidden.Active()}
}

func (w *window) save() {
	if w.path == "" {
		return
	}
	w.prefs = settings.Settings{Config: w.config(), RememberPassword: w.remember.Active()}
	if err := settings.Save(w.path, w.prefs); err != nil {
		w.opError = "Parametrlər saxlanmadı: " + err.Error()
		w.showError(w.opError)
	}
}

// onFields runs when the name or password is edited.
func (w *window) onFields() {
	err := w.config().Validate()
	text := ""
	if err != nil {
		text = err.Error()
	}
	w.hint.SetText(text)
	w.hint.SetVisible(text != "" && (w.ssid.Text() != "" || w.password.Text() != ""))
	w.updateQR()
	w.updateToggle()
}

// onOption runs when a switch or the band changes: saved at once, and the
// plan is checked again because it depends on them.
func (w *window) onOption() {
	if w.loading {
		return
	}
	w.save()
	w.updateQR()
	w.again = true
	w.refresh()
}

func (w *window) updateQR() {
	cfg := w.config()
	payload := wifiPayload(cfg)
	if payload == w.qrShown {
		return
	}
	w.qrShown = payload
	image, px := qrImage(cfg)
	ok := image != nil
	if ok {
		texture, err := gdk.NewTextureFromBytes(glib.NewBytesWithGo(image))
		if err != nil {
			ok = false
		} else {
			w.qrCode.SetFromPaintable(texture)
			w.qrCode.SetPixelSize(px) // the PNG's own size: sharp, not rescaled
		}
	}
	w.qrFrame.SetVisible(ok)
	w.qrEmpty.SetVisible(!ok)
	name := cfg.SSID
	if name == "" {
		name = "—"
	}
	w.qrSSID.SetText("«" + name + "» şəbəkəsinə qoşulmaq üçün:")
}

// ---------------------------------------------------------------- status

func (w *window) showError(text string) {
	if text == w.dismissed && text != "" {
		text = ""
	}
	if text != w.dismissed {
		w.dismissed = ""
	}
	w.errLabel.SetText(text)
	w.errBox.SetVisible(text != "")
}

func (w *window) toastf(format string, args ...any) {
	w.toastLabel.SetText(fmt.Sprintf(format, args...))
	w.toast.SetRevealChild(true)
	w.toastGen++
	gen := w.toastGen
	glib.TimeoutAdd(2200, func() bool {
		if gen == w.toastGen {
			w.toast.SetRevealChild(false)
		}
		return false
	})
}

// refresh polls the system off the main loop.
func (w *window) refresh() {
	if w.busy || w.polling {
		return
	}
	w.polling, w.again = true, false
	cfg := w.config() // widgets are read on the main loop
	go func() {
		st, serr := w.mgr.Status()
		var plan hotspot.Plan
		var blocked error
		if serr == nil && !st.Active && !st.Stale {
			plan, blocked = w.mgr.Preview(cfg)
		}
		report, derr := w.mgr.Devices(st)
		glib.IdleAdd(func() {
			w.polling = false
			if w.busy {
				return
			}
			w.settle = false
			if serr == nil {
				w.status = st
			}
			w.plan, w.blocked, w.checked = plan, blocked, true
			if derr == nil {
				w.setDevices(report)
			}
			// One problem at a time, the most important first. Why Start
			// would refuse is shown in the plan panel, not here.
			text := w.opError
			for _, err := range []error{serr, derr} {
				if text == "" && err != nil {
					text = err.Error()
				}
			}
			if text == "" && !st.Active && !st.Stale {
				text = st.Reason // why it was switched off by itself
			}
			w.showError(text)
			w.render()
			if w.again {
				w.refresh()
			}
		})
	}()
}

func bandName(b string) string {
	switch b {
	case "bg":
		return "2.4 GHz"
	case "a":
		return "5 GHz"
	}
	return ""
}

func (w *window) setChips(texts ...string) {
	for i, c := range w.chips {
		text, class := "", ""
		if i < len(texts) {
			text = texts[i]
		}
		if t, ok := strings.CutPrefix(text, "+"); ok {
			text, class = t, "on"
		} else if t, ok := strings.CutPrefix(text, "!"); ok {
			text, class = t, "warn"
		}
		c.SetText(text)
		setClass(c, class, "on", "warn")
		w.chipSlots[i].SetVisible(text != "")
	}
}

// render puts the current status into the status card, header and plan panel.
func (w *window) render() {
	st := w.status
	idle := !st.Active && !st.Stale
	heroClass, iconName, sub := "", ic("hotspot"), ""
	var title, header string
	var chips []string

	busy := w.busy || w.settle
	switch {
	case busy:
		title, sub = w.working, "Administrator parolu istənilə bilər."
		header = w.working
	case st.Active:
		heroClass = "on"
		title = "Hotspot aktivdir"
		sub = fmt.Sprintf("«%s» şəbəkəsi yayımlanır.", st.State.SSID)
		header = "Aktiv · " + st.State.SSID
		share := "+İnternet paylaşılır"
		if !st.State.Share {
			share = "!Yalnız lokal şəbəkə"
		}
		mode := "Ayrı adapter"
		if st.State.Concurrent {
			mode = "Wi-Fi ilə yanaşı"
		}
		chips = []string{share, st.State.Interface, mode}
	case st.Stale:
		heroClass, iconName = "stale", ic("warning")
		title = "Hotspot yarımçıq qalıb"
		sub = "Əvvəlki hotspot-dan qalan dəyişikliklər var. «Təmizlə» ilə geri qaytarın."
		header = "Təmizləmə lazımdır"
	case !w.checked:
		title, sub, header = "Yoxlanılır…", "Wi-Fi adapterləri və bağlantılar oxunur.", "Yoxlanılır…"
	case w.blocked != nil:
		iconName = ic("hotspot-off")
		title = "Hotspot söndürülüb"
		sub = "Hazırda başlatmaq mümkün deyil — səbəb aşağıdadır."
		header = "Söndürülüb"
	default:
		title = "Hotspot söndürülüb"
		sub = "Başlatmağa hazırdır."
		header = "Söndürülüb"
		mode := "Ayrı adapter · " + w.plan.Interface
		if w.plan.Concurrent {
			mode = "Wi-Fi ilə yanaşı"
		}
		band := bandName(w.plan.Band)
		if w.plan.Channel > 0 {
			band = strings.TrimPrefix(fmt.Sprintf("%s · kanal %d", band, w.plan.Channel), " · ")
		}
		chips = []string{mode, band}
	}
	setClass(w.hero, heroClass, "on", "stale")
	w.heroIcon.SetFromIconName(iconName)
	w.heroTitle.SetText(title)
	w.heroSub.SetText(sub)
	w.heroSub.SetVisible(sub != "")
	w.setChips(chips...)
	w.subtitle.SetText(header)
	setClass(w.subtitle, map[bool]string{true: "on"}[st.Active && !busy], "on")

	// What Start will do, or why it can't.
	plan := ""
	planClass, planIcon := "ok", ic("check")
	if idle && w.checked && !busy {
		if w.blocked != nil {
			plan, planClass, planIcon = w.blocked.Error(), "warn", ic("warning")
		} else {
			// The panel has its own icon; the summary's text mark is dropped.
			plan = strings.TrimPrefix(w.plan.Summary(), "✔ ")
			if len(w.plan.Notes) > 0 {
				planClass, planIcon = "warn", ic("warning")
			}
		}
	}
	w.planLabel.SetText(plan)
	setClass(w.planBox, planClass, "ok", "warn")
	w.planIcon.SetFromIconName(planIcon)
	w.planBox.SetVisible(plan != "")

	// The button.
	text, class := "Başlat", "start"
	if st.Active {
		text, class = "Dayandır", "stop"
	} else if st.Stale {
		text, class = "Təmizlə", "clean"
	}
	if busy {
		text = w.working
	}
	setClass(w.toggle, class, "start", "stop", "clean")
	w.toggleLabel.SetText(text)
	w.spinner.SetVisible(busy)
	w.spinner.SetSpinning(busy)
	tip := ""
	if idle && w.plan.Concurrent {
		tip = "Wi-Fi bağlantınız qoşulu qalacaq"
	}
	w.toggle.SetTooltipText(tip)
	w.updateToggle()

	editable := idle && !busy
	for _, wd := range []interface{ SetSensitive(bool) }{w.ssid, w.password, w.generate, w.share, w.hidden, w.band} {
		wd.SetSensitive(editable)
	}
}

func (w *window) updateToggle() {
	st := w.status
	idle := !st.Active && !st.Stale
	ok := !w.busy && !w.settle && (!idle || (w.checked && w.blocked == nil && w.config().Validate() == nil))
	w.toggle.SetSensitive(ok)
	invalid := w.config().Validate() != nil
	for _, e := range []interface {
		AddCSSClass(string)
		RemoveCSSClass(string)
	}{w.ssid, w.password} {
		if invalid && idle {
			e.AddCSSClass("invalid")
		} else {
			e.RemoveCSSClass("invalid")
		}
	}
}

func size(n uint64) string {
	units := []string{"B", "KB", "MB", "GB", "TB"}
	v, i := float64(n), 0
	for v >= 1024 && i < len(units)-1 {
		v, i = v/1024, i+1
	}
	if i == 0 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f %s", v, units[i])
}

// usage is seen from the devices: ↓ downloaded, ↑ uploaded.
func usage(up, down uint64) string {
	return fmt.Sprintf("↓ %s   ↑ %s   Cəmi %s", size(down), size(up), size(up+down))
}

func (w *window) setDevices(report hotspot.DeviceReport) {
	w.count.SetText(fmt.Sprintf("%d/%d", report.Connected, devices.MaxClients))
	for i, slot := range w.slots {
		setClass(slot, map[bool]string{true: "on"}[i < report.Connected], "on")
	}
	full := report.Connected >= devices.MaxClients
	setClass(w.meter, map[bool]string{true: "full"}[full], "full")
	w.down.SetText(size(report.Down))
	w.up.SetText(size(report.Up))
	w.total.SetText(usage(report.Up, report.Down) + " · bu sessiya")
	w.listedBadge.SetText(fmt.Sprint(len(report.Devices)))
	setClass(w.listedBadge, map[bool]string{true: "full"}[full], "full")

	order := ""
	listed := map[string]bool{}
	for _, d := range report.Devices {
		order += d.MAC + " "
		listed[d.MAC] = true
		r := w.rows[d.MAC]
		if r == nil {
			r = w.newRow(d.MAC)
			w.rows[d.MAC] = r
		}
		r.update(d)
	}
	if order == w.order {
		return
	}
	for _, r := range w.rows {
		if r.name.Editing() {
			return // reorder after the user finishes typing
		}
	}
	w.order = order
	// Rows are removed one by one: RemoveAll would also drop the placeholder.
	for _, r := range w.shown {
		w.list.Remove(r)
	}
	w.shown = w.shown[:0]
	for mac := range w.rows {
		if !listed[mac] {
			delete(w.rows, mac) // from an earlier run, or the hotspot stopped
		}
	}
	for _, d := range report.Devices {
		w.list.Append(w.rows[d.MAC].box)
		w.shown = append(w.shown, w.rows[d.MAC].box)
	}
	w.renameHint.SetVisible(len(report.Devices) > 0)
}

func (w *window) onToggle() {
	if w.busy {
		return
	}
	if w.status.Active || w.status.Stale {
		w.do("Dayandırılır…", w.mgr.Stop)
		return
	}
	cfg := w.config()
	if err := cfg.Validate(); err != nil {
		w.opError = err.Error()
		w.showError(w.opError)
		return
	}
	w.save()
	concurrent := w.plan.Concurrent
	w.do("Başladılır…", func() error {
		if !concurrent {
			err := w.mgr.Start(cfg)
			if !errors.Is(err, hotspot.ErrNeedsConsent) {
				return err
			}
		}
		return w.mgr.StartConcurrent(cfg, 0)
	})
}

// do runs one state-changing operation in the background.
func (w *window) do(title string, op func() error) {
	if w.busy {
		return
	}
	w.busy, w.working = true, title
	w.opError, w.dismissed = "", ""
	w.showError("")
	w.render()
	go func() {
		err := op()
		glib.IdleAdd(func() {
			w.busy = false
			w.settle = err == nil // keep the spinner until the new state is read
			if err != nil {
				w.opError = err.Error()
				w.showError(w.opError)
			}
			w.render()
			w.refresh()
		})
	}()
}
