package themes

import (
	"math"
	"strconv"
	"testing"

	"github.com/soproui/sopro/ui"
)

func luminance(hex string) float64 {
	channel := func(s string) float64 {
		n, err := strconv.ParseUint(s, 16, 8)
		if err != nil {
			panic("bad color " + hex)
		}
		c := float64(n) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(hex[1:3]) + 0.7152*channel(hex[3:5]) + 0.0722*channel(hex[5:7])
}

func contrast(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

func TestHighContrastReachesAAA(t *testing.T) {
	pairs := [][2]string{
		{"foreground", "background"}, {"foreground", "surface"}, {"muted", "background"},
		{"primary-foreground", "primary"}, {"primary", "surface"}, {"danger", "surface"},
		{"success", "surface"}, {"warning", "surface"}, {"info", "surface"}, {"foreground", "subtle"},
		{"border", "surface"},
	}
	for name, theme := range map[string]*ui.Theme{"light": HighContrast(), "dark": HighContrastDark()} {
		for _, p := range pairs {
			fg, ok1 := theme.Get(p[0])
			bg, ok2 := theme.Get(p[1])
			if !ok1 || !ok2 {
				t.Errorf("%s: token %s or %s is not set", name, p[0], p[1])
				continue
			}
			if c := contrast(fg, bg); c < 7 {
				t.Errorf("%s: %s on %s is %.2f:1, want at least 7:1", name, p[0], p[1], c)
			}
		}
	}
}

func TestShapeThemesOnlySetTheirTokens(t *testing.T) {
	if v, _ := Square().Get("radius-md"); v != "0px" {
		t.Errorf("Square radius = %q", v)
	}
	if v, _ := Rounded().Get("radius-md"); v != "14px" {
		t.Errorf("Rounded radius = %q", v)
	}
	if _, set := Square().Get("primary"); set {
		t.Error("Square must not set colors")
	}
	if v, _ := Dense().Get("density"); v != string(ui.Compact) {
		t.Errorf("Dense density = %q", v)
	}
}

// The business themes are for long days of reading: every text reaches a
// contrast of 4.5:1 (WCAG AA) over what it is written on.
func TestBusinessReachesAA(t *testing.T) {
	pairs := [][2]string{
		{"foreground", "background"}, {"foreground", "surface"}, {"foreground", "subtle"},
		{"muted", "background"}, {"muted", "surface"}, {"muted", "subtle"},
		{"primary-foreground", "primary"}, {"primary", "surface"}, {"primary", "background"},
	}
	for name, theme := range map[string]*ui.Theme{"light": Business(), "dark": BusinessDark()} {
		for _, p := range pairs {
			fg, _ := theme.Get(p[0])
			bg, _ := theme.Get(p[1])
			if c := contrast(fg, bg); c < 4.5 {
				t.Errorf("%s: %s on %s is %.2f:1, want at least 4.5:1", name, p[0], p[1], c)
			}
		}
	}
}
