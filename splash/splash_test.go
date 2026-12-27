package splash

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestCheck(t *testing.T) {
	for _, ok := range []Config{{}, {Variant: Circular, Theme: Dark, Transition: None}, {Colors: Colors{Accent: "rgb(0 0 0 / 0.5)"}}} {
		if problem := ok.Check(); problem != "" {
			t.Errorf("%+v: %s", ok, problem)
		}
	}
	for name, bad := range map[string]Config{
		"variant":    {Variant: "round"},
		"theme":      {Theme: "night"},
		"transition": {Transition: "spin"},
		"negative":   {LogoSize: -1},
		"color":      {Colors: Colors{Background: "red;} body{display:none"}},
		"color has":  {Dark: Colors{Accent: "</style>"}},
	} {
		problem := bad.Check()
		if problem == "" || !strings.Contains(problem, strings.Fields(name)[0]) {
			t.Errorf("%s: %q", name, problem)
		}
	}
}

func TestHTML(t *testing.T) {
	c := Config{
		Variant: Circular, Title: `Acme <b> & "Co"`, Subtitle: "Billing", Logo: "/static/logo.svg",
		Percent: true, Remember: "lang", Texts: map[string]Texts{"pt-BR": {Loading: `Abrindo "tudo"…`}, "en": {Retry: "Again"}},
	}
	got := c.HTML("/app/", "")
	want := `<div class="sopro-splash sopro-splash--circular" data-sopro-splash data-state="loading" role="status" data-remember="lang"` +
		` data-texts="{&quot;en&quot;:{&quot;retry&quot;:&quot;Again&quot;},&quot;pt-BR&quot;:{&quot;loading&quot;:&quot;Abrindo \&quot;tudo\&quot;…&quot;}}">` +
		`<img class="sopro-splash-logo" src="/app/static/logo.svg" alt>` +
		`<p class="sopro-splash-title">Acme &lt;b&gt; &amp; "Co"</p>` +
		`<p class="sopro-splash-subtitle">Billing</p>` +
		`<div class="sopro-splash-indicator" role="progressbar" data-sopro-bar><span></span></div>` +
		`<p class="sopro-splash-percent" data-sopro-percent aria-hidden="true"></p>` +
		`<p class="sopro-splash-status sopro-splash-quiet" data-sopro-status></p>` +
		`<button class="sopro-splash-retry" type="button" data-sopro-retry hidden></button></div>`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}

	// What is going on is in the page whether it is shown or not, and so is
	// the way out of a failure.
	for _, v := range Variants {
		h := Config{Variant: v}.HTML("/", "")
		if !strings.Contains(h, "data-sopro-status") || !strings.Contains(h, "data-sopro-retry") {
			t.Errorf("%s: no status or no retry: %s", v, h)
		}
		if bar := strings.Contains(h, "data-sopro-bar"); bar == (v == Logo) {
			t.Errorf("%s: indicator present = %v", v, bar)
		}
	}
	if h := (Config{Status: true}).HTML("/", ""); strings.Contains(h, "sopro-splash-quiet") {
		t.Errorf("Status shows the words: %s", h)
	}
	if h := (Config{Variant: Terminal}).HTML("/", ""); strings.Contains(h, "sopro-splash-quiet") {
		t.Errorf("a terminal is made of its words: %s", h)
	}
	// Two logos, one for each scheme.
	h := Config{Logo: "static/a.png", Dark: Colors{Logo: "static/b.png"}}.HTML("/", "")
	if !strings.Contains(h, `sopro-splash-logo--light" src="/static/a.png"`) || !strings.Contains(h, `sopro-splash-logo--dark" src="/static/b.png"`) {
		t.Errorf("logos: %s", h)
	}
	// A template takes the place of the logo, the titles and the indicator.
	h = Config{Title: "Not shown", Template: "splash.html"}.HTML("/", `<svg data-sopro-bar></svg>`)
	if strings.Contains(h, "Not shown") || !strings.Contains(h, `<svg data-sopro-bar></svg><p class="sopro-splash-status" data-sopro-status>`) {
		t.Errorf("template: %s", h)
	}
}

