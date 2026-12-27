// Package i18n gives an application its texts in more than one language.
//
// The texts of a language are a catalog: a JSON file of keys and texts,
// asked for when the language is chosen, so that an application carries
// only the language in use.
//
//	{
//	  "actions": {"save": "Salvar", "cancel": "Cancelar"},
//	  "app":     {"welcome": "Bem-vindo, {name}"},
//	  "cart":    {"items": {"one": "{count} item", "other": "{count} itens"}}
//	}
//
// Start chooses the language and loads its catalog; T gives a text and Text
// a component that follows the language while it is on screen:
//
//	i18n.Start(i18n.Config{
//	    Languages: []string{"en", "es", "pt-BR"},
//	    Load:      i18n.Files("/static/i18n"),
//	    Remember:  "language",
//	}, func(error) { core.Mount(root, app()) })
//
//	i18n.T("actions.save")                                // "Salvar"
//	i18n.T("app.welcome", i18n.Args{"name": "Augusto"})   // "Bem-vindo, Augusto"
//	i18n.T("cart.items", i18n.Args{"count": 3})           // "3 itens"
//	i18n.Text("actions.save")                             // follows i18n.Set
//	i18n.Set("es", nil)
//
// An application has one language at a time, so the package holds it: there
// is nothing to pass around. The package does not know the components: what
// they say and how they write dates comes from ui.SetLocale, which Changed
// is the place to call.
package i18n

import (
	"strconv"
	"strings"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/json"
	"github.com/soproui/sopro/reactive"
)

// Config says which languages an application has and where their texts are.
type Config struct {
	// Languages are the tags of the languages the application is written
	// in, such as "en" and "pt-BR". The first is the one used when the user
	// asks for none of them, and the one a text missing in another language
	// is taken from.
	Languages []string
	// Load asks for a catalog: the JSON of a language and, when namespace is
	// not "", of one part of the application. Files reads them from a
	// directory of the application.
	Load func(lang, namespace string, done func(text string, err error))
	// Remember is the key under which the choice of the user is kept in the
	// browser, with dom.StorageSet. Empty keeps nothing.
	Remember string
	// Initial is a language asked for in this visit by other means, such
	// as the address of the page. When the application has it, it is the
	// language Start chooses, and it is not kept as the choice of the user:
	// a link someone shared does not change what they prefer.
	Initial string
	// Changed is called when the language changes, and once at the start,
	// before any text on screen follows: the place to call ui.SetLocale.
	Changed func(lang string)
}

// Args are the values put in a text where it says {name}. A value is a
// string or an int. The value called "count" also chooses between the
// forms of a text that has a plural.
type Args map[string]any

// Plurals says which form of a text a count takes in a language: "one" or
// "other", and for the languages that have them "zero", "two", "few" and
// "many". A language is looked up by its tag and then by the part before
// the "-". Languages that are not here take "one" for 1 and "other" for the
// rest, as English and Spanish do.
var Plurals = map[string]func(n int) string{
	// Portuguese and French say "one" for 0 too: "0 item".
	"pt": oneUpToOne,
	"fr": oneUpToOne,
}

func oneUpToOne(n int) string {
	if n == 0 || n == 1 {
		return "one"
	}
	return "other"
}

// Missing, when set, is called for a key that no catalog has: a place to
// log what is not translated while developing.
var Missing func(lang, key string)

var (
	config   Config
	language = reactive.NewSignal("")
	// texts counts the changes of what a key may give: another language,
	// or more texts of the same one. It is what a Text follows.
	texts = reactive.NewSignal(0)
	// catalogs holds the texts loaded, by language and then by key. The
	// key of a text of a namespace starts with the namespace and a ":".
	catalogs = map[string]map[string]string{}
	// loaded says which files were read, as "lang/namespace".
	loaded = map[string]bool{}
	// needed are the namespaces the application asked for, which follow a
	// change of language.
	needed []string
	// asked counts the calls to Set: only the last one takes effect.
	asked int
	// target is the language asked for last, which is the one in use
	// once its texts arrived.
	target string
)

