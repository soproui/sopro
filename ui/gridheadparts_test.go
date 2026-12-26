package ui

import "testing"

// A filter read back from its text says the same thing when written again.
func TestFiltersSurviveTheirParts(t *testing.T) {
	for _, c := range []struct {
		kind                      int
		text, cond, first, second string
	}{
		{filterByText, "ana", "", "ana", ""},
		{filterByText, "^ana", "^", "ana", ""},
		{filterByText, "$son", "$", "son", ""},
		{filterByText, "=Ana Souza", "=", "Ana Souza", ""},
		{filterByText, "!test", "!", "test", ""},
		{filterByText, "=", "", "=", ""},
		{filterByNumber, "120", "=", "120", ""},
		{filterByNumber, ">=100", ">=", "100", ""},
		{filterByNumber, "<50", "<", "50", ""},
		{filterByNumber, "100..200", "..", "100", "200"},
		{filterByChoice, "Porto", "", "Porto", ""},
	} {
		cond, first, second := splitFilter(c.kind, c.text)
		if cond != c.cond || first != c.first || second != c.second {
			t.Errorf("splitFilter(%q) = %q, %q, %q", c.text, cond, first, second)
		}
		if got := joinFilter(c.kind, cond, first, second); got != c.text {
			t.Errorf("joinFilter of %q = %q", c.text, got)
		}
	}
	if got := joinFilter(filterByText, "^", "", ""); got != "" {
		t.Errorf("a condition without a value filters nothing: %q", got)
	}
	if got := joinFilter(filterByNumber, "..", "100", ""); got != ">=100" {
		t.Errorf("between with one end = %q", got)
	}
}
