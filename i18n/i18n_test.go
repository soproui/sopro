package i18n

import (
	"errors"
	"strings"
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/reactive"
)

// files are the catalogs of the tests, by "lang" or "lang/namespace".
var files = map[string]string{
	"en": `{
		"actions": {"save": "Save", "cancel": "Cancel"},
		"app": {"welcome": "Welcome, {name}", "only": "Only in English", "braces": "{a} and {b} and {"},
		"cart": {"items": {"zero": "Nothing yet", "one": "{count} item", "other": "{count} items"}},
		"files": {"one": "{count} file", "other": "{count} files"}
	}`,
	"pt-BR": `{
		"actions": {"save": "Salvar", "cancel": "Cancelar"},
		"app": {"welcome": "Bem-vindo, {name}"},
		"cart": {"items": {"one": "{count} item", "other": "{count} itens"}},
		"files": {"one": "{count} arquivo", "other": "{count} arquivos"}
	}`,
	"es":           `{"actions": {"save": "Guardar"}}`,
	"en/orders":    `{"title": "Orders"}`,
	"pt-BR/orders": `{"title": "Pedidos"}`,
	"es/orders":    `{"title": "Pedidos (es)"}`,
}

// start begins a test with the three languages, read from files, and
// returns what was asked of Load.
func start(t *testing.T, c Config) *[]string {
	t.Helper()
	dom.Reset()
	Missing = nil
	language.Set("")
	var asked []string
	if c.Languages == nil {
		c.Languages = []string{"en", "es", "pt-BR"}
	}
	if c.Load == nil {
		c.Load = func(lang, ns string, done func(string, error)) {
			name := lang
			if ns != "" {
				name += "/" + ns
			}
			asked = append(asked, name)
			text, ok := files[name]
			if !ok {
				done("", errors.New("no file "+name))
				return
			}
			done(text, nil)
		}
	}
	started := false
	Start(c, func(err error) {
		started = true
		if err != nil {
			t.Fatalf("Start: %v", err)
		}
	})
	if !started {
		t.Fatal("Start did not call ready")
	}
	return &asked
}

func TestStartChoosesTheLanguage(t *testing.T) {
	// Nothing kept and nothing asked for: the first language.
	asked := start(t, Config{})
	if Language().Get() != "en" || strings.Join(*asked, " ") != "en" {
		t.Fatalf("language %q, asked %q", Language().Get(), *asked)
	}
	if lang := dom.Root().Attr("lang"); lang != "en" {
		t.Fatalf("lang of the page = %q", lang)
	}

	// The languages of the browser, in their order, by tag or by its start.
	dom.Reset()
	dom.SetLanguages("de-DE", "pt-PT", "es")
	language.Set("")
	var got []string
	Start(Config{Languages: []string{"en", "es", "pt-BR"}, Changed: func(lang string) { got = append(got, lang) },
		Load: func(lang, ns string, done func(string, error)) {
			got = append(got, "load "+lang)
			done(files[lang], nil)
		}}, func(error) {})
	if Language().Get() != "pt-BR" || strings.Join(got, ", ") != "load pt-BR, load en, pt-BR" {
		t.Fatalf("language %q, %q", Language().Get(), got)
	}

	// What the user chose before wins over the browser.
	dom.Reset()
	dom.SetLanguages("pt-BR")
	dom.StorageSet("lang", "es")
	language.Set("")
	Start(Config{Languages: []string{"en", "es", "pt-BR"}, Remember: "lang",
		Load: func(lang, ns string, done func(string, error)) { done(files[lang], nil) }}, func(error) {})
	if Language().Get() != "es" {
		t.Fatalf("language %q, want the one kept", Language().Get())
	}
	// A language asked for in this visit wins, and is not what is kept.
	language.Set("")
	Start(Config{Languages: []string{"en", "es", "pt-BR"}, Remember: "lang", Initial: "pt",
		Load: func(lang, ns string, done func(string, error)) { done(files[lang], nil) }}, func(error) {})
	if kept, _ := dom.StorageGet("lang"); Language().Get() != "pt-BR" || kept != "es" {
		t.Fatalf("language %q, kept %q: want the one asked for, and the choice as it was", Language().Get(), kept)
	}
	language.Set("")
	Start(Config{Languages: []string{"en", "es", "pt-BR"}, Remember: "lang", Initial: "zz",
		Load: func(lang, ns string, done func(string, error)) { done(files[lang], nil) }}, func(error) {})
	if Language().Get() != "es" {
		t.Fatalf("language %q: one the application does not have is not asked for", Language().Get())
	}
	// A language kept that the application no longer has is not one.
	dom.StorageSet("lang", "it")
	language.Set("")
	Start(Config{Languages: []string{"en", "es", "pt-BR"}, Remember: "lang",
		Load: func(lang, ns string, done func(string, error)) { done(files[lang], nil) }}, func(error) {})
	if Language().Get() != "pt-BR" {
		t.Fatalf("language %q, want the one of the browser", Language().Get())
	}
}

