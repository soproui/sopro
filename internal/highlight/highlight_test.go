package highlight

import (
	"strings"
	"testing"
)

func join(tokens []Token) string {
	var b strings.Builder
	for _, t := range tokens {
		b.WriteString(t.Text)
	}
	return b.String()
}

// kinds lists the tokens that are not plain, as kind:text.
func kinds(tokens []Token) string {
	names := [...]string{"plain", "key", "str", "com", "num", "type", "func", "punct"}
	var out []string
	for _, t := range tokens {
		if t.Kind != Plain && t.Kind != Punct {
			out = append(out, names[t.Kind]+":"+t.Text)
		}
	}
	return strings.Join(out, " ")
}

var samples = map[string]string{
	Go:    "// Counter counts.\nfunc Counter() ui.Component {\n\tcount := reactive.NewSignal(0)\n\tvar s string = \"a \\\" b\" + `raw\nline` + string('x')\n\treturn ui.Text(s) /* done */\n}",
	JSON:  "{\n  \"actions\": {\"save\": \"Salvar\", \"n\": 1.5e3, \"ok\": true, \"none\": null}\n}",
	HTML:  "<!-- page -->\n<div class=\"a b\" data-x='1' hidden>Text &amp; more</div>\n<br/>",
	CSS:   "/* theme */\n:root, .card > a:hover {\n  --sopro-primary: #0f766e;\n  margin: -2px 1.5rem 50%;\n  font-family: \"Inter\", sans-serif;\n}\n@media (min-width: 640px) { #x { color: red; } }",
	Shell: "# install\n$ go install github.com/soproui/sopro/cmd/sopro@v0.3.0\nSOPRO_BROWSERS=chrome sopro build -o dist -title \"My app\" ./cmd/app | tee $LOG",
	SQL:   "-- the open orders\nSELECT id, total FROM orders WHERE status = 'open' AND total > 10.5 ORDER BY count(id) desc;",
	JS:    "// the bridge\nconst go = new Go();\nawait WebAssembly.instantiateStreaming(fetch(`app.wasm`), go.importObject); /* 1 */ let n = 0x1f;",
	Text:  "anything <b>at all</b> \"here\"",
}

func TestTheTokensAreTheSource(t *testing.T) {
	hostile := []string{"", "\"", "`", "'", "/*", "<!--", "<", "<a", "<a b=\"", "\\", "\"\\", "#", "é\"ü`", "\x00\xff", "1.", ".", "@", "--", "//"}
	for lang := range samples {
		for _, src := range append(hostile, samples[lang], samples[Go], samples[HTML], samples[CSS], samples[Shell]) {
			// Every prefix too: code is shown while it is being written.
			for cut := 0; cut <= len(src); cut++ {
				if got := join(Tokens(lang, src[:cut])); got != src[:cut] {
					t.Fatalf("%s: the tokens of %q are %q", lang, src[:cut], got)
				}
			}
		}
	}
	if got := join(Tokens("cobol", "MOVE A TO B.")); got != "MOVE A TO B." {
		t.Fatalf("a language that is not known is shown as it is: %q", got)
	}
}

func TestKinds(t *testing.T) {
	want := map[string]string{
		Go:    "com:// Counter counts. key:func func:Counter func:NewSignal num:0 key:var type:string str:\"a \\\" b\" str:`raw\nline` type:string str:'x' key:return func:Text com:/* done */",
		JSON:  "type:\"actions\" type:\"save\" str:\"Salvar\" type:\"n\" num:1.5e3 type:\"ok\" key:true type:\"none\" key:null",
		HTML:  "com:<!-- page --> func:div type:class str:\"a b\" type:data-x str:'1' type:hidden func:div func:br",
		CSS:   "com:/* theme */ func:root func:card func:a func:hover type:--sopro-primary num:#0f766e type:margin num:-2px num:1.5rem num:50% type:font-family str:\"Inter\" key:@media func:min-width num:640px func:x type:color",
		Shell: "com:# install func:go type:-o func:sopro",
		SQL:   "com:-- the open orders key:SELECT key:FROM key:WHERE str:'open' key:AND num:10.5 key:ORDER key:BY func:count key:desc",
		JS:    "com:// the bridge key:const key:new func:Go key:await func:instantiateStreaming func:fetch str:`app.wasm` com:/* 1 */ key:let num:0x1f",
	}
	for lang, expect := range want {
		got := kinds(Tokens(lang, samples[lang]))
		if lang == Shell {
			for _, piece := range strings.Fields(expect) {
				if !strings.Contains(got, piece) {
					t.Errorf("shell: %q is not among %s", piece, got)
				}
			}
			continue
		}
		if got != expect {
			t.Errorf("%s:\n got %s\nwant %s", lang, got, expect)
		}
	}
}

func TestShellTellsACommandFromItsWords(t *testing.T) {
	got := kinds(Tokens(Shell, "SOPRO_BROWSERS=chrome sopro build -o dist -title \"My app\" ./cmd/app | tee $LOG # done"))
	if got != "func:sopro type:-o type:-title str:\"My app\" func:tee num:$LOG com:# done" {
		t.Fatal(got)
	}
	if got := kinds(Tokens(Shell, "$ go test ./...\ncd app#1")); got != "func:go func:cd" {
		t.Fatal(got)
	}
}

func TestDetect(t *testing.T) {
	for src, want := range map[string]string{
		"sopro build -o dist":                             Shell,
		"\ngo install github.com/x/y@v1\n\nsopro new app": Shell,
		"$ cd hello":                               Shell,
		"<html lang=\"en\">":                       HTML,
		"{\n  \"a\": 1\n}":                         JSON,
		"count := reactive.NewSignal(0)":           Go,
		"ui.Button(\"Save\")":                      Go,
		":root {\n  --sopro-primary: #0f766e;\n}":  CSS,
		".card { padding: 12px; }":                 CSS,
		"router.Route(\"/\", home),":               Go,
		"type Theme struct {\n\tPrimary string\n}": Go,
		"": Text,
		"api.Timeout = 30 * time.Second // of every request; none when not set\n\nlist := []T{}": Go,
		"for _, c := range cs {\n\tuse(c);\n}":                                                   Go,
		"} else {\n\treturn x\n}":                                                                Go,
		"@media (min-width: 640px) {\n  .a { color: red; }\n}":                                   CSS,
		"dist/\n  index.html\n  assets/":                                                         Text,
	} {
		if got := Detect(src); got != want {
			t.Errorf("Detect(%q) = %s, want %s", src, got, want)
		}
	}
}
