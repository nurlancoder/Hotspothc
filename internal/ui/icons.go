package ui

import (
	"bytes"
	"embed"
	"os"
	"path/filepath"

	"github.com/diamondburned/gotk4/pkg/gdk/v4"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
)

// The app's own icon set (internal/ui/icons, 24px grid, filled outlines).
// They are symbolic: GTK paints them in the CSS colour of the widget, so they
// look the same under any icon theme.
//
//go:embed icons/*.svg
var iconFiles embed.FS

// iconDir is where the icons are unpacked for the icon theme to find.
func iconDir() string {
	if d := os.Getenv("XDG_RUNTIME_DIR"); filepath.IsAbs(d) {
		return filepath.Join(d, "hotspothc-icons")
	}
	if d, err := os.UserCacheDir(); err == nil {
		return filepath.Join(d, "hotspothc", "icons")
	}
	return filepath.Join(os.TempDir(), "hotspothc-icons-"+os.Getenv("USER"))
}

// installIcons makes the hc-* icon names available. A file is rewritten only
// when its content differs. Without them the window still works; the icons
// are then simply missing.
func installIcons(display *gdk.Display) error {
	dir := iconDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	entries, err := iconFiles.ReadDir("icons")
	if err != nil {
		return err
	}
	for _, e := range entries {
		data, err := iconFiles.ReadFile("icons/" + e.Name())
		if err != nil {
			return err
		}
		path := filepath.Join(dir, e.Name())
		if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
			continue
		}
		tmp := path + ".tmp"
		if err := os.WriteFile(tmp, data, 0o600); err != nil {
			return err
		}
		if err := os.Rename(tmp, path); err != nil {
			return err
		}
	}
	gtk.IconThemeGetForDisplay(display).AddSearchPath(dir)
	return nil
}

// ic is the full name of one of the app's icons.
func ic(name string) string { return "hc-" + name + "-symbolic" }