// Start chooses the language and loads its texts, then calls ready: the
// moment to build the interface. The language is Config.Initial, when the
// application has it; or the one the user chose before, if Remember is
// set; or the first of the languages of the browser that the application
// has; or the first of Config.Languages.
//
// ready gets an error when a catalog could not be loaded. The application
// can still be shown: texts come from the catalogs that did load, and a
// text found in none is shown as its key.
func Start(c Config, ready func(error)) {
	config = c
	catalogs, loaded, needed = map[string]map[string]string{}, map[string]bool{}, nil
	lang := ""
	if c.Initial != "" {
		lang = Match([]string{c.Initial}, c.Languages)
	}
	if lang == "" && c.Remember != "" {
		if kept, ok := dom.StorageGet(c.Remember); ok {
			lang = Match([]string{kept}, c.Languages)
		}
	}
	if lang == "" {
		lang = Match(dom.Languages(), c.Languages)
	}
	if lang == "" && len(c.Languages) > 0 {
		lang = c.Languages[0]
	}
	change(lang, false, ready)
}

// Language is the language in use, as a value to follow: what is built
// with core.Switch on it is built again when the language changes.
func Language() reactive.Value[string] { return language }

// Languages are the languages of the application, as given to Start.
func Languages() []string { return config.Languages }

// Set changes the language: it loads the texts of lang, and of the
// namespaces in use, and then every Text on screen follows. The choice is
// kept if Remember is set. done, which may be nil, is called at the end,
// with an error when the texts could not be loaded or the application does
// not have the language; the language is then the one it was.
func Set(lang string, done func(error)) {
	found := Match([]string{lang}, config.Languages)
	if found == "" {
		if done != nil {
			done(unknownError(lang))
		}
		return
	}
	change(found, true, done)
}

type unknownError string

func (e unknownError) Error() string { return "i18n: the application has no language " + string(e) }

// change loads what lang needs and makes it the language.
func change(lang string, remember bool, done func(error)) {
	asked++
	mine := asked
	target = lang
	var files [][2]string
	add := func(l, ns string) {
		if l != "" && !loaded[l+"/"+ns] {
			files = append(files, [2]string{l, ns})
		}
	}
	fallback := ""
	if len(config.Languages) > 0 && config.Languages[0] != lang {
		fallback = config.Languages[0]
	}
	for _, ns := range append([]string{""}, needed...) {
		add(lang, ns)
		add(fallback, ns)
	}
	load(files, func(err error, failed map[string]bool) {
		if mine != asked {
			return // another language was asked for meanwhile
		}
		// Without its own texts a language is not shown, when there is
		// another to stay in; at the start there is none.
		if failed[lang] && language.Get() != "" {
			if done != nil {
				done(err)
			}
			return
		}
		if remember && config.Remember != "" {
			dom.StorageSet(config.Remember, lang)
		}
		dom.Root().SetAttr("lang", lang)
		if config.Changed != nil {
			config.Changed(lang)
		}
		// What is built by language is built first; then the texts that
		// stayed on screen read theirs again, which they also do when the
		// language is the same and has more texts.
		language.Set(lang)
		texts.Set(texts.Get() + 1)
		if done != nil {
			done(err)
		}
	})
}

// load reads the files, one after the other, and then calls done with the
// first error and the languages that have a file that failed.
func load(files [][2]string, done func(err error, failed map[string]bool)) {
	var first error
	failed := map[string]bool{}
	var next func(i int)
	next = func(i int) {
		if i == len(files) {
			done(first, failed)
			return
		}
		lang, ns := files[i][0], files[i][1]
		if config.Load == nil || loaded[lang+"/"+ns] {
			next(i + 1)
			return
		}
		config.Load(lang, ns, func(text string, err error) {
			if err == nil {
				err = Add(lang, ns, text)
			}
			if err != nil {
				failed[lang] = true
				if first == nil {
					first = err
				}
			} else {
				loaded[lang+"/"+ns] = true
			}
			next(i + 1)
		})
	}
	next(0)
}

