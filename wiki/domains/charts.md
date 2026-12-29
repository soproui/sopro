---
type: domain
title: "Charts"
status: active
aliases:
  - chart
  - radar
  - donut
  - sparkline
  - gráfico
code_paths:
  - ui/chart
  - docs/site/comp_chart.go
updated: 2026-12-27
reviewed_sources:
  - "docs/site/comp_chart.go@44f34fe4886c"
  - "ui/chart@6cb9e8e82739"
verified_at: 2026-12-28
---

# Charts

Package `ui/chart`, which stands on `core` and `html` and does not import `ui`, new in v0.4.3: `Line`, `Bar`, `Pie`, `Radar` and `Spark`, drawn as SVG by Go. Why it is not a library: [[decisions/charts-are-svg-built-in-go]].

## How it works

- The drawing uses `viewBox="0 0 1000 1000"` stretched over the plot, with whole-number coordinates and no float formatting. Labels, dots and the readout are HTML placed by percent.
- Each series is one path bound to its values: `chart.Of(name, signal)`, and `chart.Push(signal, value, keep)` adds a reading and drops the oldest. `ui.Every(scope, ms, fn)` repeats a reading while the page is in sight.
- The slices of a pie are circles with a dash, with no trigonometry; the radar uses `math`.
- `scale.go` picks round steps from 1, 1.5, 2, 2.5, 3, 4, 5 and 10.
- Colors are `--sopro-chart-1` to `--sopro-chart-6`. Movement respects reduced motion.

- `Series.Color` takes a CSS color or a token; a pie keeps the colors of the theme. `AtLeast` sets the lowest top of the scale. `Window(n)` gives room for n points and puts the ones there are at the end. `Mount` works on a copy of the chart, or a second mount would read what the first had changed.

## Not there

Stacked areas, a line over bars, scatter, gauge, a second axis, zoom and a transition between values. A slice of a pie does not answer the keyboard; the list beside it is what there is.

## Evidence

- `ui/chart/chart_test.go`; page `docs/site/comp_chart.go`; the site scenario checks exact paths.
