package cssbundle

import (
	"slices"
	"strings"
	"testing"

	adminstyles "github.com/soproui/sopro/ui/admin/styles"
	"github.com/soproui/sopro/ui/styles"
)

const sheet = `/* File comment. */
:root { --x: 1; }

/* ---- Table ----
 * Notes. */
/* @when sopro-table sopro-sort */
.sopro-table { color: red; }

/* ---- Toast ---- */
/* @when sopro-toast */
.sopro-toast::after { content: "/* not a comment */ \" }"; }

/* ---- Always ---- */
  .x {
    color: blue;
  }
`

func TestSelectAndCompact(t *testing.T) {
	kept, names := Select(sheet, []byte("\x00asm...sopro-sort-mark..."))
	if !slices.Equal(names, []string{"base", "Table", "Always"}) {
		t.Fatalf("names = %v", names)
	}
	if strings.Contains(kept, "sopro-toast") || strings.Contains(kept, "@when") || !strings.Contains(kept, "Notes.") {
		t.Fatalf("kept = %s", kept)
	}
	if got, want := Compact(kept), ":root { --x: 1; }\n.sopro-table { color: red; }\n.x {\ncolor: blue;\n}\n"; got != want {
		t.Fatalf("Compact = %q, want %q", got, want)
	}
	all, _ := Select(sheet, []byte("sopro-toast"))
	if !strings.Contains(Compact(all), `content: "/* not a comment */ \" }";`) {
		t.Fatalf("strings must survive: %s", Compact(all))
	}
	if Compact("a{} /* open") != "a{}\n" {
		t.Fatal("an unterminated comment runs to the end")
	}
}

// A section with several conditions: each is for the rules that follow it.
func TestSeveralConditionsInASection(t *testing.T) {
	const menus = `/* ---- Menus ----
 * Notes. */
/* @when sopro-separator */
.sopro-separator { height: 1px; }
/* A comment between rules. */
/* @when sopro-context */
.sopro-context { position: fixed; }
/* @when sopro-menubar */
.sopro-menubar { display: flex; }
`
	for binary, want := range map[string]string{
		"sopro-context":                 ".sopro-context { position: fixed; }\n",
		"sopro-separator sopro-menubar": ".sopro-separator { height: 1px; }\n.sopro-menubar { display: flex; }\n",
		"nothing":                       "",
	} {
		kept, _ := Select(menus, []byte(binary))
		if got := Compact(kept); got != want {
			t.Errorf("with %q: got %q, want %q", binary, got, want)
		}
	}
}

// Every class a real stylesheet section styles must be reachable through
// its @when list, or the section could be dropped while still needed.
func TestRealStylesheetsAreWellFormed(t *testing.T) {
	for name, css := range map[string]string{"ui": string(styles.UI), "admin": string(adminstyles.Admin)} {
		sections := Parse(css)
		if len(sections) < 5 {
			t.Fatalf("%s: only %d sections", name, len(sections))
		}
		conditional := 0
		for _, s := range sections {
			if len(s.When) == 0 {
				continue
			}
			conditional++
			for _, class := range s.When {
				if !strings.HasPrefix(class, "sopro-") {
					t.Errorf("%s/%s: marker %q is not a sopro class", name, s.Name, class)
				}
				if !strings.Contains(s.CSS, "."+class) {
					t.Errorf("%s/%s: marker %q is not styled by the section", name, s.Name, class)
				}
			}
		}
		if conditional < 4 {
			t.Errorf("%s: only %d conditional sections", name, conditional)
		}
		if full, _ := Select(css, []byte(css)); Compact(full) != Compact(strings.Join(func() []string {
			var parts []string
			for _, s := range sections {
				parts = append(parts, s.CSS)
			}
			return parts
		}(), "")) {
			t.Errorf("%s: selecting everything must keep everything", name)
		}
	}
}
