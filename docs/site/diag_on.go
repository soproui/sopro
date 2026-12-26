//go:build js && wasm && diag

package main

import (
	"runtime"
	"strconv"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/reactive"
	"github.com/soproui/sopro/ui"
)

// diagProbe is a hidden control that says how much memory the tutor holds
// on to. It exists only in a build with the tag diag, which is the one
// tests/browser measures with: go run ./cmd/sopro build -flags -tags=diag.
func diagProbe() core.Component {
	said := reactive.NewSignal("")
	probe := ui.Button("").Attr("data-testid", "diag").Attr("hidden", "").OnClick(func() {
		// The heap after a collection is what the application holds on to.
		var mem runtime.MemStats
		runtime.GC()
		runtime.Gosched() // what was collected and has a finalizer is let go of by another goroutine
		runtime.GC()
		runtime.ReadMemStats(&mem)
		said.Set("heap=" + strconv.Itoa(int(mem.HeapAlloc)) + " sys=" + strconv.Itoa(int(mem.Sys)))
	})
	probe.Element().Add(ui.TextValue(said))
	return probe
}
