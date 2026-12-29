package chart

import (
	"strings"
	"testing"

	"github.com/soproui/sopro/reactive"
)

func TestWindowScaleAndColor(t *testing.T) {
	cpu := reactive.NewSignalFunc([]float64{2, 1}, nil)
	n := render(t, Line(Of("CPU", cpu).Color("var(--sopro-danger)")).Window(5).AtLeast(4).Labels("a", "b"))
	line := n.ByClass("sopro-chart-line")[0]
	if got := line.Attr("d"); got != "M750,500L1000,750" {
		t.Fatal(got)
	}
	if !strings.Contains(line.HTML(), "color: var(--sopro-danger)") {
		t.Fatal(line.HTML())
	}
	if got := n.ByClass("sopro-chart-x")[0].Text(); got != "ab" {
		t.Fatal(got)
	}
	if said := n.ByClass("sopro-chart-plot")[0].Attr("aria-label"); !strings.Contains(said, "1 (1 – 2)") {
		t.Fatal(said)
	}
	cpu.Set([]float64{9, 8, 8, 4, 4, 0, 8})
	if got := line.Attr("d"); got != "M0,0L250,500L500,500L750,1000L1000,0" {
		t.Fatal(got)
	}
}
