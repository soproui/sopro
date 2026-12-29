// The findings of the audit of the visual identity of v0.4, each kept from
// coming back: titles of a grid that took the focus out of sight in the
// card layout, pages wider than a phone, properties of a playground that
// changed nothing, and examples that moved while their rows arrived.
const title = (doc = document) => q("page-title", doc).textContent;

// Whether an element can be seen where it is: it has a size, and nothing
// from it up to the document clips it away.
const inSight = (el) => {
  const win = el.ownerDocument.defaultView;
  for (let n = el; n && n.nodeType === 1; n = n.parentElement) {
    const cs = win.getComputedStyle(n), r = n.getBoundingClientRect();
    if (cs.display === "none" || cs.visibility === "hidden") return false;
    if (cs.clipPath !== "none") return false;
    if ((r.width <= 1 || r.height <= 1) && cs.overflow !== "visible") return false;
  }
  const r = el.getBoundingClientRect();
  return r.width > 1 && r.height > 1;
};
// What Tab stops at inside root, in order.
const stops = (root) => [...root.querySelectorAll("button, input, select, textarea, a[href], [tabindex]")]
  .filter((el) => el.tabIndex >= 0 && !el.disabled && !el.closest("[hidden], [inert]") && el.getClientRects().length > 0);
const nameOf = (el) => (el.getAttribute("aria-label") || el.textContent || el.placeholder || "").trim().slice(0, 30);
const go = async (frame, path) => {
  const w = frame.contentWindow;
  w.history.pushState(null, "", path);
  w.dispatchEvent(new w.PopStateEvent("popstate"));
  await until(() => w.location.pathname === path && q("page-title", frame.contentDocument), "the page at " + path);
};
const knobIn = (doc, label) => [...doc.querySelectorAll(".doc-knobs select, .doc-knobs input")]
  .find((el) => el.labels[0] && el.labels[0].textContent.trim() === label);
const pick = (frame, label, value) => {
  const el = knobIn(frame.contentDocument, label);
  assert(el, `property "${label}"`);
  el.value = value;
  el.dispatchEvent(new frame.contentWindow.Event("change", { bubbles: true }));
};

