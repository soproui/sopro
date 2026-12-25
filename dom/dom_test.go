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