func TestCSSHasOnlyWhatTheScreenNeeds(t *testing.T) {
	linear := Config{}.CSS()
	for _, part := range []string{".sopro-splash{", "--sopro-splash-accent:#00726e", "--sopro-load-progress", "prefers-color-scheme:dark", "prefers-reduced-motion", "transition:opacity"} {
		if !strings.Contains(linear, part) {
			t.Errorf("the default screen lacks %q", part)
		}
	}
	for _, other := range []string{"conic-gradient", "sopro-splash-beat", "sopro-splash-blink", "translateY(-100%)"} {
		if strings.Contains(linear, other) {
			t.Errorf("the default screen carries %q, which is of another", other)
		}
	}
	c := Config{Variant: Circular, Theme: Dark, Transition: Slide, Thickness: 6, Colors: Colors{Accent: "#ff0000"}, Dark: Colors{Background: "#101820"}}
	css := c.CSS()
	for _, part := range []string{"conic-gradient", "--sopro-splash-thickness:6px", "--sopro-splash-background:#101820", "translateY(-100%)"} {
		if !strings.Contains(css, part) {
			t.Errorf("%q is missing from %s", part, css)
		}
	}
	// The dark scheme does not take the colors given for the light one.
	if strings.Contains(css, "#ff0000") || strings.Contains(css, "prefers-color-scheme") {
		t.Errorf("a dark screen has what is of the light one: %s", css)
	}
	// A template brings its own indicator.
	if css := (Config{Variant: Circular, Template: "t.html"}).CSS(); strings.Contains(css, "conic-gradient") {
		t.Error("a template does not need the styles of a variant")
	}
}

// The screen is paid for before the application is: every variant, markup
// and styles, stays under three thousand bytes compressed.
func TestEveryVariantIsSmall(t *testing.T) {
	for _, v := range Variants {
		c := Config{Variant: v, Title: "Acme Billing", Subtitle: "Invoices and receipts", Logo: "static/logo.svg", Percent: true, Status: true}
		var buf bytes.Buffer
		zw, _ := gzip.NewWriterLevel(&buf, gzip.BestCompression)
		zw.Write([]byte(c.HTML("/", "") + c.CSS()))
		zw.Close()
		if buf.Len() > 3000 {
			t.Errorf("%s: %d bytes compressed", v, buf.Len())
		}
		t.Logf("%-9s %4d bytes compressed", v, buf.Len())
	}
}

// What JSON writes is what the build reads.
func TestJSONIsReadBack(t *testing.T) {
	c := Config{
		Variant: Dots, Title: `A "quoted" title`, Subtitle: "Sub", Logo: "static/logo.svg",
		Colors: Colors{Background: "#fff", Text: "#000", Accent: "#123456", Track: "#eee"},
		Dark:   Colors{Background: "#000", Logo: "static/dark.svg"},
		Theme:  Light, Transition: Scale, Percent: true, Status: true,
		LogoSize: 80, IndicatorSize: 40, Thickness: 2, Remember: "lang",
		Texts:    map[string]Texts{"es": {Loading: "Un momento…", Retry: "Otra vez"}},
		Template: "splash.html", Styles: "splash.css",
	}
	var back Config
	dec := json.NewDecoder(strings.NewReader(c.JSON()))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&back); err != nil {
		t.Fatalf("%v in\n%s", err, c.JSON())
	}
	if !reflect.DeepEqual(c, back) {
		t.Errorf("wrote\n%+v\nread\n%+v\nfrom\n%s", c, back, c.JSON())
	}
	if got := (Config{}).JSON(); got != "{}\n" {
		t.Errorf("an empty configuration is %q", got)
	}
}
