package ui

import (
	"bytes"
	"image/png"
	"testing"

	"hotspothc/internal/hotspot"
)

func TestWifiQR(t *testing.T) {
	cfg := hotspot.Config{SSID: `Ev; "1"`, Password: `a\b:c,d;ef`}
	if got, want := wifiPayload(cfg), `WIFI:T:WPA;S:Ev\; \"1\";P:a\\b\:c\,d\;ef;;`; got != want {
		t.Fatal(got)
	}
	data, px := qrImage(cfg)
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil || img.Bounds().Dx() != px || px < 120 || px > qrTarget {
		t.Fatal(err, px, img.Bounds())
	}
	if data, _ := qrImage(hotspot.Config{SSID: "x", Password: "short"}); data != nil {
		t.Fatal("code for an unusable password")
	}
	cfg.Hidden = true
	if got, want := wifiPayload(cfg), `WIFI:T:WPA;S:Ev\; \"1\";P:a\\b\:c\,d\;ef;H:true;;`; got != want {
		t.Fatal(got)
	}
}

func TestInitials(t *testing.T) {
	for _, c := range []struct {
		d    hotspot.Device
		want string
	}{
		{hotspot.Device{MAC: "7a:bb:8c:b7:36:86", Name: "7a:bb:8c:b7:36:86"}, "86"},
		{hotspot.Device{MAC: "7a:bb:8c:b7:36:86", Name: "ənvər's phone"}, "Ə"},
		{hotspot.Device{MAC: "7a:bb:8c:b7:36:86", Name: "  📱 iPad"}, "I"},
		{hotspot.Device{MAC: "", Name: ""}, "?"},
	} {
		if got := initials(c.d); got != c.want {
			t.Errorf("%q: %q", c.d.Name, got)
		}
	}
	if avatarClass("x") != avatarClass("x") {
		t.Fatal("colour not stable")
	}
}

func TestSize(t *testing.T) {
	for n, want := range map[uint64]string{0: "0 B", 1023: "1023 B", 2048: "2.0 KB", 5 << 20: "5.0 MB", 3 << 30: "3.0 GB"} {
		if got := size(n); got != want {
			t.Errorf("%d: %s", n, got)
		}
	}
	if p := newPassword(); len(p) != 16 || (hotspot.Config{SSID: "a", Password: p}).Validate() != nil {
		t.Fatal(p)
	}
}
