package i18n_test

import (
	"testing"

	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/i18n"
)

func TestHardeningNeedCancelsInFlightSet(t *testing.T) {
	dom.Reset()
	pending := map[string]func(string, error){}
	i18n.Start(i18n.Config{
		Languages: []string{"en", "pt-BR"},
		Load: func(lang, ns string, done func(string, error)) {
			if lang == "en" && ns == "" {
				done(`{"hello":"Hello"}`, nil)
				return
			}
			pending[lang+"/"+ns] = done
		},
	}, nil)

	setDone := false
	i18n.Set("pt-BR", func(error) { setDone = true })
	i18n.Need("orders", nil)
	for _, k := range []string{"en/orders", "pt-BR/", "pt-BR/orders"} {
		if fn := pending[k]; fn != nil {
			fn(`{"ok":"ok"}`, nil)
		}
	}
	if !setDone || i18n.Language().Get() != "pt-BR" {
		t.Fatalf("Need cancelled Set('pt-BR'): setDone=%v lang=%q", setDone, i18n.Language().Get())
	}
}

func TestHardeningPluralZeroFallsBackToEnglishOverActiveLanguageOne(t *testing.T) {
	dom.Reset()
	i18n.Start(i18n.Config{
		Languages: []string{"en", "pt-BR"},
		Load: func(lang, _ string, done func(string, error)) {
			if lang == "en" {
				done(`{"items":{"zero":"No items","one":"{count} item","other":"{count} items"}}`, nil)
			} else {
				done(`{"items":{"one":"{count} item","other":"{count} itens"}}`, nil)
			}
		},
	}, nil)
	i18n.Set("pt-BR", nil)
	if got := i18n.T("items", i18n.Args{"count": 0}); got != "0 item" {
		t.Fatalf("got %q instead of '0 item'", got)
	}
}
