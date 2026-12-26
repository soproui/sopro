package ui_test

import (
	"testing"

	"strings"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func TestColorsAreReadAndWritten(t *testing.T) {
	for text, want := range map[string]string{
		"#0f766e": "#0f766e", "0F766E": "#0f766e", " #abc ": "#aabbcc", "#000": "#000000",
	} {
		r, g, b, ok := ui.ParseColor(text)
		if !ok || ui.FormatColor(r, g, b) != want {
			t.Errorf("ParseColor(%q) = %s, %v; want %s", text, ui.FormatColor(r, g, b), ok, want)
		}
	}
	for _, text := range []string{"", "#12", "#12345", "#gggggg", "red", "#1234567"} {
		if _, _, _, ok := ui.ParseColor(text); ok {
			t.Errorf("ParseColor(%q) took what is not a color", text)
		}
	}
}

func TestReadableOn(t *testing.T) {
	for background, want := range map[string]string{
		"#000000": "#ffffff", "#0f766e": "#ffffff", "#1d4ed8": "#ffffff", "#b91c1c": "#ffffff",
		"#ffffff": "#000000", "#facc15": "#000000", "#2dd4bf": "#000000", "nothing": "#000000",
	} {
		if got := ui.ReadableOn(background); got != want {
			t.Errorf("ReadableOn(%s) = %s, want %s", background, got, want)
		}
	}
}

func TestColorPicker(t *testing.T) {
	color := reactive.NewSignal("#ff0000")
	body := render(t, ui.ColorPicker(color).Label("Brand color").Swatches("#0F766E", "#1d4ed8"))
	has := func(n dom.Node, style string) bool { return strings.Contains(styleOf(n)+";", style+";") }

	root := body
	if root.Attr("role") != "group" || root.Attr("aria-label") != "Brand color" {
		t.Errorf("the picker is a named group: %q %q", root.Attr("role"), root.Attr("aria-label"))
	}
	area := body.ByClass("sopro-color-area")[0]
	hue := body.ByClass("sopro-color-hue")[0]
	code := body.ByClass("sopro-color-code")[0]
	if area.Attr("aria-label") != "Saturation and brightness" || hue.Attr("aria-label") != "Hue" || code.Attr("aria-label") != "Color code" {
		t.Error("the parts are named by the locale")
	}
	if !has(area, "--x: 100") || !has(area, "--y: 100") || !has(area, "--hue: 0") {
		t.Errorf("red is at the corner: %s", styleOf(area))
	}
	if code.Prop("value") != "#ff0000" {
		t.Errorf("the field shows the color: %q", code.Prop("value"))
	}

	// The bar of the hue.
	hue.Dispatch("input", dom.Event{TargetValue: "120"})
	if color.Get() != "#00ff00" {
		t.Errorf("a hue of 120 is green: %s", color.Get())
	}
	// The keys on the area: darker, then less vivid.
	area.Dispatch("keydown", dom.Event{KeyName: "ArrowDown", Shift: true})
	if color.Get() != "#00e600" {
		t.Errorf("ten less light: %s", color.Get())
	}
	area.Dispatch("keydown", dom.Event{KeyName: "ArrowLeft", Shift: true})
	if color.Get() != "#17e617" {
		t.Errorf("ten less vivid: %s", color.Get())
	}
	// A gray keeps the hue the user chose.
	color.Set("#808080")
	if !has(area, "--hue: 120") || !has(area, "--x: 0") {
		t.Errorf("a gray leaves the hue where it was: %s", styleOf(area))
	}

	// The pointer on the area: a point of it is a color.
	area.SetBox(100, 50, 200, 100)
	color.Set("#ff0000")
	area.Dispatch("pointerdown", dom.Event{X: 200, Y: 100})
	if color.Get() != "#804040" {
		t.Errorf("the middle of the area of red: %s", color.Get())
	}
	// A code typed is taken when it is a color, and written the same way.
	code.Dispatch("change", dom.Event{TargetValue: "1D4ED8"})
	if color.Get() != "#1d4ed8" {
		t.Errorf("a code typed: %s", color.Get())
	}
	code.Dispatch("change", dom.Event{TargetValue: "blue"})
	if color.Get() != "#1d4ed8" {
		t.Errorf("what is not a color is left out: %s", color.Get())
	}
	// The colors offered.
	swatches := body.ByClass("sopro-color-swatch")
	if len(swatches) != 2 || swatches[1].Attr("aria-pressed") != "true" || swatches[0].Attr("aria-pressed") != "false" {
		t.Fatalf("the color in use is marked among those offered")
	}
	swatches[0].Dispatch("click", dom.Event{})
	if color.Get() != "#0f766e" || swatches[0].Attr("aria-pressed") != "true" {
		t.Errorf("a click takes the color: %s", color.Get())
	}
}
