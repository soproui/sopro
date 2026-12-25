// The widget suite: drives benchmarks/widgets, screens built with the ui
// package as an application would build them.
const shown = () => q("stage").dataset.view;
const show = (view) => { click("show-" + view); expect(shown() === view, "showing " + view); };
const inputs = () => q("stage").querySelectorAll("input, select, textarea").length;
const gridRows = () => q("stage").querySelectorAll("tbody > tr").length;
// With virtual rows only the ones in view exist.
const liveRows = () => q("stage").querySelectorAll("tbody.sopro-datagrid-row").length;
const firstRow = () => q("stage").querySelector("tbody.sopro-datagrid-row td").textContent;
const few = (what) => expect(liveRows() > 0 && liveRows() < 60, what + ": " + liveRows() + " rows exist");
// A scroll event is sent by the browser on the next frame; sending it here
// keeps the work inside what is timed.
const scrollGrid = (top) => {
  const box = q("stage").querySelector(".sopro-datagrid--virtual");
  box.scrollTop = top;
  box.dispatchEvent(new Event("scroll"));
};
const type = (value) => {
  const el = q("stage").querySelector("input[type=text]");
  el.value = value;
  el.dispatchEvent(new Event("input", { bubbles: true }));
};

const scenarios = {
  mountForm30: [() => show("none"), () => click("show-form30"), () => expect(inputs() === 30, "30 controls")],
  unmountForm30: [() => show("form30"), () => click("show-none"), () => expect(inputs() === 0, "no controls")],
  mountForm100: [() => show("none"), () => click("show-form100"), () => expect(inputs() === 100, "100 controls")],
  unmountForm100: [() => show("form100"), () => click("show-none"), () => expect(inputs() === 0, "no controls")],
  typeInForm100: [() => show("form100"), () => type("a" + Math.random()), () => expect(inputs() === 100, "100 controls")],
  validateForm100: [() => { show("none"); show("form100"); }, () => click("validate"), () => expect(q("stage").querySelectorAll("[aria-invalid=true]").length > 0, "messages shown")],
  mountGrid1000: [() => show("none"), () => click("show-grid1000"), () => expect(gridRows() === 1000, "1000 rows")],
  unmountGrid1000: [() => show("grid1000"), () => click("show-none"), () => expect(gridRows() === 0, "no rows")],
  sortGrid1000: [() => show("grid1000"), () => click("reverse"), () => expect(gridRows() === 1000, "1000 rows")],
  selectAllGrid1000: [() => show("grid1000"), () => click("select-all"), () => expect(gridRows() === 1000, "1000 rows")],
  mountVirtualGrid1000: [() => show("none"), () => click("show-vgrid1000"), () => few("1,000 virtual")],
  mountVirtualGrid10000: [() => show("none"), () => click("show-vgrid10000"), () => few("10,000 virtual")],
  unmountVirtualGrid10000: [() => show("vgrid10000"), () => click("show-none"), () => expect(liveRows() === 0, "no rows")],
  sortVirtualGrid10000: [() => show("vgrid10000"), () => click("reverse"), () => few("10,000 reversed")],
  selectAllVirtualGrid10000: [() => show("vgrid10000"), () => click("select-all"), () => few("10,000 selected")],
  // A page down: every row in view is replaced.
  scrollVirtualGrid10000: [() => { show("none"); show("vgrid10000"); }, () => scrollGrid(40 * 5000), () => expect(firstRow() !== "#1", "other rows in view")],
  // One row down: one row is built and one removed.
  stepVirtualGrid10000: [() => { show("none"); show("vgrid10000"); scrollGrid(40 * 100); }, () => scrollGrid(40 * 101), () => few("one row down")],
  mountGrid50: [() => show("none"), () => click("show-grid50"), () => expect(gridRows() === 50, "50 rows")],
  // What a user does all day: leave a list for a form and come back.
  navigateGrid50ToForm30: [() => show("grid50"), () => click("show-form30"), () => expect(inputs() === 30, "30 controls")],
  navigateForm30ToGrid50: [() => show("form30"), () => click("show-grid50"), () => expect(gridRows() === 50, "50 rows")],
};

report(async () => {
  const samples = await measure("controls", scenarios);

  // What each screen keeps alive while it is shown.
  const counts = {};
  show("none");
  const base = probe();
  for (const view of ["form30", "form100", "grid50", "grid1000", "vgrid1000", "vgrid10000"]) {
    show(view);
    const p = probe();
    counts[view] = {
      nodes: q("stage").querySelectorAll("*").length,
      callbacks: p.callbacks - base.callbacks,
      heapKB: Math.round((p.heap - base.heap) / 1024),
    };
  }
  show("none");

  const growth = growthOf(() => { show("form30"); show("grid50"); show("form100"); show("none"); });
  return { samples, counts, growth, atRest: await atRest() };
});
