// The tutor under a finger. TestTouch starts the browser with a coarse
// pointer, which is what a phone or a tablet has; the scenario proves it
// before it measures anything.
//
// The area that answers a touch is probed, not read from a box: a point
// counts when what is under it is the control (or its label). An area that
// is enlarged without being drawn counts, and one a neighbour covers does not.
const reachOf = (el) => {
  const doc = el.ownerDocument;
  el.scrollIntoView({ block: "center", inline: "center" });
  const b = el.getBoundingClientRect(), cx = b.x + b.width / 2, cy = b.y + b.height / 2;
  const mine = (x, y) => {
    const hit = doc.elementFromPoint(x, y);
    return !!hit && (hit === el || el.contains(hit) || (el.labels && [...el.labels].some((l) => l.contains(hit))));
  };
  const reach = (dx, dy) => { let n = 0; for (let i = 1; i <= 22; i++) { if (mine(cx + dx * i, cy + dy * i)) n = i; else break; } return n; };
  return { w: reach(-1, 0) + reach(1, 0) + 1, h: reach(0, -1) + reach(0, 1) + 1, box: `${Math.round(b.width)}x${Math.round(b.height)}`, hit: mine(cx, cy) };
};
const go = async (frame, path) => {
  const w = frame.contentWindow;
  w.history.pushState(null, "", path);
  w.dispatchEvent(new w.PopStateEvent("popstate"));
  await until(() => w.location.pathname === path && q("page-title", frame.contentDocument), "the page at " + path);
  await sleep(50);
};

