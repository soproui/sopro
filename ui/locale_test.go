package ui_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/soproui/sopro/locale/es"
	"github.com/soproui/sopro/locale/ptbr"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

func TestFold(t *testing.T) {
	for in, want := range map[string]string{
		"":             "",
		"plain text 1": "plain text 1",
		"São Paulo":    "sao paulo",
		"AÇÃO":         "acao",
		"Łódź":         "lodz",
		"Ærø":          "Æro", // no single base letter for Æ
		"日本 Ñandú":     "日本 nandu",
		"Straße":       "strase",
	} {
		if got := ui.Fold(in); got != want {
			t.Errorf("Fold(%q) = %q, want %q", in, got, want)
		}
	}
	if !ui.ContainsFold("Conceição da Barra", "CEICAO") || ui.ContainsFold("Barra", "barro") {
		t.Error("ContainsFold")
	}
}

func TestLocaleFormats(t *testing.T) {
	en, pt := &ui.English, &ptbr.Locale
	for _, c := range []struct{ got, want string }{
		{en.FormatDate("2026-03-21"), "2026-03-21"},
		{pt.FormatDate("2026-03-21"), "21/03/2026"},
		{pt.FormatDate(""), ""},
		{pt.FormatDate("not a date"), "not a date"},
		{pt.ParseDate("21/03/2026"), "2026-03-21"},
		{pt.ParseDate("31/02/2026"), ""},
		{en.FormatNumber(1234567), "1,234,567"},
		{pt.FormatNumber(-1234), "-1.234"},
		{en.FormatAmount(123450, 2), "1,234.50"},
		{pt.FormatAmount(5, 2), "0,05"},
		{pt.FormatAmount(-100000000, 2), "-1.000.000,00"},
	} {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}

// A locale with an empty text would show an unnamed button.
func TestTheLocalesAreComplete(t *testing.T) {
	for name, l := range map[string]ui.Locale{"ptbr": ptbr.Locale, "es": es.Locale} {
		v := reflect.ValueOf(l)
		for i := range v.NumField() {
			f, field := v.Field(i), v.Type().Field(i).Name
			switch f.Kind() {
			case reflect.String:
				// Spanish has no currency of its own: each country has one.
				if f.String() == "" && !(name == "es" && field == "Currency") {
					t.Errorf("%s: %s is empty", name, field)
				}
			case reflect.Func:
				if f.IsNil() {
					t.Errorf("%s: %s is nil", name, field)
				}
			}
		}
		if d := l.Date; d.Months[11] == "" || d.Weekdays[6] == "" || d.Open == "" || d.Previous == "" || d.Next == "" {
			t.Errorf("%s: the date names are incomplete", name)
		}
	}
	if w := es.Workspace; w.Unsaved == "" || w.CloseUnsaved == "" || w.UnsavedIn == nil || w.UnsavedCount == nil {
		t.Error("es: the texts of the workspace are incomplete")
	}
}

func TestSetLocaleChangesTheDefaults(t *testing.T) {
	ui.SetLocale(&ptbr.Locale)
	defer ui.SetLocale(nil)

	open := reactive.NewSignal(true)
	n := render(t, ui.ConfirmDialog(open, "Excluir?", func() {}))
	if text := n.Text(); !strings.Contains(text, "Confirmar") || !strings.Contains(text, "Cancelar") {
		t.Errorf("confirmation buttons: %q", text)
	}

	page := reactive.NewSignal(2)
	p := render(t, ui.Pagination(page, reactive.NewSignal(5)))
	if text := p.Text(); !strings.Contains(text, "Página 2 de 5") {
		t.Errorf("pagination: %q", text)
	}
	// One component can still say something else.
	q := render(t, ui.Pagination(page, reactive.NewSignal(5)).Labels("Pages", "Back", "Forward", func(a, b int) string { return "x" }))
	if text := q.Text(); strings.Contains(text, "Página") {
		t.Errorf("Labels must win over the locale: %q", text)
	}

	form := ui.NewForm()
	amount := ui.NewField[int64](form, "amount", 123450)
	c := ui.CurrencyInput(amount)
	if got := c.FormatAmount(123450); got != "1.234,50" {
		t.Errorf("currency separators: %q", got)
	}
	if text := render(t, c.Label("Valor")).Text(); !strings.Contains(text, "R$") {
		t.Errorf("currency symbol: %q", text)
	}

	if ui.CurrentLocale() != &ptbr.Locale {
		t.Error("CurrentLocale")
	}
	ui.SetLocale(nil)
	if ui.CurrentLocale() != &ui.English {
		t.Error("SetLocale(nil) must restore English")
	}
}