// Need loads a namespace: the texts of one part of an application, kept in
// a file of their own so that they are asked for only when that part is
// opened. Its keys are written with the namespace and a ":" in front, as in
// T("orders:title"). done is called when the texts are there, or with the
// error; from then on the namespace follows the changes of language.
func Need(namespace string, done func(error)) {
	for _, ns := range needed {
		if ns == namespace {
			namespace = ""
		}
	}
	if namespace != "" {
		needed = append(needed, namespace)
	}
	// For the language that is on its way, when one is: asking for a part
	// of the texts does not take the place of a change of language.
	lang := target
	if lang == "" {
		lang = language.Get()
	}
	var files [][2]string
	for _, ns := range needed {
		for _, l := range []string{lang, config.Languages[0]} {
			if !loaded[l+"/"+ns] && (len(files) == 0 || files[len(files)-1] != [2]string{l, ns}) {
				files = append(files, [2]string{l, ns})
			}
		}
	}
	load(files, func(err error, _ map[string]bool) {
		texts.Set(texts.Get() + 1)
		if done != nil {
			done(err)
		}
	})
}

// Add puts the texts of a catalog, given as JSON, among those of a
// language: what Start, Set and Need do with what Load brings. Call it
// directly for texts that come with the program instead of from a file. A
// text already there is replaced.
func Add(lang, namespace, text string) error {
	into := catalogs[lang]
	if into == nil {
		into = map[string]string{}
		catalogs[lang] = into
	}
	prefix := ""
	if namespace != "" {
		prefix = namespace + ":"
	}
	d := json.NewDecoder(text)
	read(d, prefix, into)
	return d.Err()
}

// read puts the members of an object in the catalog: a text under its key,
// and the members of an object inside under the key of the object, a "."
// and their own.
func read(d *json.Decoder, prefix string, into map[string]string) {
	d.Object(func(key string) {
		if d.IsObject() {
			read(d, prefix+key+".", into)
		} else {
			into[prefix+key] = d.String()
		}
	})
}

// Find returns the text of a key in the language in use or, when it is
// not there, in the first language of the application, and whether there
// is one. The text is as the catalog has it, with nothing put in it.
func Find(key string) (string, bool) {
	lang := language.Get()
	if text, ok := catalogs[lang][key]; ok {
		return text, true
	}
	if len(config.Languages) > 0 && config.Languages[0] != lang {
		if text, ok := catalogs[config.Languages[0]][key]; ok {
			return text, true
		}
	}
	return "", false
}

// T returns the text of a key in the language in use, with the values of
// args where the text says {name}. A text missing in the language comes
// from the first language of the application, and one missing there too is
// the key itself, so that what is not translated shows on the screen.
//
// When args has a "count" and the key holds the forms of a plural ("one",
// "other", …), the form of the count in the language is the text. A form
// "zero" is used for 0 in any language that has it written. The forms of
// the first language are used only for a key the language does not have.
//
// T reads the language at the moment it is called. For a text that follows
// a change of language while it is on screen, use Text or Bind.
func T(key string, args ...Args) string {
	var values Args
	if len(args) > 0 {
		values = args[0]
	}
	text, ok := Find(key)
	if !ok {
		if n, counted := values["count"].(int); counted {
			text, ok = form(key, n)
		}
	}
	if !ok {
		if Missing != nil {
			Missing(language.Get(), key)
		}
		return key
	}
	if len(values) == 0 || strings.IndexByte(text, '{') < 0 {
		return text
	}
	return fill(text, values)
}

// form finds the form of a plural for a count: among the texts of the
// language in use, by its rule, and only when it has none there among
// those of the first language, by the rule of that one.
func form(key string, n int) (string, bool) {
	lang := language.Get()
	if text, ok := formIn(lang, key, n); ok {
		return text, true
	}
	if len(config.Languages) > 0 && config.Languages[0] != lang {
		return formIn(config.Languages[0], key, n)
	}
	return "", false
}

