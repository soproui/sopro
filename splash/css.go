package splash

import (
	"strconv"
	"strings"
)

// The colors of the screen when the configuration gives none: those of
// Sopro's own theme, so that the screen and the application that follows
// it look like one thing.
var (
	lightColors = Colors{Background: "#f2f4f7", Text: "#111827", Accent: "#0f766e", Track: "rgb(128 128 128/.25)"}
	darkColors  = Colors{Background: "#0e1116", Text: "#eef1f5", Accent: "#2dd4bf", Track: "rgb(128 128 128/.3)"}
)

// CSS returns the stylesheet of the screen: only what its variant, its
// transition and its theme need.
//
// It reads --sopro-load-progress, a number from 0 to 1 set on the page by
// the script that starts the application, and the attribute data-progress
// of the screen, which is there only while that number can be known. An
// application changes the look from its own stylesheet with
// --sopro-splash-background, -text, -accent, -track, -logo-size,
// -indicator-size and -thickness.
func (c Config) CSS() string {
	var b strings.Builder
	vars := func(col, def Colors) string {
		pick := func(v, d string) string {
			if v != "" {
				return v
			}
			return d
		}
		return "--sopro-splash-background:" + pick(col.Background, def.Background) +
			";--sopro-splash-text:" + pick(col.Text, def.Text) +
			";--sopro-splash-accent:" + pick(col.Accent, def.Accent) +
			";--sopro-splash-track:" + pick(col.Track, def.Track)
	}
	// The dark scheme takes what the configuration gives it, and for the
	// rest its own defaults: a light background is never kept by accident.
	light, dark := vars(c.Colors, lightColors), vars(c.Dark, darkColors)
	px := func(v, def int) string {
		if v == 0 {
			v = def
		}
		return strconv.Itoa(v) + "px"
	}
	sizes := ";--sopro-splash-logo-size:" + px(c.LogoSize, 96) +
		";--sopro-splash-indicator-size:" + px(c.IndicatorSize, 72) +
		";--sopro-splash-thickness:" + px(c.Thickness, 4)
	const swap = ".sopro-splash-logo--light{display:none}.sopro-splash-logo--dark{display:block}"
	switch c.Theme {
	case Light:
		b.WriteString(".sopro-splash{" + light + sizes + "}")
	case Dark:
		b.WriteString(".sopro-splash{" + dark + sizes + "}" + swap)
	default:
		b.WriteString(".sopro-splash{" + light + sizes + "}")
		b.WriteString("@media (prefers-color-scheme:dark){.sopro-splash{" + dark + "}" + swap + "}")
	}
	b.WriteString(baseCSS)
	switch c.Transition {
	case Scale:
		b.WriteString(".sopro-splash{transition:opacity .2s,transform .2s}.sopro-splash[data-state=ready]{opacity:0;transform:scale(1.04);pointer-events:none}")
	case Slide:
		b.WriteString(".sopro-splash{transition:transform .25s}.sopro-splash[data-state=ready]{transform:translateY(-100%);pointer-events:none}")
	case None:
		b.WriteString(".sopro-splash[data-state=ready]{display:none}")
	default:
		b.WriteString(".sopro-splash{transition:opacity .2s}.sopro-splash[data-state=ready]{opacity:0;pointer-events:none}")
	}
	if c.Template == "" {
		b.WriteString(variantCSS[c.variant()])
	}
	b.WriteString("@media (prefers-reduced-motion:reduce){.sopro-splash,.sopro-splash *,.sopro-splash ::before,.sopro-splash ::after{transition:none!important;animation:none!important}}")
	return b.String()
}

// The screen covers the page and is above everything in it. What is going
// on is always in the markup; "quiet" keeps it for who cannot see the
// indicator, until the start fails and everyone has to read it.
const baseCSS = `.sopro-splash{position:fixed;inset:0;z-index:2147483000;display:flex;flex-direction:column;align-items:center;justify-content:center;gap:14px;box-sizing:border-box;margin:0;padding:24px;background:var(--sopro-splash-background);color:var(--sopro-splash-text);font:14px/1.5 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif;text-align:center}` +
	`.sopro-splash p{margin:0}` +
	`.sopro-splash-logo{flex:0 1 auto;min-height:24px;width:auto;height:var(--sopro-splash-logo-size);max-width:70vw;object-fit:contain}` +
	`.sopro-splash-logo--dark{display:none}` +
	`.sopro-splash-title{font-size:18px;font-weight:600}` +
	`.sopro-splash-subtitle,.sopro-splash-status,.sopro-splash-percent{opacity:.75}` +
	`.sopro-splash-percent{min-height:1.5em;font-variant-numeric:tabular-nums}` +
	`.sopro-splash-quiet{position:absolute;width:1px;height:1px;overflow:hidden;clip-path:inset(50%)}` +
	`.sopro-splash[data-state=failed] .sopro-splash-status{position:static;width:auto;height:auto;clip-path:none;opacity:1}` +
	`.sopro-splash[data-state=failed] :is(.sopro-splash-indicator,.sopro-splash-percent){display:none}` +
	`.sopro-splash-retry{padding:8px 16px;border:1px solid;border-radius:4px;background:none;color:inherit;font:inherit;cursor:pointer}` +
	`.sopro-splash-retry:focus-visible{outline:2px solid var(--sopro-splash-accent);outline-offset:2px}`

