// Package styles holds the stylesheet of package ui. It is imported by the
// build tooling, never by applications, so the CSS is shipped as a file and
// does not end up inside the WebAssembly binary.
package styles

import _ "embed"

// UI is the stylesheet required by package ui.
//
//go:embed ui.css
var UI []byte