func TestTexts(t *testing.T) {
	start(t, Config{})
	for _, c := range []struct {
		lang, key string
		args      Args
		want      string
	}{
		{"en", "actions.save", nil, "Save"},
		{"en", "app.welcome", Args{"name": "Ana"}, "Welcome, Ana"},
		{"en", "app.welcome", nil, "Welcome, {name}"},
		// A name that is not given stays, and so does a brace left open.
		{"en", "app.braces", Args{"a": "A"}, "A and {b} and {"},
		{"en", "cart.items", Args{"count": 0}, "Nothing yet"},
		{"en", "cart.items", Args{"count": 1}, "1 item"},
		{"en", "cart.items", Args{"count": 2}, "2 items"},
		{"en", "files", Args{"count": 0}, "0 files"},
		{"en", "no.such.key", nil, "no.such.key"},
		{"en", "cart.items", nil, "cart.items"},
		{"pt-BR", "actions.save", nil, "Salvar"},
		{"pt-BR", "app.welcome", Args{"name": "Ana"}, "Bem-vindo, Ana"},
		// Missing in the language: from the first one.
		{"pt-BR", "app.only", nil, "Only in English"},
		{"pt-BR", "cart.items", Args{"count": 0}, "0 item"}, // its own forms, before those of English
		{"pt-BR", "cart.items", Args{"count": 5}, "5 itens"},
		// Portuguese says "one" for 0, where it has no form for zero.
		{"pt-BR", "files", Args{"count": 0}, "0 arquivo"},
		{"pt-BR", "files", Args{"count": 1}, "1 arquivo"},
		{"pt-BR", "files", Args{"count": 2}, "2 arquivos"},
		{"es", "actions.save", nil, "Guardar"},
		{"es", "actions.cancel", nil, "Cancel"},
		{"es", "files", Args{"count": 1}, "1 file"},
	} {
		Set(c.lang, func(err error) {
			if err != nil {
				t.Fatalf("Set(%s): %v", c.lang, err)
			}
		})
		var got string
		if c.args == nil {
			got = T(c.key)
		} else {
			got = T(c.key, c.args)
		}
		if got != c.want {
			t.Errorf("%s: T(%q, %v) = %q, want %q", c.lang, c.key, c.args, got, c.want)
		}
	}
	if text, ok := Find("app.welcome"); !ok || text != "Welcome, {name}" {
		t.Errorf("Find = %q, %v", text, ok)
	}
	if _, ok := Find("nothing"); ok {
		t.Error("Find found a key that is not there")
	}
	var missing []string
	Missing = func(lang, key string) { missing = append(missing, lang+" "+key) }
	T("actions.save")
	T("who.knows")
	if strings.Join(missing, ", ") != "es who.knows" {
		t.Errorf("missing = %q", missing)
	}
	Missing = nil
}

func TestSet(t *testing.T) {
	var changed []string
	asked := start(t, Config{Remember: "lang", Changed: func(lang string) { changed = append(changed, lang) }})
	*asked = nil
	var result error = errors.New("not called")
	Set("pt", func(err error) { result = err })
	if result != nil || Language().Get() != "pt-BR" || strings.Join(*asked, " ") != "pt-BR" {
		t.Fatalf("Set(pt): %v, language %q, asked %q", result, Language().Get(), *asked)
	}
	if kept, _ := dom.StorageGet("lang"); kept != "pt-BR" {
		t.Fatalf("kept %q", kept)
	}
	if lang := dom.Root().Attr("lang"); lang != "pt-BR" {
		t.Fatalf("lang of the page = %q", lang)
	}
	if strings.Join(changed, " ") != "en pt-BR" {
		t.Fatalf("changed = %q", changed)
	}
	// Back to a language already loaded: nothing is asked for.
	*asked = nil
	Set("en", nil)
	if Language().Get() != "en" || len(*asked) != 0 {
		t.Fatalf("language %q, asked %q", Language().Get(), *asked)
	}
	// A language the application does not have.
	Set("it", func(err error) { result = err })
	if result == nil || Language().Get() != "en" {
		t.Fatalf("Set(it): %v, language %q", result, Language().Get())
	}
	// A language whose texts do not come: the one in use stays.
	save := files["es"]
	delete(files, "es")
	defer func() { files["es"] = save }()
	Set("es", func(err error) { result = err })
	if result == nil || Language().Get() != "en" || T("actions.save") != "Save" {
		t.Fatalf("Set(es) without its file: %v, language %q", result, Language().Get())
	}
	if kept, _ := dom.StorageGet("lang"); kept != "en" {
		t.Fatalf("kept %q after a change that failed", kept)
	}
}

func TestTheLastSetWins(t *testing.T) {
	dom.Reset()
	language.Set("")
	pending := map[string]func(){}
	Start(Config{Languages: []string{"en", "es", "pt-BR"}, Load: func(lang, ns string, done func(string, error)) {
		if lang == "en" {
			done(files[lang], nil)
			return
		}
		pending[lang] = func() { done(files[lang], nil) }
	}}, func(error) {})
	Set("es", nil)
	Set("pt-BR", nil)
	pending["pt-BR"]()
	if Language().Get() != "pt-BR" {
		t.Fatalf("language %q", Language().Get())
	}
	pending["es"]() // arrives late: it was not what was asked for last
	if Language().Get() != "pt-BR" || T("actions.save") != "Salvar" {
		t.Fatalf("language %q after a late answer", Language().Get())
	}
}

