scenario(async () => {
  const readyMs = await ready("count");
  a11ySelfTest();
  await policyHolds();
  a11y("start");
  const count = q("count"), increment = q("increment");
  equal(count.textContent, "0", "initial count");

  const records = mutationsDuring(document.getElementById("app"), () => {
    for (let i = 0; i < 3; i++) increment.click();
  });
  equal(count.textContent, "3", "count after 3 clicks");
  assert(q("count") === count, "the value element was patched, not replaced");
  assert(records.every((r) => count.contains(r.target)), "every mutation is inside the count element");

  // The HBox lays its children out in a row, 8px apart.
  const a = count.getBoundingClientRect(), b = increment.getBoundingClientRect();
  assert(b.left >= a.right && Math.abs(b.left - a.right - 8) < 0.5, "children are in a row with an 8px gap");

  const clicks = 2000;
  const clickMeanUs = meanMicros(clicks, () => increment.click());
  equal(count.textContent, String(3 + clicks), "count after timed clicks");
  return { readyMs, clicks, clickMeanUs };
});
