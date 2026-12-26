package bridge

import (
	"bytes"
	"testing"
)

func TestForKeepsWhatTheBinaryNames(t *testing.T) {
	all := For(JS) // a "binary" that names everything
	none := For([]byte("\x00asm"))
	if bytes.Contains(all, []byte("@when")) || bytes.Contains(all, []byte("@end")) {
		t.Fatal("the marks are not part of the script")
	}
	for _, helper := range []string{"soproStore", "soproHistory", "soproFetch", "soproUpload", "soproSave", "soproAnchor"} {
		if !bytes.Contains(all, []byte("globalThis."+helper+" =")) {
			t.Errorf("%s is missing from the whole script", helper)
		}
		if bytes.Contains(none, []byte(helper)) {
			t.Errorf("%s is in the script of an application that does not use it", helper)
		}
		only := For([]byte("..." + helper + "..."))
		if !bytes.Contains(only, []byte("globalThis."+helper+" =")) || len(only) <= len(none) || len(only) >= len(all) {
			t.Errorf("%s alone: %d bytes, between %d and %d expected", helper, len(only), len(none), len(all))
		}
	}
	// What starts the application is always there.
	for _, part := range []string{"new Go()", "globalThis.soproDom =", "go.run(instance)"} {
		if !bytes.Contains(none, []byte(part)) {
			t.Errorf("%q must be in every script", part)
		}
	}
}
