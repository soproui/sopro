// Package styles holds the stylesheet of package admin. It is imported by
// the build tooling, never by applications.
package styles

import _ "embed"

// Admin is the stylesheet required by package admin.
//
//go:embed admin.css
var Admin []byte
