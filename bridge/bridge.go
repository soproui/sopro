// Package bridge holds the JavaScript that Sopro ships with every
// application. It is consumed by the build tooling, not by application code,
// so it never ends up inside the WebAssembly binary.
package bridge

import _ "embed"

// JS is the bootstrap script. Its contract: it runs after the compiler's
// wasm_exec.js, reads the application URL from its own data-wasm attribute,
// instantiates the module and starts it.
//
//go:embed bridge.js
var JS []byte
