// The densities of the admin example under a finger: with none chosen a
// control has 44px, a density chosen by the application wins whatever the
// pointer, and going back to the automatic one gives 44px again. The same
// steps with a mouse, at the same width, are in admin.js and give 36px.
scenario(async () => {
  await ready("open-dialog");
  assert(matchMedia("(pointer: coarse)").matches, "this run has a coarse pointer");
  const button = q("open-dialog");
  const height = () => Math.round(button.getBoundingClientRect().height * 10) / 10;
  const root = () => document.documentElement.getAttribute("style") || "";
  equal(height(), 44, "no density chosen, coarse pointer");
  assert(!/--sopro-(density|control-base|primary)/.test(root()), "and no theme written on the document: " + root());
  for (const [name, want] of [["compact", 32], ["standard", 36], ["comfortable", 44]]) {
    q("density-" + name).click();
    assert(Math.abs(height() - want) < 0.1, `${name} is ${want}px whatever the pointer: ${height()}`);
    q("density-auto").click();
    equal(height(), 44, `after ${name}, the automatic density is the one of the device again`);
    assert(!/--sopro-density|--sopro-control-base/.test(root()), `after ${name}, no density is left on the document: ${root()}`);
  }
  // The space between things does not grow with the target: only a density does that.
  const gap = () => getComputedStyle(document.documentElement).getPropertyValue("--sopro-density").trim();
  equal(gap(), "1", "the automatic density keeps the spacing of a desktop");
  // Small buttons of the example are a finger tall too.
  const small = q("density-compact").getBoundingClientRect();
  assert(small.height >= 44 && small.width >= 44, `a small button under a finger: ${small.width}x${small.height}`);
  return {};
});
