package conventions

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"

	"github.com/soproui/sopro/ui"
)

// A variant is a class made of the name of the widget and that of the
// variant, so one without a rule in the style sheet compiles and draws the
// default. Every widget that takes a state has a rule for each.
func TestEveryVariantHasAStyle(t *testing.T) {
	css, err := os.ReadFile(filepath.Join("..", "..", "ui", "styles", "ui.css"))
	if err != nil {
		t.Fatal(err)
	}
	states := []ui.Variant{ui.Danger, ui.Success, ui.Warning, ui.Info}
	for _, widget := range []string{"btn", "btn--tone", "badge", "chip", "dot", "alert", "toast", "avatar", "progress"} {
		for _, v := range states {
			class := ".sopro-" + widget + "--" + string(v)
			if widget == "btn--tone" {
				class = ".sopro-btn--tone-" + string(v)
			}
			if !regexp.MustCompile(regexp.QuoteMeta(class) + `[\s,.:){]`).Match(css) {
				t.Errorf("ui.css has no rule for %s", class)
			}
		}
	}
}
