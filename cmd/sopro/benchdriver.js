// The engine suite: drives benchmarks/app, a keyed list built with core,
// html and reactive only.
const count = () => q("rows").children.length;
const scenarios = {
  // Each entry: [setup, measured action, check].
  create1000: [() => click("clear"), () => click("create"), () => expect(count() === 1000, "1000 rows")],
  replace1000: [() => click("create"), () => click("create"), () => expect(count() === 1000, "1000 rows")],
  append1000: [() => { click("clear"); click("create"); }, () => click("append"), () => expect(count() === 2000, "2000 rows")],
  updateEvery10th: [() => click("create"), () => click("update-tenth"), () => expect(q("rows").children[0].textContent.includes("!"), "label updated")],
  swapRows: [() => click("create"), () => click("swap"), () => expect(count() === 1000, "1000 rows")],
  removeRow: [() => click("create"), () => click("remove"), () => expect(count() === 999, "999 rows")],
  clear1000: [() => click("create"), () => click("clear"), () => expect(count() === 0, "no rows")],
  mount100Rows: [() => { if (q("cycle")) click("toggle"); }, () => click("toggle"), () => expect(q("cycle").children.length === 100, "100 rows")],
  unmount100Rows: [() => { if (!q("cycle")) click("toggle"); }, () => click("toggle"), () => expect(!q("cycle"), "unmounted")],
};

report(async () => {
  const samples = await measure("controls", scenarios);

  // One cell: too fast to time alone, so the mean of many.
  click("create");
  const n = 1000;
  const total = time(() => { for (let i = 0; i < n; i++) click("update-one"); });
  samples.updateOneCellMean = [total / n];
  click("clear");

  // Growth under repetition: the same work, many times, should not keep
  // adding listeners or memory.
  const growth = growthOf(() => { click("create"); click("clear"); click("toggle"); click("toggle"); });
  return { samples, growth, atRest: await atRest() };
});