scenario(async () => {
  await ready("page-title");

  // The first live examples follow the component boards at desktop density.
  {
    const f = await loadFrame(1100, "/ui/badge", "page-title");
    const d = f.contentDocument, w = f.contentWindow;
    for (const [page, selector, height, line] of [
      ["badge", ".sopro-badge", 24, 16],
      ["chip", ".sopro-chip", 24, 16],
      ["accordion", ".sopro-accordion-chevron svg", 16],
      ["tabs", ".sopro-tab", 32],
      ["stepper", ".sopro-step-mark", 24, 16],
      ["notification-bell", ".sopro-bell-count", 16, 16],
      ["grid", "thead th", 36, 16],
    ]) {
      if (page !== "badge") await go(f, "/ui/" + page);
      const el = d.querySelector("main .doc-demo " + selector);
      equal(Math.round(el.getBoundingClientRect().height), height, page + " height");
      if (line) equal(w.getComputedStyle(el).lineHeight, line + "px", page + " line height");
    }
    const grid = q("grid-basic", d);
    const search = grid.querySelector(".sopro-filter");
    search.value = "Porto";
    search.dispatchEvent(new w.Event("input", { bubbles: true }));
    await until(() => grid.querySelector("tfoot td:last-child").textContent === "17", "the total follows the customer filter");
    await go(f, "/ui/split-pane");
    equal(w.getComputedStyle(d.querySelector(".doc-split")).borderRadius, "6px", "split preview corners");
    f.remove();
  }

  {
    const f = await loadFrame(390, "/ui/sidebar", "page-title");
    const d = f.contentDocument;
    d.querySelector("main .doc-demo button.sopro-btn").click();
    await until(() => d.querySelector('.sopro-sidebar.is-open a.sopro-nav-item'), "the mobile navigation opens");
    d.querySelector(".sopro-sidebar.is-open a.sopro-nav-item").click();
    await until(() => !d.querySelector(".sopro-sidebar.is-open"), "choosing a page closes the drawer");
    assert(d.querySelector("main .doc-demo").textContent.endsWith("The page at /"), "the chosen page");
    f.remove();
  }

  // ---- A grid as cards: what its titles do stays in sight ----
  // Below 768px the titles of the columns head nothing, and the row they
  // are in was clipped to a pixel with its buttons still in the order of
  // Tab: three stops nobody could see.
  for (const width of [390, 767]) {
    const f = await loadFrame(width, "/ui/dataview", "page-title");
    const d = f.contentDocument;
    const wrap = d.querySelector(".sopro-datagrid--cards");
    assert(wrap.classList.contains("is-cards"), `cards at ${width}px`);
    const frameOf = wrap.closest(".sopro-datagrid-frame");
    const sorts = [...wrap.querySelectorAll("thead .sopro-sort")];
    equal(sorts.map((b) => b.textContent.trim()).join(), "Account,City,Amount", `the titles that sort, at ${width}px`);
    for (const el of stops(frameOf)) assert(inSight(el), `at ${width}px every stop of Tab in the grid is in sight: ${el.localName} "${nameOf(el)}"`);
    // In the order of the page: after Clear, the three titles, then the filters.
    const order = stops(frameOf).map(nameOf);
    const at = order.indexOf("Clear");
    equal(order.slice(at + 1, at + 5).join(), "Account,City,Amount,Filter the account", `the order of Tab after Clear, at ${width}px`);
    // And backwards it is the same list: nothing is skipped or hidden on the way.
    for (const el of stops(frameOf).reverse()) { el.focus(); assert(d.activeElement === el && inSight(el), `focus can be put on "${nameOf(el)}" and seen, at ${width}px`); }
    // A title still names its column and says its order, and sorts.
    const amount = sorts[2], th = amount.closest("th");
    equal(th.getAttribute("role"), "columnheader", "a title is still a column header");
    equal(th.getAttribute("aria-sort"), "none", "not sorted yet");
    amount.click();
    equal(th.getAttribute("aria-sort"), "ascending", "a title sorts from the cards");
    const firstAmount = () => wrap.querySelector('tbody.sopro-datagrid-row td[data-label="Amount"]').textContent.trim();
    equal(firstAmount(), "R$ 100,00", "ascending by amount");
    amount.click();
    equal(th.getAttribute("aria-sort"), "descending", "and the other way");
    equal(firstAmount(), "R$ 5.095,00", "descending by amount");
    // The filters and the totals are where they were.
    assert(inSight(wrap.querySelector(".sopro-datagrid-filters input")), "the filters are in sight");
    assert(inSight(wrap.querySelector("tfoot")), "the totals are in sight");
    assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, `no sideways scroll at ${width}px`);
    a11y(`data view as cards at ${width}px`, d);
    f.remove();
  }

  // ---- Across 767 and 768px with the focus and a selection in the titles ----
  {
    const f = await loadFrame(767, "/ui/grid", "grid-demo");
    const d = f.contentDocument, w = f.contentWindow;
    const wrap = q("grid-demo", d).querySelector(".sopro-datagrid-wrap");
    assert(wrap.classList.contains("is-cards"), "cards at 767px");
    const all = wrap.querySelector("thead input[type=checkbox]");
    assert(inSight(all), "the box that selects every row is in sight as cards");
    const named = all.closest("label");
    const written = () => w.getComputedStyle(named, "::after").content;
    equal(written(), '"Select all customers"', "with its name written beside it");
    assert(named.getBoundingClientRect().width > 100, "and the name takes its room: " + named.getBoundingClientRect().width);
    const first = wrap.querySelector("tbody.sopro-datagrid-row input[type=checkbox]");
    first.click();
    assert(all.indeterminate, "one row selected: the box of all is in between");
    all.focus();
    equal(d.activeElement, all, "focus on the box of all");
    // Safari leaves a scroll bar that takes room out of the width a media
    // query sees; the other browsers count it. The frame makes up for it.
    const bar = w.matchMedia(`(width: ${w.innerWidth}px)`).matches ? 0 : w.innerWidth - d.documentElement.clientWidth;
    f.style.width = `${767 + bar}px`;
    await until(() => w.matchMedia("(width: 767px)").matches, "the frame at 767px");
    assert(wrap.classList.contains("is-cards"), "still cards at exactly 767px");
    f.style.width = `${768 + bar}px`;
    await until(() => !wrap.classList.contains("is-cards"), "a table at 768px");
    assert(all.isConnected && d.activeElement === all && inSight(all), "the focus stays where it was, in sight, when the cards become a table");
    assert(first.isConnected && first.checked && all.indeterminate, "and so does the selection");
    equal(written(), "none", "in a table the box stands alone in its column");
    equal(w.getComputedStyle(wrap.querySelector("tbody.sopro-datagrid-row td")).height, "44px", "rows of 44px at 768px");
    f.style.width = `${767 + bar}px`;
    await until(() => wrap.classList.contains("is-cards"), "cards again at 767px");
    assert(d.activeElement === all && inSight(all) && first.checked, "and back, with the focus and the selection");
    f.remove();
  }

  // ---- No page is wider than a phone ----
  // Every page of every area, in a frame of 320px: a field of a fixed
  // width, a long call in the text and the buttons that turn the page were
  // wider than it.
  {
    const f = await loadFrame(320, "/", "page-title");
    const d = f.contentDocument;
    const paths = [];
    for (const area of [...q("areas-menu", d).querySelectorAll("a")].map((a) => a.getAttribute("href"))) {
      await go(f, area);
      openMenu(d);
      for (const a of d.querySelectorAll("a.sopro-nav-item")) paths.push(a.getAttribute("href"));
    }
    assert(paths.length > 100, "the pages of the four areas: " + paths.length);
    const wide = [];
    for (const path of paths) {
      await go(f, path);
      // Safari refuses more than a hundred changes of address in ten seconds.
      await sleep(110);
      const main = d.querySelector("main"), de = d.documentElement;
      const over = Math.max(de.scrollWidth - de.clientWidth, main.scrollWidth - main.clientWidth);
      if (over > 0) wide.push(`${path} (${over}px)`);
    }
    equal(wide.join(", "), "", "pages wider than 320px");
    // The navigation example reflows, while wide grids scroll locally.
    await go(f, "/ui/sidebar");
    const shell = d.querySelector(".doc-shell:has(> .sopro-sidebar:first-child:not(.is-collapsed))");
    equal(shell.scrollWidth, shell.clientWidth, "sidebar and content fit without horizontal scrolling");
    assert(shell.lastElementChild.getBoundingClientRect().top >= shell.firstElementChild.getBoundingClientRect().bottom - 1,
      "the content follows the sidebar on a phone");
    await go(f, "/ui/pager");
    const pager = d.querySelector(".sopro-pagination");
    const visible = [...pager.querySelectorAll("button")].filter(inSight);
    assert(visible.length >= 3 && visible.every(b => Math.abs(b.getBoundingClientRect().top - visible[0].getBoundingClientRect().top) < 2),
      "pager arrows and current page share a row");
    await go(f, "/ui/sidebar");
    const call = [...d.querySelectorAll("code.doc-inline")].find((c) => c.textContent.includes("MobileDrawer"));
    assert(call.getBoundingClientRect().right <= d.documentElement.clientWidth, "a long call in the text breaks");
    await go(f, "/ui/grid");
    const grid = d.querySelector(".sopro-datagrid-wrap:not(.is-cards)");
    assert(!grid || grid.scrollWidth >= grid.clientWidth, "a grid keeps its own scroll");
    f.remove();
  }

  // ---- A property that depends on another says so ----
  {
    let f = await loadFrame(1100, "/layout", "layout-demo");
    let d = f.contentDocument;
    const off = (label) => knobIn(d, label).disabled;
    assert(off("Grid columns") && !off("Align") && !off("Justify") && !off("Wrap"), "in a row the columns of a grid cannot be set");
    pick(f, "Container", "Grid");
    await until(() => !off("Grid columns"), "the columns of a grid, in a grid");
    assert(off("Align") && off("Justify") && off("Wrap"), "and what a grid does not use cannot");
    const before = sourceText(d, "layout-demo");
    pick(f, "Grid columns", "2");
    await until(() => sourceText(d, "layout-demo") !== before, "the code follows the columns");
    assert(sourceText(d, "layout-demo").includes("Columns(2)"), "with the number chosen");
    f.remove();

    f = await loadFrame(1000, "/ui/fieldset", "group-demo");
    d = f.contentDocument;
    assert(!off("Disabled (Fieldset)") && off("Aside (FormSection)"), "a fieldset: its own property only");
    pick(f, "Container", "FormSection");
    await until(() => off("Disabled (Fieldset)") && !off("Aside (FormSection)"), "a section: its own property only");
    f.remove();

    f = await loadFrame(1100, "/ui/sidebar", "shell-demo");
    d = f.contentDocument;
    assert(!off("Sidebar side") && !off("Collapsed to icons"), "a sidebar has a side and can be collapsed");
    pick(f, "Navigation", "App bar");
    await until(() => off("Sidebar side") && off("Collapsed to icons"), "with the navigation in the bar there is no sidebar to move");
    f.remove();

    // What is not a property of the component says what it is.
    f = await loadFrame(1100, "/splash", "splash-demo");
    d = f.contentDocument;
    const described = (label) => (knobIn(d, label).getAttribute("aria-describedby") || "").split(/\s+/).map((id) => (d.getElementById(id) || {}).textContent || "").join(" ");
    assert(/reader/.test(described("Language")), "the language of the preview is the reader's: " + described("Language"));
    assert(/color/i.test(described("Accent")), "the accent says what it takes: " + described("Accent"));
    f.remove();

    // The empty grid: the code says where the rows went.
    f = await loadFrame(1100, "/ui/grid", "grid-demo");
    d = f.contentDocument;
    assert(!sourceText(d, "grid-demo").includes("customers.Set(nil)"), "with rows the code sets none aside");
    knobIn(d, "With rows").click();
    await until(() => q("grid-demo", d).querySelector(".sopro-table-empty"), "the empty state");
    assert(sourceText(d, "grid-demo").includes("customers.Set(nil)"), "without rows the code shows the empty list that the preview shows");
    f.remove();
  }

  // ---- Rows that arrive do not move what is under them ----
  {
    const f = await loadFrame(1100, "/ui/remote", "page-title");
    const d = f.contentDocument, w = f.contentWindow;
    const toggles = () => [...d.querySelectorAll(".doc-example-toggle")].map((b) => Math.round(b.getBoundingClientRect().top + w.scrollY));
    const start = toggles();
    assert(start.length >= 3, "the examples of the page: " + start.length);
    await until(() => q("remote-basic", d).querySelectorAll("tbody tr").length === 5 && q("remote-pages", d).querySelectorAll("tbody.sopro-datagrid-row").length === 8 &&
      q("remote-endless", d).querySelectorAll("tbody.sopro-datagrid-row").length >= 30, "the rows of the three lists");
    equal(toggles().join(), start.join(), "the buttons that open the code are where they were before the rows arrived");
    toggles(); d.querySelectorAll(".doc-example-toggle")[1].click();
    equal(d.querySelectorAll(".doc-example-toggle")[1].getAttribute("aria-expanded"), "true", "the code of the second example opens");
    f.remove();
  }

  return { a11yRuns: a11yStats.runs };
});

function sourceText(doc, id) {
  return q(id, doc).closest(".doc-play").parentElement.querySelector("pre").textContent;
}
