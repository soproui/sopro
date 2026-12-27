package admin_test

import (
	"testing"

	"github.com/soproui/sopro/core"
	"github.com/soproui/sopro/dom"
	"github.com/soproui/sopro/html"
	"github.com/soproui/sopro/ui/admin"
)

func TestHardeningWorkspaceCloseEagerlyMountsFirstTab(t *testing.T) {
	dom.Reset()
	ws := admin.NewWorkspace()
	mounted0 := 0
	ws.Pin("home", "Home", func() core.Component { mounted0++; return html.Text("home") })
	ws.Open("a", "A", func() core.Component { return html.Text("a") })
	ws.Open("b", "B", func() core.Component { return html.Text("b") })
	ws.Select("a")

	h := core.Mount(dom.Body(), admin.WorkspaceTabs(ws))
	defer h.Unmount()

	ws.Close("a")
	if mounted0 != 0 {
		t.Fatalf("Workspace.Close mounted never-visited 'home' (%d time)", mounted0)
	}
}