func TestNamespaces(t *testing.T) {
	asked := start(t, Config{})
	if T("orders:title") != "orders:title" {
		t.Fatal("a namespace is there before it is asked for")
	}
	*asked = nil
	var result error = errors.New("not called")
	Need("orders", func(err error) { result = err })
	if result != nil || T("orders:title") != "Orders" || strings.Join(*asked, " ") != "en/orders" {
		t.Fatalf("Need: %v, %q, asked %q", result, T("orders:title"), *asked)
	}
	// The namespace follows the language.
	*asked = nil
	Set("pt-BR", nil)
	if T("orders:title") != "Pedidos" || strings.Join(*asked, " ") != "pt-BR pt-BR/orders" {
		t.Fatalf("after Set: %q, asked %q", T("orders:title"), *asked)
	}
	// Asked for again: nothing to load.
	*asked = nil
	Need("orders", func(err error) { result = err })
	if result != nil || len(*asked) != 0 {
		t.Fatalf("Need again: %v, asked %q", result, *asked)
	}
	Need("nothing", func(err error) { result = err })
	if result == nil {
		t.Fatal("a namespace without a file gave no error")
	}
}

func TestTextFollowsTheLanguage(t *testing.T) {
	start(t, Config{})
	body := dom.Body()
	count := 0
	h := core.Mount(body, core.Func(func(ctx *core.Context) core.Component {
		label := Bind(ctx.Scope(), "actions.cancel")
		reactive.NewEffect(ctx.Scope(), func() { count++; _ = label.Get() }, label)
		return Text("app.welcome", Args{"name": "Ana"})
	}))
	node := body.ChildNodes()[0]
	if body.Text() != "Welcome, Ana" {
		t.Fatalf("text = %q", body.Text())
	}
	Set("pt-BR", nil)
	if body.Text() != "Bem-vindo, Ana" || !body.ChildNodes()[0].Equal(node) {
		t.Fatalf("after Set: %q, same node %v", body.Text(), body.ChildNodes()[0].Equal(node))
	}
	if count != 2 {
		t.Fatalf("a bound text was read %d times, want 2", count)
	}
	// More texts of the same language reach what is on screen.
	if err := Add("pt-BR", "", `{"app": {"welcome": "Olá, {name}"}}`); err != nil {
		t.Fatal(err)
	}
	Need("orders", nil)
	if body.Text() != "Olá, Ana" {
		t.Fatalf("after more texts: %q", body.Text())
	}
	h.Unmount()
	before := body.Text()
	Set("en", nil)
	if body.Text() != before {
		t.Fatal("a text that left the screen still follows the language")
	}
}

func TestAddRefusesWhatIsNotACatalog(t *testing.T) {
	start(t, Config{})
	if err := Add("en", "", `["a"]`); err == nil {
		t.Error("a list was taken as a catalog")
	}
	if err := Add("en", "", `{"a": {"b": 1}}`); err == nil {
		t.Error("a number was taken as a text")
	}
}

func TestMatch(t *testing.T) {
	have := []string{"en", "es", "pt-BR"}
	for _, c := range []struct{ wanted, want string }{
		{"pt-BR", "pt-BR"}, {"pt-br", "pt-BR"}, {"pt", "pt-BR"}, {"pt-PT", "pt-BR"}, {"pt_BR", "pt-BR"},
		{"es-419", "es"}, {"EN-us", "en"}, {"fr,de", ""}, {"fr,es-MX,en", "es"}, {"", ""},
	} {
		if got := Match(strings.Split(c.wanted, ","), have); got != c.want {
			t.Errorf("Match(%q) = %q, want %q", c.wanted, got, c.want)
		}
	}
}

func TestFiles(t *testing.T) {
	dom.Reset()
	var urls []string
	dom.SetFetch(func(req dom.Request, done func(dom.Response, error)) func() {
		urls = append(urls, req.URL)
		if strings.HasSuffix(req.URL, "es.json") {
			done(dom.Response{Status: 404, Body: "<html>"}, nil)
		} else {
			done(dom.Response{Status: 200, Body: `{"a": "b"}`}, nil)
		}
		return func() {}
	})
	load := Files("/static/i18n")
	var text string
	var err error
	load("pt-BR", "", func(s string, e error) { text, err = s, e })
	if err != nil || text != `{"a": "b"}` {
		t.Fatalf("a file: %q, %v", text, err)
	}
	load("pt-BR", "orders", func(s string, e error) { text, err = s, e })
	load("es", "", func(s string, e error) { text, err = s, e })
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("a file that is not there: %v", err)
	}
	if got := strings.Join(urls, " "); got != "/static/i18n/pt-BR.json /static/i18n/pt-BR/orders.json /static/i18n/es.json" {
		t.Fatalf("asked for %s", got)
	}
}
