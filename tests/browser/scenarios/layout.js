scenario(async () => {
  const readyMs = await ready("list");
  a11y("start");
  const app = document.getElementById("app");
  const list = q("list"), diag = q("diag");
  const rows = () => qa("row");
  const titles = () => rows().map((r) => q("title", r).textContent);
  const callbacks = () => Number(diag.textContent.replace("callbacks=", ""));
  const toolbarButtons = 5;

  equal(titles().join("|"), "Write the spec|Ship <b>less</b>|Measure everything", "initial rows");
  assert(!list.querySelector("b"), "markup in data is rendered as text");
  equal(callbacks(), toolbarButtons + 3 * 2, "initial callbacks");

  // ---- Layout ----
  const toolbar = q("toolbar");
  const tops = [...toolbar.querySelectorAll("button")].map((b) => b.getBoundingClientRect().top);
  assert(tops.every((t) => Math.abs(t - tops[0]) < 1), "HBox children share a row");
  equal(getComputedStyle(toolbar).columnGap, "8px", "HBox gap");
  // The diagnostics are pushed to the far end by the Spacer.
  assert(diag.getBoundingClientRect().right > toolbar.getBoundingClientRect().right - 2,
    "Spacer pushes the last child to the end");
  // Responsive properties must not leak from a container into nested ones.
  equal(getComputedStyle(q("metrics")).columnGap, "16px", "Grid gap");
  equal(getComputedStyle(q("wide")).columnGap, "0px", "nested box does not inherit the gap");
  equal(getComputedStyle(q("wide")).padding, "16px", "Padding");
  equal(getComputedStyle(app.firstElementChild).rowGap, "24px", "VBox gap");

  // Breakpoints, checked in real viewports of three widths.
  for (const [width, columns, wideSpan] of [[500, 1, 1], [700, 2, 1], [1100, 4, 2]]) {
    const frame = await loadAt(width, "metrics");
    const doc = frame.contentDocument, view = frame.contentWindow;
    const grid = q("metrics", doc);
    equal(view.getComputedStyle(grid).gridTemplateColumns.split(" ").length, columns,
      `grid columns at ${width}px`);
    const card = grid.firstElementChild.getBoundingClientRect().width;
    const wide = q("wide", doc).getBoundingClientRect().width;
    const expected = wideSpan * card + (wideSpan - 1) * 16;
    assert(Math.abs(wide - expected) < 1, `span at ${width}px: got ${wide}, want ${expected}`);
    assert(doc.documentElement.scrollWidth <= width, `no horizontal overflow at ${width}px`);
    frame.remove();
  }

  // ---- Row-local state and localized patches ----
  const [first, second, third] = rows();
  const doneRecords = mutationsDuring(app, () => q("done", first).click());
  assert(first.classList.contains("done"), "row is marked done");
  assert(doneRecords.length === 1 && doneRecords[0].target === first && doneRecords[0].type === "attributes",
    "marking a row done changes one attribute of that row only");

  // ---- Keyed list: reorder keeps nodes and their state ----
  q("reverse").click();
  let now = rows();
  assert(now[0] === third && now[1] === second && now[2] === first, "reverse moved the same nodes");
  assert(first.classList.contains("done"), "row state survived the move");

  // Same key, new value: only that row is re-rendered.
  q("rename").click();
  now = rows();
  equal(titles()[0], "Measure everything!", "renamed title");
  assert(now[0] !== third && now[1] === second && now[2] === first, "only the renamed row was replaced");

  // Append: existing rows untouched; the metric follows the list.
  const addRecords = mutationsDuring(list, () => q("add").click());
  now = rows();
  equal(now.length, 4, "rows after add");
  assert(now[1] === second && now[2] === first, "existing rows kept on append");
  assert(addRecords.every((r) => r.target === list && r.removedNodes.length === 0),
    "append only inserted into the list");
  equal(q("metrics").querySelector(".metric").textContent, "4", "task metric follows the list");

  // Remove through the row's own button releases the row's listeners.
  const before = callbacks();
  q("remove", second).click();
  assert(!second.isConnected && rows().length === 3, "row removed");
  equal(callbacks(), before - 2, "callbacks after removing a row");

  // ---- Conditional region ----
  q("toggle-metrics").click();
  assert(!q("metrics") && q("metrics-hidden"), "metrics replaced by the fallback");
  q("toggle-metrics").click();
  assert(q("metrics") && !q("metrics-hidden"), "metrics restored");
  equal(q("metrics").querySelector(".metric").textContent, "3", "restored metric is current");

  // ---- No leaks across list churn ----
  q("clear").click();
  equal(rows().length, 0, "rows after clear");
  equal(callbacks(), toolbarButtons, "callbacks with an empty list");
  const churnCycles = 20, rowsPerCycle = 50;
  const start = performance.now();
  for (let i = 0; i < churnCycles; i++) {
    for (let j = 0; j < rowsPerCycle; j++) q("add").click();
    equal(callbacks(), toolbarButtons + rowsPerCycle * 2, "callbacks with a full list");
    q("reverse").click();
    q("clear").click();
  }
  const churnMs = performance.now() - start;
  equal(callbacks(), toolbarButtons, "callbacks after list churn");
  equal(list.children.length, 0, "list is empty after churn");

  return { readyMs, churnCycles, rowsPerCycle, churnMs };
});
