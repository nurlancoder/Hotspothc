package ui

import (
	"strings"

	"rsc.io/qr"

	"hotspothc/internal/hotspot"
)

// qrTarget is roughly how many pixels wide the code is drawn.
const qrTarget = 184

// wifiPayload is the text phones understand as "join this Wi-Fi network".
// A hidden network is marked, or phones would wait for it to be broadcast.
func wifiPayload(cfg hotspot.Config) string {
	escape := strings.NewReplacer(`\`, `\\`, `;`, `\;`, `,`, `\,`, `:`, `\:`, `"`, `\"`).Replace
	s := "WIFI:T:WPA;S:" + escape(cfg.SSID) + ";P:" + escape(cfg.Password) + ";"
	if cfg.Hidden {
		s += "H:true;"
	}
	return s + ";"
}

// qrImage returns a PNG of the join code and its width in pixels, or nil when
// the name or password couldn't be used for a hotspot anyway. Each module is a
// whole number of pixels, so the code stays sharp at its natural size.
func qrImage(cfg hotspot.Config) ([]byte, int) {
	if cfg.Validate() != nil {
		return nil, 0
	}
	code, err := qr.Encode(wifiPayload(cfg), qr.M)
	if err != nil {
		return nil, 0
	}
	code.Scale = max(3, qrTarget/(code.Size+8)) // PNG() adds a 4-module border
	png := code.PNG()
	return png, (code.Size + 8) * code.Scale
}