scenario(async () => {
  await ready("page-title");
  assert(matchMedia("(pointer: coarse)").matches && !matchMedia("(pointer: fine)").matches, "this run has a coarse pointer");

  const f = await loadFrame(390, "/ui/dataview", "page-title");
  const d = f.contentDocument, w = f.contentWindow;
  assert(w.matchMedia("(pointer: coarse)").matches, "and so has the page in the frame");
  const all = (selector) => [...d.querySelectorAll("main " + selector)].filter((el) => el.getClientRects().length > 0 && !el.disabled);
  // Each kind of control that was smaller than a finger, with the least
  // area it must answer on now. Those that geometry does not let reach
  // 44px are in docs/limitations.md with their measures.
  const expect = async (path, selector, minW, minH, what) => {
    if (w.location.pathname !== path) await go(f, path);
    const found = all(selector);
    assert(found.length > 0, `${what} at ${path}`);
    for (const el of found) {
      // Rows that scroll under titles that stay are partly under them at
      // times: what is measured is what is whole on the page.
      if (el.closest(".sopro-datagrid--scroll, .sopro-datagrid--virtual, .sopro-datagrid--endless")) continue;
      await eventually(() => {
        const r = reachOf(el);
        if (!r.hit) return; // under something else: not what is touched
        assert(r.w >= minW && r.h >= minH, `${what} answers on ${r.w}x${r.h}px (drawn ${r.box}), want ${minW}x${minH} at ${path}`);
      });
    }
  };
  equal(w.getComputedStyle(d.documentElement).getPropertyValue("--sopro-control-base").trim(), "44px", "with no density chosen, a touched screen has controls of 44px");
  await go(f, "/ui/time-picker");
  all(".sopro-date .sopro-popover-trigger")[0].click();
  await until(() => d.querySelector(".sopro-time"), "the time list opens");
  const choices = [...d.querySelectorAll(".sopro-time")];
  assert(choices.length === 65 && choices.every(b => b.getBoundingClientRect().height >= 44), "scrolling time choices keep a touch target");
  choices[0].click();
  await expect("/ui/dataview", ".sopro-btn:not(.sopro-btn--sm):not(.sopro-head-tool *)", 44, 44, "a button");
  await expect("/ui/dataview", ".sopro-btn--sm", 44, 44, "a small button");
  await expect("/ui/dataview", ".sopro-filter", 44, 44, "a filter");
  await expect("/ui/dataview", ".sopro-pagination-page", 44, 44, "a page of the pager");
  await expect("/ui/dataview", ".sopro-pagination-size > select", 44, 44, "the rows a page");
  await expect("/ui/dataview", ".is-cards thead .sopro-sort", 36, 44, "a title that sorts, as cards");
  // In a table the title of a column has no room for two areas of 44px:
  // each tool takes three quarters of that (docs/limitations.md).
  await expect("/ui/dataview", ".sopro-head-tool button", 33, 33, "the filter and the menu of a title");
  await expect("/ui/dataview", ".sopro-group-chip-remove", 40, 40, "the button that removes a group");
  await expect("/ui/dataview", ".sopro-datagrid-group-toggle", 44, 44, "the title of a group");
  await expect("/ui/dataview", ".sopro-editcell-value", 44, 44, "a cell that is edited in place");
  await expect("/ui/calendar", ".sopro-day", 36, 44, "a day");
  await expect("/ui/calendar", ".sopro-calendar-up", 44, 44, "the title of the month");
  await expect("/ui/pagination", ".sopro-pagination-page", 44, 44, "a page");
  await expect("/ui/multi-select", ".sopro-chip-remove", 40, 40, "the button that removes a chip");
  await expect("/ui/color", ".sopro-color-swatch", 44, 44, "a sample of color");
  await expect("/ui/color", ".sopro-color-hue", 44, 44, "the bar of hues");
  await expect("/ui/tree", ".sopro-tree-row", 44, 44, "an item of a tree");
  await expect("/ui/tabs", ".sopro-tab-close", 40, 40, "the button that closes a tab");
  await expect("/ui/stepper", ".sopro-step-button", 44, 44, "a step");
  await expect("/ui/menu-bar", ".sopro-menubar-item", 44, 44, "a menu of the bar");
  await expect("/ui/checkbox", ".sopro-checkbox", 44, 44, "a checkbox with its label");
  await expect("/ui/radio-group", ".sopro-radio", 44, 44, "a radio with its label");
  await expect("/ui/switch", ".sopro-switch", 44, 44, "a switch with its label");

  // What is drawn keeps its size: the symbol does not grow with its area.
  await go(f, "/ui/dataview");
  const remove = all(".sopro-group-chip-remove")[0].getBoundingClientRect();
  equal(`${remove.width}x${remove.height}`, "20x20", "the button of a chip is drawn as it was");
  const icon = all(".sopro-group-chip-remove .sopro-icon")[0].getBoundingClientRect();
  equal(`${icon.width}x${icon.height}`, "12x12", "and so is its icon");
  await go(f, "/ui/checkbox");
  const box = all(".sopro-checkbox:not(.sopro-switch)")[0].getBoundingClientRect();
  equal(`${box.width}x${box.height}`, "16x16", "a checkbox is drawn at 16px");
  equal(w.getComputedStyle(all(".sopro-btn")[0] || d.querySelector(".sopro-btn")).borderTopLeftRadius, "4px", "the corners of a control stay at 4px");
  f.remove();

  // Nothing becomes wider than the screen because its controls grew.
  for (const width of [320, 390, 768]) {
    const n = await loadFrame(width, "/ui/dataview", "page-title");
    const nd = n.contentDocument, wide = [];
    for (const path of ["/ui/dataview", "/ui/pagination", "/ui/calendar", "/ui/date-range-picker", "/ui/grid", "/ui/tabs", "/ui/color", "/forms", "/"]) {
      await go(n, path);
      const main = nd.querySelector("main"), de = nd.documentElement, bar = nd.querySelector(".sopro-appbar");
      const over = Math.max(de.scrollWidth - de.clientWidth, main.scrollWidth - main.clientWidth, bar.scrollWidth - bar.clientWidth);
      if (over > 0) wide.push(`${path} (${over}px)`);
    }
    equal(wide.join(", "), "", `pages wider than ${width}px with controls of 44px`);
    n.remove();
  }
  return {};
});