func formIn(lang, key string, n int) (string, bool) {
	texts := catalogs[lang]
	if n == 0 {
		if text, ok := texts[key+".zero"]; ok {
			return text, true
		}
	}
	rule := Plurals[lang]
	if rule == nil {
		if cut := strings.IndexByte(lang, '-'); cut > 0 {
			rule = Plurals[lang[:cut]]
		}
	}
	which := "other"
	if rule != nil {
		which = rule(n)
	} else if n == 1 {
		which = "one"
	}
	if text, ok := texts[key+"."+which]; ok {
		return text, true
	}
	text, ok := texts[key+".other"]
	return text, ok
}

// fill puts the values in a text. A name between braces that is not among
// the values is left as it is written.
func fill(text string, values Args) string {
	var b strings.Builder
	for {
		open := strings.IndexByte(text, '{')
		if open < 0 {
			break
		}
		end := strings.IndexByte(text[open:], '}')
		if end < 0 {
			break
		}
		end += open
		b.WriteString(text[:open])
		switch v := values[text[open+1:end]].(type) {
		case string:
			b.WriteString(v)
		case int:
			b.WriteString(strconv.Itoa(v))
		default:
			b.WriteString(text[open : end+1])
		}
		text = text[end+1:]
	}
	b.WriteString(text)
	return b.String()
}

// Bind returns the text of a key as a value that follows the language,
// for what takes a value: an attribute, a label, a title. It lives as long
// as the scope.
func Bind(sc *reactive.Scope, key string, args ...Args) reactive.Value[string] {
	return reactive.NewComputed(sc, func() string { return T(key, args...) }, texts)
}

// Text returns a component that shows the text of a key and changes it,
// in place, when the language changes: nothing around it is built again.
func Text(key string, args ...Args) core.Component { return &textEl{key, args} }

type textEl struct {
	key  string
	args []Args
}

// Mount implements core.Component.
//
//go:noinline
func (t *textEl) Mount(ctx *core.Context) dom.Node {
	n := dom.TextNode(T(t.key, t.args...))
	first := true
	reactive.NewEffect(ctx.Scope(), func() {
		if first {
			first = false
			return
		}
		n.SetText(T(t.key, t.args...))
	}, texts)
	return n
}

// Match returns the first of the languages wanted that the application
// has, as the application writes it, or "". A language is found by its
// whole tag, whatever the case, and then by the part before the "-": "pt"
// and "pt-PT" both find "pt-BR" when that is the Portuguese there is.
func Match(wanted, have []string) string {
	for _, w := range wanted {
		for _, h := range have {
			if strings.EqualFold(w, h) {
				return h
			}
		}
		base := primary(w)
		for _, h := range have {
			if strings.EqualFold(base, primary(h)) {
				return h
			}
		}
	}
	return ""
}

func primary(tag string) string {
	if cut := strings.IndexAny(tag, "-_"); cut > 0 {
		return tag[:cut]
	}
	return tag
}

// Files returns a Load that reads the catalogs from a directory of the
// application, usually in static: dir/pt-BR.json for a language and
// dir/pt-BR/orders.json for the namespace "orders" in it.
func Files(dir string) func(lang, namespace string, done func(string, error)) {
	return func(lang, namespace string, done func(string, error)) {
		url := dir + "/" + lang
		if namespace != "" {
			url += "/" + namespace
		}
		dom.Fetch(dom.Request{URL: dom.Href(url + ".json")}, func(res dom.Response, err error) {
			if err == nil && (res.Status < 200 || res.Status > 299) {
				err = statusError{url + ".json", res.Status}
			}
			done(res.Body, err)
		})
	}
}

type statusError struct {
	file   string
	status int
}

func (e statusError) Error() string {
	return "i18n: " + e.file + ": status " + strconv.Itoa(e.status)
}
