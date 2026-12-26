package ui

import "testing"

// Every color survives the trip to hue, vividness and lightness and back,
// within what whole numbers of each can say.
func TestColorsSurviveTheirParts(t *testing.T) {
	for _, c := range []string{"#000000", "#ffffff", "#ff0000", "#00ff00", "#0000ff", "#ffff00", "#00ffff", "#ff00ff", "#808080"} {
		r, g, b, _ := ParseColor(c)
		if got := FormatColor(fromHSV(toHSV(r, g, b))); got != c {
			t.Errorf("%s came back as %s", c, got)
		}
	}
	for r := 0; r < 256; r += 15 {
		for g := 0; g < 256; g += 15 {
			for b := 0; b < 256; b += 15 {
				r2, g2, b2 := fromHSV(toHSV(r, g, b))
				if abs(r-r2) > 4 || abs(g-g2) > 4 || abs(b-b2) > 4 {
					t.Fatalf("%s came back as %s", FormatColor(r, g, b), FormatColor(r2, g2, b2))
				}
			}
		}
	}
}
