//go:build linux

package gui

import (
	"context"
	"image/color"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"github.com/godbus/dbus/v5"
)

const sysCmdTimeout = 2 * time.Second // timeout for gsettings, xrdb, xdpyinfo

// sysFontScale returns a font-size multiplier derived from the desktop
// environment's font settings (GNOME / GTK via D-Bus or gsettings, X11 DPI)
// or the FYNE_SCALE environment variable. Returns 1.0 when nothing can be
// detected.
func sysFontScale() float32 {
	// 1) Explicit environment variable override
	if v := os.Getenv("FYNE_SCALE"); v != "" {
		if f, err := strconv.ParseFloat(v, 32); err == nil && f > 0 {
			return float32(f)
		}
	}

	// 2) Try gsettings to read GNOME text-scaling-factor (most reliable)
	scale := gnomeTextScalingFactor()
	if scale > 0 {
		return scale
	}

	// 3) Try to read the text-scaling-factor via dbus (GNOME, older method)
	scale = gnomeFontScale()
	if scale > 0 {
		return scale
	}

	// 4) Try gsettings to read GNOME font size
	scale = gnomeFontSizeScale()
	if scale > 0 {
		return scale
	}

	// 5) Fallback: derive scale from DPI-related environment variables
	scale = dpiScale()
	if scale > 0 {
		return scale
	}

	// 6) Try X11 DPI via xrdb / xdpyinfo
	scale = x11DpiScale()
	if scale > 0 {
		return scale
	}

	return 1.0
}

// gnomeTextScalingFactor reads org.gnome.desktop.interface text-scaling-factor
// via the gsettings command. This is the most reliable method for GNOME/GNOME-Shell.
func gnomeTextScalingFactor() float32 {
	ctx, cancel := context.WithTimeout(context.Background(), sysCmdTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "gsettings", "get", "org.gnome.desktop.interface", "text-scaling-factor")
	out, err := cmd.Output()
	if err != nil {
		return 0
	}

	val := strings.TrimSpace(string(out))
	f, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return 0
	}
	if f <= 0 || f > 5.0 {
		return 0
	}
	return float32(f)
}

// gnomeFontScale reads org.gnome.desktop.interface text-scaling-factor
// via D-Bus session bus. Returns 0 on failure.
func gnomeFontScale() float32 {
	conn, err := dbus.SessionBus()
	if err != nil {
		return 0
	}
	defer conn.Close()

	obj := conn.Object("org.gnome.desktop.interface",
		"/org/gnome/desktop/interface")

	var val float64
	err = obj.Call("org.freedesktop.DBus.Properties.Get", 0,
		"org.gnome.desktop.interface", "text-scaling-factor").Store(&val)
	if err != nil {
		return 0
	}
	if val <= 0 {
		return 0
	}
	return float32(val)
}

// gnomeFontSizeScale reads the font-size setting via gsettings.
// GNOME default font size is 11pt; Fyne default is ~14px (~10pt).
// If the user set a larger font, we scale accordingly.
func gnomeFontSizeScale() float32 {
	ctx, cancel := context.WithTimeout(context.Background(), sysCmdTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "gsettings", "get", "org.gnome.desktop.interface", "font-name")
	out, err := cmd.Output()
	if err != nil {
		return 0
	}

	// gsettings output looks like: 'Sans 11' or '"Sans 11"'
	font := strings.TrimSpace(string(out))
	font = strings.Trim(font, "'\"")

	parts := strings.Fields(font)
	if len(parts) == 0 {
		return 0
	}

	sizeStr := parts[len(parts)-1]
	ptSize, err := strconv.ParseFloat(sizeStr, 32)
	if err != nil {
		return 0
	}
	if ptSize <= 0 {
		return 0
	}

	// GNOME default font is 11pt; Fyne default is ~10pt (14px at 96 DPI).
	// Scale factor: (user_font_pt / 11) * (11 / 10) = user_font_pt / 10
	// This maps the GNOME font size to a multiplier on Fyne's base sizes.
	scale := float32(ptSize / 10.0)
	if scale > 0.5 && scale < 5.0 {
		return scale
	}
	return 0
}

