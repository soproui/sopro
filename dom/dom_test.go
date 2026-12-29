package dom_test

import (
	"testing"

	"github.com/soproui/sopro/dom"
)

func TestStorage(t *testing.T) {
	dom.Reset()
	if v, ok := dom.StorageGet("theme"); ok || v != "" {
		t.Fatalf("missing key = %q, %v", v, ok)
	}
	if !dom.StorageSet("theme", "dark") {
		t.Fatal("StorageSet reported failure")
	}
	if v, ok := dom.StorageGet("theme"); !ok || v != "dark" {
		t.Fatalf("stored key = %q, %v", v, ok)
	}
	dom.Reset()
	if _, ok := dom.StorageGet("theme"); ok {
		t.Fatal("Reset kept the stored value")
	}
}

func TestCookieTimeAndFile(t *testing.T) {
	dom.Reset()
	dom.SetCookies("a=1; XSRF-TOKEN=ab%2Bc%3D+x; bad=%zz")
	for name, want := range map[string]string{"a": "1", "XSRF-TOKEN": "ab+c=+x", "bad": "%zz"} {
		if got, ok := dom.Cookie(name); !ok || got != want {
			t.Errorf("%s = %q, %v", name, got, ok)
		}
	}
	if _, ok := dom.Cookie("XSRF"); ok {
		t.Error("part of a name is not a name")
	}
	latin := dom.NewFile("a.csv", "text/csv", "Jos\xe9")
	latin.Text(func(text string, err error) {
		if err != dom.ErrEncoding || text != "" {
			t.Errorf("text = %q, %v", text, err)
		}
	})
	latin.TextAs("windows-1252", func(text string, err error) {
		if err != nil || text != "José" {
			t.Errorf("text = %q, %v", text, err)
		}
	})
	latin.Bytes(func(data []byte, err error) {
		if err != nil || len(data) != 4 {
			t.Errorf("bytes = %v, %v", data, err)
		}
	})
}
