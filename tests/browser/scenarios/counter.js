scenario(async () => {
  const readyMs = await ready("count");
  const app = document.getElementById("app");
  const count = q("count"), increment = q("increment");
  const toggle = q("toggle"), diag = q("diag");
  equal(count.textContent, "0", "initial count");

  // A click patches only the counter text: no other node is touched, no node
  // is replaced and no network request is made.
  const requestsBefore = performance.getEntriesByType("resource").length;
  const records = mutationsDuring(app, () => {
    for (let i = 0; i < 3; i++) increment.click();
  });
  equal(count.textContent, "3", "count after 3 clicks");
  assert(q("count") === count && q("increment") === increment, "nodes kept their identity");
  equal(records.length, 3, "mutations for 3 clicks");
  assert(
    records.every((r) => r.target === count || r.target.parentNode === count),
    "every mutation is inside the count element",
  );
  equal(performance.getEntriesByType("resource").length, requestsBefore,
    "network requests after local clicks");

  // Latency of click -> handler -> signal -> DOM patch (synchronous).
  const clicks = 2000;
  const clickMeanUs = meanMicros(clicks, () => increment.click());
  equal(count.textContent, String(3 + clicks), "count after timed clicks");

  // Unmount releases the listener; repeated cycles do not accumulate; a
  // remount starts from fresh state.
  equal(diag.textContent, "callbacks=2", "callbacks while mounted");
  toggle.click();
  assert(!q("count"), "counter removed from the DOM on unmount");
  equal(diag.textContent, "callbacks=1", "callbacks after unmount");
  const mountCycles = 500;
  for (let i = 0; i < mountCycles; i++) {
    toggle.click();
    toggle.click();
  }
  equal(diag.textContent, "callbacks=1", "callbacks after mount cycles");
  toggle.click();
  equal(diag.textContent, "callbacks=2", "callbacks after remount");
  equal(q("count").textContent, "0", "remounted counter state");
  q("increment").click();
  equal(q("count").textContent, "1", "remounted counter responds");

  return { readyMs, clicks, clickMeanUs, mountCycles };
});