// dpiScale derives a scale factor from environment variables that
// describe the display DPI (GDK_DPI_SCALE, GTK_DPI, QT_DPI).
func dpiScale() float32 {
	// GDK_DPI_SCALE (GNOME on HiDPI)
	if v := os.Getenv("GDK_DPI_SCALE"); v != "" {
		if f, err := strconv.ParseFloat(v, 32); err == nil && f > 0 {
			return float32(f)
		}
	}

	// GTK_DPI -- default is 96 DPI
	if v := os.Getenv("GTK_DPI"); v != "" {
		if dpi, err := strconv.ParseFloat(v, 32); err == nil && dpi > 0 {
			return float32(dpi / 96.0)
		}
	}

	// QT_DPI -- default is 72 DPI (Qt convention)
	if v := os.Getenv("QT_DPI"); v != "" {
		if dpi, err := strconv.ParseFloat(v, 32); err == nil && dpi > 0 {
			return float32(dpi / 72.0)
		}
	}

	return 0
}

// x11DpiScale reads the X11 server DPI setting via xrdb or xdpyinfo
// and computes a scale factor relative to the standard 96 DPI.
func x11DpiScale() float32 {
	// Try xrdb first (faster)
	if dpi := x11DpiFromXrdb(); dpi > 0 {
		return float32(dpi / 96.0)
	}

	// Try xdpyinfo
	if dpi := x11DpiFromXdpyinfo(); dpi > 0 {
		return float32(dpi / 96.0)
	}

	return 0
}

func x11DpiFromXrdb() float64 {
	ctx, cancel := context.WithTimeout(context.Background(), sysCmdTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "xrdb", "-query")
	out, err := cmd.Output()
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "Xft.dpi:") {
			val := strings.TrimPrefix(line, "Xft.dpi:")
			val = strings.TrimSpace(val)
			dpi, err := strconv.ParseFloat(val, 64)
			if err == nil && dpi > 0 {
				return dpi
			}
		}
	}
	return 0
}

func x11DpiFromXdpyinfo() float64 {
	ctx, cancel := context.WithTimeout(context.Background(), sysCmdTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "xdpyinfo")
	out, err := cmd.Output()
	if err != nil {
		return 0
	}
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "dots per inch") {
			// Format: "    resolution:    96 by 96 dots per inch"
			parts := strings.Fields(line)
			for i, p := range parts {
				if p == "by" && i > 0 {
					dpi, err := strconv.ParseFloat(parts[i-1], 64)
					if err == nil && dpi > 0 {
						return dpi
					}
				}
			}
		}
	}
	return 0
}

// scaledTheme wraps the default Fyne theme and multiplies all size-related
// values (font sizes, icon sizes, padding, etc.) by the given factor.
type scaledTheme struct {
	wrapped fyne.Theme
	scale   float32
}

func (s *scaledTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	return s.wrapped.Color(name, variant)
}

func (s *scaledTheme) Font(style fyne.TextStyle) fyne.Resource {
	return s.wrapped.Font(style)
}

func (s *scaledTheme) Icon(name fyne.ThemeIconName) fyne.Resource {
	return s.wrapped.Icon(name)
}

func (s *scaledTheme) Size(name fyne.ThemeSizeName) float32 {
	base := s.wrapped.Size(name)
	return base * s.scale
}

// newScaledTheme creates a theme that scales all sizes by the detected
// system font scale factor.
func newScaledTheme() fyne.Theme {
	scale := sysFontScale()
	// Ensure a reasonable minimum.
	if scale < 1.0 {
		scale = 1.0
	}
	return &scaledTheme{wrapped: theme.DefaultTheme(), scale: scale}
}
