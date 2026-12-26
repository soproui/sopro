//go:build js && wasm && !diag

package main

import "github.com/soproui/sopro/core"

// diagProbe is nothing in the tutor that is published: see diag_on.go.
func diagProbe() core.Component { return nil }
