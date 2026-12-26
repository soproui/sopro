// Package bridge holds the JavaScript that Sopro ships with every
// application. It is consumed by the build tooling, not by application code,
// so it never ends up inside the WebAssembly binary.
package bridge

import (
	"bytes"
	_ "embed"
	"slices"
)

// JS is the whole bootstrap script. Its contract: it runs after the
// compiler's wasm_exec.js, reads the application URL from its own data-wasm
// attribute, instantiates the module and starts it.
//
// Parts of it serve one feature each, between a line "// @when name" and a
// line "// @end". An application is given the script without the parts it
// does not use: see For.
//
//go:embed bridge.js
var JS []byte

// For returns the bootstrap script for the application compiled into
// binary, without its comments. A part marked "// @when name" is kept when the binary has one of
// the names in it, which are the names of the JavaScript helpers the part
// defines: both compilers drop the code that would call a helper the
// application never uses, and with it the name. parts names the parts kept
// whatever the binary has: those the build itself decides on.
func For(binary []byte, parts ...string) []byte {
	var out bytes.Buffer
	keep := true
	for _, line := range bytes.SplitAfter(JS, []byte("\n")) {
		mark := bytes.TrimSpace(line)
		if names, ok := bytes.CutPrefix(mark, []byte("// @when ")); ok {
			keep = false
			for _, name := range bytes.Fields(names) {
				keep = keep || bytes.Contains(binary, name) || slices.Contains(parts, string(name))
			}
			continue
		}
		if bytes.Equal(mark, []byte("// @end")) {
			keep = true
			continue
		}
		// The comments are for who reads the source: an application is
		// not sent them, nor the indentation.
		if keep && len(mark) > 0 && !bytes.HasPrefix(mark, []byte("//")) {
			out.Write(mark)
			out.WriteByte('\n')
		}
	}
	return out.Bytes()
}
