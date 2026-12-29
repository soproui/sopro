package dom

import "testing"

func TestISOTime(t *testing.T) {
	for in, want := range map[string]string{"2026-03-01": "2026-03-01T00:00:00", "2026-03-01 10:20:30": "2026-03-01T10:20:30", "2026-03-01T10:20:30Z": "2026-03-01T10:20:30Z"} {
		if got := isoTime(in); got != want {
			t.Errorf("isoTime(%q) = %q", in, got)
		}
	}
}