const (
	barCSS = `.sopro-splash-indicator span{display:block;width:calc(var(--sopro-load-progress,0)*100%);height:100%;border-radius:inherit;background:var(--sopro-splash-accent);transition:width .15s}` +
		`.sopro-splash:not([data-progress]) .sopro-splash-indicator span{width:40%;animation:sopro-splash-run 1.2s ease-in-out infinite}` +
		`@keyframes sopro-splash-run{from{transform:translateX(-100%)}to{transform:translateX(250%)}}`
	ringCSS = `.sopro-splash-indicator{flex:none;width:var(--sopro-splash-indicator-size);height:var(--sopro-splash-indicator-size);border-radius:50%;` +
		`-webkit-mask:radial-gradient(farthest-side,#0000 calc(100% - var(--sopro-splash-thickness) - 1px),#000 calc(100% - var(--sopro-splash-thickness)));` +
		`mask:radial-gradient(farthest-side,#0000 calc(100% - var(--sopro-splash-thickness) - 1px),#000 calc(100% - var(--sopro-splash-thickness)))}` +
		`@keyframes sopro-splash-turn{to{transform:rotate(1turn)}}`
	turning = `{background:conic-gradient(var(--sopro-splash-accent) 25%,var(--sopro-splash-track) 0);animation:sopro-splash-turn 1s linear infinite}`
)

var variantCSS = map[string]string{
	Linear:  `.sopro-splash-indicator{width:min(240px,70vw);height:var(--sopro-splash-thickness);overflow:hidden;border-radius:99px;background:var(--sopro-splash-track)}` + barCSS,
	Minimal: `.sopro-splash-indicator{position:absolute;inset:0 0 auto;height:var(--sopro-splash-thickness);overflow:hidden;background:var(--sopro-splash-track)}` + barCSS,
	Circular: ringCSS +
		`.sopro-splash-indicator{background:conic-gradient(var(--sopro-splash-accent) calc(var(--sopro-load-progress,0)*1turn),var(--sopro-splash-track) 0)}` +
		`.sopro-splash:not([data-progress]) .sopro-splash-indicator` + turning,
	Spinner: ringCSS + `.sopro-splash-indicator` + turning,
	Dots: `.sopro-splash-indicator{display:flex;gap:8px}` +
		`.sopro-splash-indicator span,.sopro-splash-indicator::before,.sopro-splash-indicator::after{content:"";width:10px;height:10px;border-radius:50%;background:var(--sopro-splash-accent);animation:sopro-splash-beat 1s ease-in-out infinite}` +
		`.sopro-splash-indicator span{animation-delay:.15s}.sopro-splash-indicator::after{animation-delay:.3s}` +
		`@keyframes sopro-splash-beat{0%,80%,100%{opacity:.25;transform:scale(.7)}40%{opacity:1;transform:none}}`,
	Logo: `.sopro-splash:not([data-state=failed]) .sopro-splash-logo{animation:sopro-splash-breathe 1.6s ease-in-out infinite}` +
		`@keyframes sopro-splash-breathe{50%{opacity:.55}}`,
	Terminal: `.sopro-splash{align-items:flex-start;justify-content:flex-end;gap:4px;font-family:ui-monospace,SFMono-Regular,Menlo,Consolas,monospace;text-align:start}` +
		`.sopro-splash-indicator{display:none}` +
		`.sopro-splash-status,.sopro-splash-percent{opacity:1}` +
		`.sopro-splash-status::before{content:"> ";color:var(--sopro-splash-accent)}` +
		`.sopro-splash:not([data-state=failed]) .sopro-splash-status::after{content:"\2588";margin-inline-start:4px;color:var(--sopro-splash-accent);animation:sopro-splash-blink 1s steps(2,jump-none) infinite}` +
		`@keyframes sopro-splash-blink{to{opacity:0}}`,
}
