// Package themes offers ready-made themes for package ui. Each one only
// sets design tokens, so it can be applied at runtime, combined with
// further calls on the returned theme, or reproduced in a stylesheet.
//
//	ui.SetTheme(themes.HighContrast().Density(ui.Compact))
//
// A theme that sets colors sets them for both color schemes: choose the
// light or the dark variant to match the scheme in use.
package themes

import "github.com/soproui/sopro/ui"

// HighContrast returns a light theme whose text and controls reach a
// contrast of at least 7:1 (WCAG AAA), with heavier borders and weights.
func HighContrast() *ui.Theme {
	return ui.NewTheme().
		Background("#ffffff").Surface("#ffffff").
		Foreground("#000000").Muted("#3a3a3a").Border("#000000").
		Primary("#00403a").PrimaryForeground("#ffffff").
		Danger("#8a0000").Success("#004d1a").Warning("#5c3a00").
		Set("info", "#002f8a").Set("subtle", "#e6e6e6").
		BorderWidth(2).FontWeights(600, 700)
}

// HighContrastDark is HighContrast for the dark color scheme.
func HighContrastDark() *ui.Theme {
	return ui.NewTheme().
		Background("#000000").Surface("#000000").
		Foreground("#ffffff").Muted("#d0d0d0").Border("#ffffff").
		Primary("#7ff5e6").PrimaryForeground("#000000").
		Danger("#ffb3b3").Success("#8dffb0").Warning("#ffe08a").
		Set("info", "#b3ccff").Set("subtle", "#262626").
		BorderWidth(2).FontWeights(600, 700)
}

// Square returns a theme with no rounded corners.
func Square() *ui.Theme { return ui.NewTheme().BorderRadius(0) }

// Rounded returns a theme with generous corners.
func Rounded() *ui.Theme { return ui.NewTheme().BorderRadius(14) }

// Dense returns a theme for data-heavy screens: compact controls and a
// slightly smaller type size.
func Dense() *ui.Theme { return ui.NewTheme().Density(ui.Compact).FontSize(13) }

// Business returns a light theme for the screens of a company system: a
// blue that is not loud, cool grays, firmer borders and corners that are
// almost square.
func Business() *ui.Theme {
	return ui.NewTheme().
		Background("#eef2f7").Surface("#ffffff").
		Foreground("#0f172a").Muted("#475569").Border("#c5cfdc").
		Primary("#1d4ed8").PrimaryForeground("#ffffff").
		Set("subtle", "#e2e8f0").
		BorderRadius(4)
}

// BusinessDark is Business for the dark color scheme.
func BusinessDark() *ui.Theme {
	return ui.NewTheme().
		Background("#0b1220").Surface("#131c2e").
		Foreground("#e2e8f0").Muted("#94a3b8").Border("#2e3d57").
		Primary("#7aa7ff").PrimaryForeground("#0b1220").
		Set("subtle", "#1c2740").
		BorderRadius(4)
}
