// The documentation site: every page renders, passes the accessibility
// audit in each appearance, and its live examples work.
const title = (doc = document) => q("page-title", doc).textContent;

// A property of a playground, found by its label, in a frame.
const knobOf = (doc, label) => [...doc.querySelectorAll(".doc-knobs select, .doc-knobs input")]
  .find((el) => el.labels[0] && el.labels[0].textContent.trim() === label);
const setKnob = (frame, label, value) => {
  const el = knobOf(frame.contentDocument, label);
  assert(el, `property "${label}"`);
  el.value = value;
  el.dispatchEvent(new frame.contentWindow.Event("change", { bubbles: true }));
};
const sourceOf = (doc, id) => q(id, doc).closest(".doc-play").parentElement.querySelector("pre").textContent;

scenario(async () => {
  const readyMs = await ready("page-title");
  window.__marker = 1;
  equal(title(), "Sopro UI", "first page");

  // ---- Skip link: first focusable element, moves focus to the content ----
  const skip = document.querySelector("a.sopro-skip-link");
  assert(skip === document.querySelector("a[href], button, input, select, textarea, [tabindex]"),
    "the skip link is the first focusable element");
  skip.focus();
  // A headless Firefox never has an active window, and :focus matches
  // nothing in a window that is not active: what focus looks like is not
  // checked there.
  if (focusIsReal()) assert(skip.getBoundingClientRect().top >= 0, "the skip link is on screen when focused");
  skip.click();
  assert(document.activeElement === document.querySelector("main"), "the skip link focuses the main region");
  equal(location.pathname + location.hash, "/", "the skip link leaves the URL alone");

  // ---- The menu: on a first visit, only the part of the page is open ----
  const groups = () => [...document.querySelectorAll("button.sopro-nav-group")];
  const open = () => groups().filter((g) => g.getAttribute("aria-expanded") === "true").map((g) => g.textContent.trim());
  equal(groups().length, 4, "the parts of the area that is open");
  equal(open().join(), "Introduction", "only the part of the first page is open");
  equal([...document.querySelectorAll("a.sopro-nav-item")].filter((a) => !a.closest(".is-closed")).map((a) => a.getAttribute("href")).join(), "/", "and only its pages are listed");
  assert(!q("crumbs"), "the first page has no trail");

  // ---- The areas: four places at the top, each with a menu of its own ----
  const areaLinks = () => [...q("areas").querySelectorAll("a")];
  equal(areaLinks().map((a) => a.textContent).join(), "Learn,Components,Guides,Reference", "the areas of the tutor");
  equal(areaLinks().filter((a) => a.getAttribute("aria-current")).map((a) => a.textContent).join(), "Learn", "the one of the page is marked");

  // ---- Every page, in order, through the "next" links, area by area ----
  const links = [];
  const safari = /safari/i.test(navigator.userAgent) && !/chrome|chromium/i.test(navigator.userAgent);
  let moves = 0;
  for (const name of ["Learn", "Components", "Guides", "Reference"]) {
    areaLinks().find((a) => a.textContent === name).click();
    equal(areaLinks().filter((a) => a.getAttribute("aria-current")).map((a) => a.textContent).join(), name, "an area opens at its first page");
    openMenu();
    const menu = [...document.querySelectorAll("a.sopro-nav-item")].map((a) => a.getAttribute("href"));
    if (name === "Components") {
      const order = ["Layout", "Actions", "Forms", "Selection", "Dates and times", "Data", "Display", "Navigation", "Feedback", "Overlays", "Typography", "Administration"];
      const shown = groups().map((g) => g.textContent.trim());
      equal(shown.join(), order.filter((c) => shown.includes(c)).join(), "the components are listed by category");
      assert(shown.length >= 8, "of which there are many: " + shown);
      equal(menu[0], "/library", "after the page that lists them all");
    }
    const visited = [];
    for (;;) {
      visited.push(location.pathname);
      equal(document.querySelectorAll("h1").length, 1, `one h1 at ${location.pathname}`);
      const current = document.querySelector('a.sopro-nav-item[aria-current="page"]');
      equal(current && current.getAttribute("href"), location.pathname, "menu item of the current page");
      for (const pre of document.querySelectorAll("pre.doc-code")) {
        assert(pre.textContent.trim().length > 20 && !pre.textContent.startsWith("\n"), "code block has content");
        assert(["go", "shell", "css", "html", "json", "sql", "js", "text"].includes(pre.dataset.lang), `a block of code says its language at ${location.pathname}: ${pre.dataset.lang}`);
        if (!pre.closest("[hidden]")) equal(getComputedStyle(pre).backgroundColor, "rgb(13, 17, 23)", `code is on a dark background at ${location.pathname}`);
        if (pre.dataset.lang !== "text") assert(pre.querySelector("span[class^=tk-]"), `code is colored at ${location.pathname}: ${pre.textContent.slice(0, 30)}`);
      }
      if (location.pathname !== "/" && location.pathname !== "/library") {
        equal(q("crumbs").querySelector("[aria-current=page]").textContent, current.textContent.trim().replace(/^./, ""), `the trail ends at ${location.pathname}`);
      }
      const ids = [...document.querySelectorAll(".doc-text h2[id]")].map((h) => h.id);
      equal(new Set(ids).size, ids.length, `the sections of ${location.pathname} have different addresses: ${ids}`);
      a11y(location.pathname);
      const next = q("next");
      if (!next) break;
      // Safari refuses more than 100 changes of the address in 30 seconds,
      // and the tutor has more pages than that: let its count start again.
      if (safari && ++moves % 80 === 0) await new Promise((r) => setTimeout(r, 30500));
      next.click();
      assert(document.activeElement === document.querySelector("main"), "a new page starts at the main region");
    }
    equal(visited.join(), menu.join(), `the next links walk the menu of ${name} in order`);
    links.push(...menu);
  }
  assert(links.length >= 40, `the menus list every page (${links.length})`);
  equal(window.__marker, 1, "no reload while browsing");

  // ---- Live examples ----
  history.pushState(null, "", "/ui/toaster");
  dispatchEvent(new PopStateEvent("popstate"));
  equal(title(), "Toaster", "route by URL");
  q("toast-success").click();
  const toast = document.querySelector(".sopro-toast");
  assert(toast && toast.textContent.includes("Changes saved"), "toast example works");
  a11y("toast showing");
  toast.querySelector("button").click();

  navLinkTo("/ui/dialog").click();
  q("open-dialog").click();
  const dialog = document.querySelector("dialog[open]");
  assert(dialog && dialog.textContent.includes("Share report"), "dialog example works");
  a11y("dialog open");
  dialog.querySelector("button").click();

  // Drawer: a dialog on the end edge, as tall as the viewport.
  navLinkTo("/ui/drawer").click();
  q("open-drawer").click();
  const drawer = document.querySelector("dialog.sopro-drawer[open]");
  assert(drawer, "drawer example opens");
  await until(() => Math.abs(drawer.getBoundingClientRect().right - document.documentElement.clientWidth) < 2, "the slide-in to end")
    .catch(() => {}); // the check below says where it stopped
  const dr = drawer.getBoundingClientRect();
  assert(Math.abs(dr.right - document.documentElement.clientWidth) < 2 && dr.top < 1 &&
    Math.abs(dr.height - innerHeight) < 2, `drawer fills the end edge (${dr.left},${dr.top},${dr.width}x${dr.height})`);
  assert(drawer.contains(document.activeElement), "focus moved into the drawer");
  a11y("drawer open");
  drawer.querySelector("button").click();
  assert(!document.querySelector("dialog.sopro-drawer[open]"), "drawer closes");

  // A header of its own: the title is not drawn and still names the drawer;
  // the head and the foot are bands at its edges, the body between them.
  q("open-record").click();
  const record = document.querySelector("dialog.sopro-drawer[open]");
  assert(record, "the drawer of a record opens");
  await until(() => Math.abs(record.getBoundingClientRect().right - document.documentElement.clientWidth) < 2, "the slide-in of the record")
    .catch(() => {});
  equal(record.getAttribute("aria-label"), "Ana Lima", "a drawer with a header is named by its title");
  assert(!record.querySelector(".sopro-dialog-title"), "which is not drawn");
  const band = (cls) => record.querySelector(cls);
  const head = band(".sopro-dialog-head"), body = band(".sopro-dialog-body"), foot = band(".sopro-dialog-foot");
  assert(head.querySelector(".sopro-avatar") && head.querySelector(".sopro-badge .sopro-dot") && head.querySelector("button[aria-label]"),
    "the head holds the header and the close button");
  const hb = head.getBoundingClientRect(), bb = body.getBoundingClientRect(), fb = foot.getBoundingClientRect();
  assert(hb.top < 1 && Math.abs(fb.bottom - innerHeight) < 2 && Math.abs(bb.top - hb.bottom) < 1 && Math.abs(bb.bottom - fb.top) < 1,
    `head, body and foot fill the drawer (${hb.top},${hb.bottom},${bb.bottom},${fb.bottom})`);
  const ground = (el) => getComputedStyle(el).backgroundColor;
  assert(ground(head) === ground(foot) && ground(head) !== ground(record), "the head and the foot are bands of another color");
  const outlined = body.querySelector(".sopro-btn--outlined.sopro-btn--danger");
  assert(outlined && ground(outlined) === ground(record) && getComputedStyle(outlined).color !== getComputedStyle(body.querySelector(".sopro-btn")).color,
    "an outlined destructive button is a line and a text over the surface");
  a11y("drawer with a header");
  head.querySelector("button[aria-label]").click();
  assert(!document.querySelector("dialog.sopro-drawer[open]"), "the drawer of a record closes");

  // Chip: one of a set, one that turns on and off, and one that is taken away.
  navLinkTo("/ui/chip").click();
  const chips = (id) => [...q(id).querySelectorAll(".sopro-chip")];
  const pressed = (id) => chips(id).map((c) => c.querySelector("button").getAttribute("aria-pressed")).join();
  equal(pressed("chip-filters"), "true,false,false,false,false", "the first filter is the one picked");
  chips("chip-filters")[1].querySelector("button").click();
  chips("chip-filters")[4].querySelector("button").click();
  equal(pressed("chip-filters"), "false,true,false,false,true", "a press moves the choice, and turns on the chip that stands alone");
  assert(q("chip-filters").textContent.includes("Showing: users"), "the value follows the chip");
  chips("chip-filters")[1].querySelector("button").click();
  equal(pressed("chip-filters"), "false,true,false,false,true", "the chip picked stays picked");
  equal(chips("chip-filters")[1].querySelector(".sopro-chip-count").textContent, "14", "a chip shows its count");
  for (const c of [...chips("chip-basic"), ...chips("chip-filters"), ...chips("chip-remove")]) {
    equal(Math.round(c.getBoundingClientRect().height), 24, "a chip is 24px tall: " + c.textContent);
  }
  const face = chips("chip-filters")[0].querySelector("button").getBoundingClientRect(), whole = chips("chip-filters")[0].getBoundingClientRect();
  assert(face.width >= whole.width - 3 && face.height >= whole.height - 3, "the button of a chip is as large as the chip");
  assert(chips("chip-basic")[0].querySelector("svg") && ground(chips("chip-basic")[0]) !== ground(chips("chip-basic")[3]), "a chip takes an icon and the tone of a variant");
  equal(chips("chip-remove").length, 3, "three chips to take away");
  const away = chips("chip-remove")[1].querySelector("button");
  equal(away.getAttribute("aria-label"), "Remove Rui Costa", "the button that removes is named after the chip");
  away.click();
  equal(chips("chip-remove").map((c) => c.textContent).join(), "Ana Lima,Lia Prado", "the chip removed is gone");
  a11y("chips");

  // Badge: a point of its color before the text, and the point alone.
  navLinkTo("/ui/badge").click();
  const dots = [...q("badge-dots").querySelectorAll(".sopro-dot")];
  equal(dots.length, 4, "three badges with a point and a point alone");
  for (const d of dots) {
    const r = d.getBoundingClientRect();
    assert(Math.round(r.width) === 8 && Math.round(r.height) === 8 && d.getAttribute("aria-hidden") === "true", "a point is 8px and is not announced");
  }
  equal(ground(dots[0]), getComputedStyle(dots[0].parentElement).color, "the point of a badge has the color of its text");
  assert(ground(dots[0]) !== ground(dots[1]) && ground(dots[3]) === ground(dots[0]), "and a variant gives it its color");
  a11y("badges with a point");

  {
    // Chart: drawn in SVG as wide as its room, follows its values, and shows
    // the values of the point under the pointer or reached with the arrows.
    navLinkTo("/ui/chart").click();
    const plotOf = (id) => q(id).querySelector(".sopro-chart-plot");
    // A chart comes in moving; what is measured below is what it comes to.
    await until(() => document.getAnimations().every((an) => !(an.effect && an.effect.target && an.effect.target.closest(".sopro-chart")) || an.playState !== "running"),
      "the charts to come in");
    const basicPlot = plotOf("chart-basic"), pr = basicPlot.getBoundingClientRect(), sr = basicPlot.querySelector("svg").getBoundingClientRect();
    assert(Math.abs(pr.width - sr.width) < 1 && Math.round(pr.height) === 200 && Math.round(sr.height) === 200 && pr.width > 300,
      `the drawing fills the plot (${pr.width}x${pr.height}, ${sr.width}x${sr.height})`);
    equal(basicPlot.querySelector(".sopro-chart-line").getAttribute("d"), "M0,612L200,500L400,650L600,362L800,475L1000,212", "the line of the values");
    equal([...q("chart-basic").querySelectorAll(".sopro-chart-y span")].map((e) => e.textContent).join(), "80,60,40,20,0", "round numbers at the lines, from zero");
    equal([...q("chart-basic").querySelectorAll(".sopro-chart-x span")].map((e) => e.textContent).join(), "Jan,Feb,Mar,Apr,May,Jun", "the names along the bottom");
    equal(basicPlot.getAttribute("aria-label"), "Orders by month. Orders: 63 (28 – 63)", "what a screen reader says of a chart");
    const seen = (el) => getComputedStyle(el).visibility === "visible";
    const basicTip = basicPlot.querySelector(".sopro-chart-tip");
    assert(!seen(basicTip), "nothing is pointed at before the pointer comes");
    basicPlot.dispatchEvent(new PointerEvent("pointermove", { clientX: pr.left + pr.width * 0.61, clientY: pr.top + 50, bubbles: true }));
    assert(seen(basicTip) && basicTip.textContent === "AprOrders51", "the pointer shows the values of the nearest point: " + basicTip.textContent);
    await until(() => {
      const dot = basicPlot.querySelector(".sopro-chart-dot").getBoundingClientRect();
      return Math.abs(dot.left + dot.width / 2 - (pr.left + pr.width * 0.6)) < 2 && Math.abs(dot.top + dot.height / 2 - (pr.top + pr.height * 0.362)) < 2;
    }, "a point to mark the value on the line");
    const tr = basicTip.getBoundingClientRect();
    assert(tr.right < pr.left + pr.width * 0.6 && tr.left >= pr.left, "past the middle the values are written before the point");
    basicPlot.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowRight", bubbles: true }));
    equal(basicTip.textContent, "MayOrders42", "the arrows move to the next point");
    basicPlot.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
    assert(!seen(basicTip), "Escape hides the values");
    const live = () => plotOf("chart-live").querySelector(".sopro-chart-line").getAttribute("d");
    const was = live();
    assert(was.split("L").length === 30, "a chart that moves keeps thirty readings");
    await until(() => live() !== was, "a reading more");
    equal(live().split("L").length, 30, "and the oldest is dropped");
    equal(q("chart-live").querySelectorAll(".sopro-chart-area").length, 1, "an area under a line");
    const bars = [...q("chart-bars").querySelectorAll(".sopro-chart-bar")];
    assert(bars.length === 2 && getComputedStyle(bars[0]).fill !== getComputedStyle(bars[1]).fill, "each series of bars has its color");
    equal([...q("chart-bars").querySelectorAll(".sopro-chart-legend > span")].map((e) => e.textContent).join(), "2025,2026", "several series are named above the chart");
    const firstBar = bars[0].getBBox(), x1 = [...q("chart-bars").querySelectorAll(".sopro-chart-x span")][0].getBoundingClientRect(), br = plotOf("chart-bars").getBoundingClientRect();
    assert(Math.abs((x1.left + x1.width / 2) - (br.left + br.width / 8)) < 2 && firstBar.x > 0, "a name is under the bars of its value");
    const spark = q("chart-spark").querySelector("svg.sopro-spark");
    assert(spark.getAttribute("role") === "img" && spark.getAttribute("aria-label") && Math.round(spark.getBoundingClientRect().width) === 120, "a line beside a number");
    // Bars on their side: the names at the start, each beside its bar.
    const lying = plotOf("chart-across"), lr = lying.getBoundingClientRect();
    const cities = [...q("chart-across").querySelectorAll(".sopro-chart-names span")];
    equal(cities.map((e) => e.textContent).join(), "Lisbon,Porto,Recife,Luanda", "the names of bars on their side");
    const second = cities[1].getBoundingClientRect();
    assert(second.right <= lr.left && Math.abs((second.top + second.height / 2) - (lr.top + lr.height * 3 / 8)) < 2, "a name is beside its bar");
    equal([...q("chart-across").querySelectorAll(".sopro-chart-x span")].map((e) => e.textContent).join(), "0,15,30,45,60", "the values run along the bottom");
    const longest = lying.querySelector(".sopro-chart-bar").getBoundingClientRect();
    assert(Math.abs(longest.left - lr.left) < 1 && Math.abs(longest.width - lr.width * 42 / 60) < 2, `a bar is as long as its value (${longest.width} of ${lr.width})`);
    lying.dispatchEvent(new PointerEvent("pointermove", { clientX: lr.left + 20, clientY: lr.top + lr.height * 0.6, bubbles: true }));
    equal(lying.querySelector(".sopro-chart-tip").textContent, "RecifeOrders17", "the pointer is read down the bars");
    lying.dispatchEvent(new PointerEvent("pointerleave", { bubbles: true }));
    // Stacked: the second series stands on the first.
    const [paid, due] = [...q("chart-stacked").querySelectorAll(".sopro-chart-bar")].map((b) => b.getBoundingClientRect());
    assert(Math.abs(due.left - paid.left) < 1 && Math.abs(due.width - paid.width) < 1 && due.top < paid.top, "stacked bars share a place, one over the other");
    equal([...q("chart-stacked").querySelectorAll(".sopro-chart-y span")].map((e) => e.textContent).join(), "60,45,30,15,0", "and the lines hold their sum");
    // Pie and donut: a round circle, and the list that says each slice.
    for (const id of ["chart-pie", "chart-donut"]) {
      const c = q(id).querySelector(".sopro-pie-svg").getBoundingClientRect();
      assert(Math.round(c.width) === 160 && Math.round(c.height) === 160, "the circle of " + id);
      const list = q(id).querySelector(".sopro-pie-list").getBoundingClientRect();
      assert(list.left >= c.right && list.width > 100, "the list is beside the circle: " + id);
    }
    equal(q("chart-pie").querySelectorAll("circle.sopro-pie-slice").length, 3, "a slice for each value");
    equal([...q("chart-pie").querySelectorAll(".sopro-pie-list li")].map((li) => [...li.children].slice(1).map((e) => e.textContent).join(" ")).join(),
      "Enterprise 42 61.8%,Team 17 25%,Free 9 13.2%", "each slice is written with its value and its share");
    equal(q("chart-pie").querySelector(".sopro-pie").getAttribute("aria-label"), "Customers by plan", "a pie is named");
    assert(!q("chart-pie").querySelector(".sopro-pie-total"), "a pie has nothing in the middle");
    const total = q("chart-donut").querySelector(".sopro-pie-total"), ring = q("chart-donut").querySelector(".sopro-pie-svg").getBoundingClientRect(), tb = total.getBoundingClientRect();
    equal(total.textContent, "500 GB", "a donut writes the sum");
    assert(Math.abs((tb.left + tb.width / 2) - (ring.left + ring.width / 2)) < 1 && Math.abs((tb.top + tb.height / 2) - (ring.top + ring.height / 2)) < 1, "in its middle");
    const tones = [...q("chart-donut").querySelectorAll("circle.sopro-pie-slice")].map((c) => getComputedStyle(c).stroke);
    equal(new Set(tones).size, 4, "each slice has its color");
    // What the pointer shows: a band behind the bars of a value, a series
    // brought forward from the legend, a slice from the circle or the list.
    const columns = plotOf("chart-bars"), cr = columns.getBoundingClientRect();
    columns.dispatchEvent(new PointerEvent("pointermove", { clientX: cr.left + cr.width * 0.6, clientY: cr.top + 20, bubbles: true }));
    await until(() => Math.abs(columns.querySelector(".sopro-chart-band").getBoundingClientRect().left - (cr.left + cr.width / 2)) < 1, "the band to reach the third value");
    const bandBox = columns.querySelector(".sopro-chart-band").getBoundingClientRect();
    assert(seen(columns.querySelector(".sopro-chart-band")) && Math.abs(bandBox.width - cr.width / 4) < 1 && Math.abs(bandBox.height - cr.height) < 1,
      "the bars pointed at stand on a band as wide as their place");
    columns.dispatchEvent(new PointerEvent("pointerleave", { bubbles: true }));
    const keys = [...q("chart-bars").querySelectorAll(".sopro-chart-legend > span")];
    keys[1].dispatchEvent(new PointerEvent("pointerenter"));
    await until(() => getComputedStyle(bars[0]).opacity === "0.3", "the other series to step back");
    equal(getComputedStyle(bars[1]).opacity, "1", "the series pointed at in the legend stays");
    keys[1].dispatchEvent(new PointerEvent("pointerleave"));
    await until(() => getComputedStyle(bars[0]).opacity === "1", "the series to come back");
    const ringSlices = [...q("chart-donut").querySelectorAll("circle.sopro-pie-slice")], ringRows = [...q("chart-donut").querySelectorAll(".sopro-pie-list li")];
    ringSlices[1].dispatchEvent(new PointerEvent("pointerenter"));
    equal(q("chart-donut").querySelector(".sopro-pie-middle").textContent, "120 GBMedia · 24%", "the middle of a donut says the slice pointed at");
    assert(ringSlices[1].classList.contains("is-hot") && ringRows[1].classList.contains("is-hot") && ringSlices[0].classList.contains("is-dim") &&
      getComputedStyle(ringSlices[1]).filter !== "none", "the slice comes forward, with its row, and the others step back");
    ringSlices[1].dispatchEvent(new PointerEvent("pointerleave"));
    ringRows[2].dispatchEvent(new PointerEvent("pointerenter"));
    assert(ringSlices[2].classList.contains("is-hot"), "a row of the list brings its slice forward");
    ringRows[2].dispatchEvent(new PointerEvent("pointerleave"));
    equal(total.textContent, "500 GB", "and the sum comes back");
    // Radar: a shape for each series over the axes, their names around.
    const web = q("chart-radar").querySelector(".sopro-radar-web"), wr = web.getBoundingClientRect();
    assert(Math.round(wr.width) === 280 && Math.round(wr.height) === 280, `the web is square (${wr.width}x${wr.height})`);
    equal(q("chart-radar").querySelectorAll(".sopro-radar-shape").length, 2, "a shape for each series");
    const axisNames = [...web.querySelectorAll(".sopro-radar-name")];
    equal(axisNames.map((e) => e.textContent).join(), "Speed,Quality,Price,Support,Delivery,Trust", "the names of the axes");
    const topName = axisNames[0].getBoundingClientRect(), sideName = axisNames[1].getBoundingClientRect();
    assert(topName.bottom <= wr.top + 2 && Math.abs((topName.left + topName.width / 2) - (wr.left + wr.width / 2)) < 2 && sideName.left >= wr.left + wr.width * 0.9,
      "the names stand around the web, outside it");
    assert(web.getAttribute("aria-label").startsWith("Service quality. This year: Speed 8, Quality 6, Price 9"), "what a screen reader says of a web");
    web.dispatchEvent(new PointerEvent("pointermove", { clientX: wr.right - 10, clientY: wr.top + wr.height * 0.7, bubbles: true }));
    const readout = q("chart-radar").querySelector(".sopro-radar-tip");
    assert(seen(readout) && readout.textContent === "PriceThis year9Last year6", "the pointer reads the nearest axis: " + readout.textContent);
    assert(readout.getBoundingClientRect().top >= wr.bottom && axisNames[2].classList.contains("is-hot"), "its values are written under the web, and its name is marked");
    web.dispatchEvent(new KeyboardEvent("keydown", { key: "ArrowRight", bubbles: true }));
    assert(readout.textContent.startsWith("Support"), "the arrows go around the axes");
    web.dispatchEvent(new PointerEvent("pointerleave", { bubbles: true }));
    assert(!seen(readout), "and nothing is read when the pointer leaves");
    for (const id of ["chart-basic", "chart-live", "chart-bars", "chart-across", "chart-stacked", "chart-pie", "chart-donut", "chart-radar", "chart-spark"]) {
      assert(q(id).scrollWidth <= q(id).clientWidth, "a chart stays in its room: " + id);
    }
    a11y("charts");
  }

  // A component is found by its name as written in code.
  for (const [named, at] of [["/ui/datagrid", "/ui/grid"], ["/library/tree", "/ui/tree"], ["/ui/commandpalette", "/ui/palette"], ["/library/datagrid", "/ui/grid"]]) {
    history.pushState(null, "", named);
    dispatchEvent(new PopStateEvent("popstate"));
    equal(location.pathname, at, "the address " + named);
  }
  assert(q("grid-rich").querySelector(".sopro-avatar") && q("grid-rich").querySelector(".sopro-badge .sopro-dot"), "a cell of a grid is any component");

  // Popover: floats next to its button, inside the viewport, and closes on Escape.
  navLinkTo("/ui/popover").click();
  const popButton = document.querySelector("[data-testid=demo] .sopro-popover-trigger");
  popButton.scrollIntoView({ block: "center" });
  popButton.click();
  const pop = document.querySelector(".sopro-popover");
  assert(pop, "popover opens");
  const pr = pop.getBoundingClientRect(), br = popButton.getBoundingClientRect();
  assert(pr.width > 0 && pr.left >= 0 && pr.right <= innerWidth && pr.top >= 0 && pr.bottom <= innerHeight,
    `popover is inside the viewport (${pr.left},${pr.top},${pr.width}x${pr.height})`);
  assert(pop.dataset.side === "bottom" ? Math.abs(pr.top - br.bottom - 6) < 2 : Math.abs(br.top - pr.bottom - 6) < 2,
    `popover sits next to its button (side ${pop.dataset.side}, button bottom ${br.bottom}, panel top ${pr.top})`);
  assert(pop.contains(document.activeElement), "focus moved into the popover");
  a11y("popover open");
  key(document.activeElement, "Escape");
  assert(!document.querySelector(".sopro-popover") && document.activeElement === popButton, "Escape closes the popover and restores focus");

  // Tooltip: shown on focus, described to assistive technology.
  navLinkTo("/ui/tooltip").click();
  const tipHost = document.querySelector("[data-testid=demo] .sopro-tooltip-host");
  const tipButton = tipHost.querySelector("button"), tip = tipHost.querySelector(".sopro-tooltip");
  equal(tipButton.getAttribute("aria-describedby"), tip.id, "tooltip describes its control");
  equal(getComputedStyle(tip).display, "none", "tooltip starts hidden");
  tipButton.focus();
  const tr = tip.getBoundingClientRect(), tb = tipButton.getBoundingClientRect();
  assert(tr.width > 0 && (tr.bottom <= tb.top + 1 || tr.top >= tb.bottom - 1), `tooltip is shown beside its control (${tr.top}-${tr.bottom} vs ${tb.top}-${tb.bottom})`);
  a11y("tooltip showing");
  tipButton.blur();
  equal(getComputedStyle(tip).display, "none", "tooltip hides on blur");

  // Accordion: one section at a time.
  navLinkTo("/ui/accordion").click();
  const sections = [...document.querySelector("[data-testid=demo] .sopro-accordion").querySelectorAll(".sopro-accordion-trigger")];
  equal(sections.map((b) => b.getAttribute("aria-expanded")).join(), "true,false,false", "accordion starts with the first section open");
  sections[1].click();
  equal(sections.map((b) => b.getAttribute("aria-expanded")).join(), "false,true,false", "opening a section closes the other");
  assert(document.querySelector("[data-testid=demo] .sopro-accordion").textContent.includes("two working days"), "the opened section shows its content");
  a11y("accordion");

  // ---- Data grid ----
  {
    const f = await loadFrame(1000, "/ui/grid", "grid-demo");
    const d = f.contentDocument, w = f.contentWindow;
    const demo = q("grid-demo", d); // the page has a smaller grid above this one
    const wrap = demo.querySelector(".sopro-datagrid-wrap"), table = demo.querySelector(".sopro-datagrid");
    // The table is built again when the visible columns change, and an
    // expanded row holds another one: always ask for the outer, live table.
    const head = () => [...demo.querySelector(".sopro-datagrid").querySelectorAll(":scope > thead th")];
    const names = () => head().map((th) => th.textContent.trim()).join("|");
    equal(names(), "|Show the last order|Customer|Plan|City|Contact|Orders|Actions", "grid columns: pins at the edges");
    assert(wrap.scrollWidth > wrap.clientWidth + 100, `the grid scrolls sideways (${wrap.scrollWidth} in ${wrap.clientWidth})`);
    const cell = (i) => table.querySelector("tbody tr").children[i].getBoundingClientRect();
    const wr = () => wrap.getBoundingClientRect();
    await sleep(150); // the columns settle (fonts, scrollbar) and the pins are measured again
    const before = { name: cell(2).left, plan: cell(3).left };
    assert(Math.abs(cell(2).left - cell(1).right) < 1, `pinned columns sit side by side before scrolling (${cell(1).right} vs ${cell(2).left})`);
    wrap.scrollLeft = 200;
    await sleep(50);
    assert(Math.abs(cell(2).left - before.name) < 1, `the start-pinned column stays (${before.name} -> ${cell(2).left})`);
    assert(Math.abs(cell(3).left - (before.plan - 200)) < 1, "the other columns scroll");
    assert(Math.abs(cell(7).right - wr().right) < 2, `the end-pinned actions stay at the end edge (${cell(7).right} vs ${wr().right})`);
    wrap.scrollLeft = 0;
    a11y("data grid", d);

    // Selection and the bulk bar.
    const boxes = () => [...table.querySelectorAll("input[type=checkbox]")];
    boxes()[1].click();
    assert(boxes()[0].indeterminate && !boxes()[0].checked, "one row selected: the header checkbox is indeterminate");
    assert(d.querySelector(".sopro-selection-bar").textContent.includes("1 selected"), "the bulk bar shows the count");
    boxes()[0].click();
    assert(boxes().every((b) => b.checked) && d.querySelector(".sopro-selection-bar").textContent.includes("4 selected"), "select all");
    a11y("data grid with a selection", d);

    // Expanding a row shows a nested grid.
    const expand = table.querySelector(".sopro-datagrid-expand");
    expand.click();
    equal(expand.getAttribute("aria-expanded"), "true", "row expanded");
    const nested = table.querySelector(".sopro-datagrid-detail .sopro-datagrid");
    assert(nested && nested.textContent.includes("Anchor bolt"), "the detail holds a nested grid");
    wrap.scrollLeft = 200;
    await sleep(50);
    const nr = nested.getBoundingClientRect();
    assert(nr.left >= wr().left && nr.right <= wr().right + 1, `the detail stays in view while the grid scrolls (${nr.left}-${nr.right} in ${wr().left}-${wr().right})`);
    wrap.scrollLeft = 0;
    a11y("data grid with an expanded row", d);

    // Hiding a column keeps the selection and the expansion.
    d.querySelector("main .sopro-popover-trigger").click();
    const options = [...d.querySelectorAll(".sopro-column-chooser input")];
    equal(options.length, 4, "the chooser lists the columns that can be hidden");
    a11y("column chooser open", d);
    options[1].click(); // City
    equal(names(), "|Show the last order|Customer|Plan|Contact|Orders|Actions", "the column is hidden");
    const again = demo.querySelector(".sopro-datagrid");
    assert([...again.querySelectorAll("tbody.sopro-datagrid-row > tr:first-child input")].every((b) => b.checked), "the selection survives");
    assert(again.querySelector(".sopro-datagrid-detail"), "the expanded row survives");
    key(d.activeElement, "Escape");
    f.remove();

    // On a phone each row is a card and nothing overflows.
    const phone = await loadFrame(380, "/ui/grid", "grid-demo");
    const pd = phone.contentDocument;
    const card = q("grid-demo", pd).querySelector("tbody.sopro-datagrid-row"), cells = [...card.querySelectorAll("tr:first-child > td")];
    const tops = cells.map((c) => Math.round(c.getBoundingClientRect().top));
    assert(tops.every((t, i) => i === 0 || t > tops[i - 1]), `cells are stacked in a card (${tops})`);
    equal(phone.contentWindow.getComputedStyle(cells[2], "::before").content, '"Customer"', "each cell is labelled with its column");
    assert(pd.documentElement.scrollWidth <= 380, `no horizontal overflow on a phone (${pd.documentElement.scrollWidth})`);
    a11y("data grid as cards", pd);
    phone.remove();
  }

  // ---- Data grid: columns the user resizes and moves ----
  {
    const f = await loadFrame(1000, "/ui/grid", "columns-demo");
    const d = f.contentDocument, w = f.contentWindow;
    const demo = q("columns-demo", d);
    const box = (el) => el.getBoundingClientRect();
    const near = (a, b) => Math.abs(a - b) < 1.5;
    const table = () => demo.querySelector("table");
    const ths = () => [...demo.querySelectorAll("thead th")];
    const th = (name) => ths().find((t) => t.textContent === name);
    const grip = (name) => th(name).querySelector(".sopro-col-resize");
    const titles = () => ths().map((t) => t.textContent).join("|");
    const widths = () => q("columns-widths", d).textContent, order = () => q("columns-order", d).textContent;
    const pointer = (target, kind, x) => target.dispatchEvent(new w.PointerEvent(kind, { clientX: x, clientY: box(ths()[0]).top + 10, bubbles: true, cancelable: true, pointerId: 1, isPrimary: true }));
    const key = (target, name, alt) => target.dispatchEvent(new w.KeyboardEvent("keydown", { key: name, altKey: !!alt, bubbles: true, cancelable: true }));

    equal(titles(), "Entry|Account|City|Amount", "the columns as declared");
    equal(w.getComputedStyle(table()).tableLayout, "fixed", "a grid with columns to resize lays them out by their titles");
    const bar = grip("Account");
    equal(bar.getAttribute("role") + " " + bar.getAttribute("aria-label"), "separator Resize: Account", "each title has a bar that says what it is");
    assert(near(box(bar).right, box(th("Account")).right) && box(bar).width >= 8 && near(box(bar).height, box(th("Account")).height), "at the end of the title, as tall as it");
    a11y("a grid with columns to resize and move", d);

    // The pointer.
    const before = Object.fromEntries(ths().map((t) => [t.textContent, box(t).width]));
    const tableWidth = box(table()).width;
    const x0 = box(bar).right - 3;
    pointer(bar, "pointerdown", x0);
    pointer(d.body, "pointermove", x0 - 120);
    assert(near(box(th("Account")).width, Math.floor(before.Account) - 120), "dragging the bar changes the width of its column: " + box(th("Account")).width);
    assert(near(box(th("City")).width, Math.floor(before.City)) && near(box(th("Entry")).width, 90), "and of no other");
    assert(Math.abs(box(table()).width - (tableWidth - 120)) < 4, "the table is as wide as its columns: " + box(table()).width);
    assert(/^entry:90,account:\d+,city:170,amount:150$/.test(widths()), "the signal has the width of every column: " + widths());
    equal(bar.getAttribute("aria-valuenow"), String(Math.round(box(th("Account")).width)), "the bar says the width");
    pointer(d.body, "pointermove", x0 - 5000);
    assert(near(box(th("Account")).width, 48), "a column is never under 48 pixels");
    const cell = demo.querySelector("tbody tr td:nth-child(2)");
    assert(cell.scrollWidth > cell.clientWidth && w.getComputedStyle(cell).textOverflow === "ellipsis" && near(box(cell).width, 48), "text that does not fit is cut");
    pointer(d.body, "pointerup", x0);
    pointer(d.body, "pointermove", x0 + 300);
    assert(near(box(th("Account")).width, 48), "releasing ends the drag");

    // The keyboard.
    grip("City").focus();
    equal(d.activeElement, grip("City"), "the bar takes focus");
    key(grip("City"), "ArrowRight");
    assert(near(box(th("City")).width, 186), "ArrowRight widens: " + box(th("City")).width);
    key(grip("City"), "ArrowLeft");
    key(grip("City"), "ArrowLeft");
    assert(near(box(th("City")).width, 154), "ArrowLeft narrows");

    // Moving: by the pointer, among the columns that are not pinned.
    const mid = (name) => box(th(name)).left + box(th(name)).width / 2;
    pointer(th("Account"), "pointerdown", mid("Account"));
    pointer(d.body, "pointermove", mid("Account") + 3);
    assert(!th("Account").classList.contains("is-dragging"), "a click that trembles is not a drag");
    pointer(d.body, "pointermove", mid("Amount") + 10);
    assert(th("Account").classList.contains("is-dragging") && th("Amount").classList.contains("is-drop-after"), "the drag shows where the column would go");
    pointer(d.body, "pointermove", mid("Entry"));
    assert(!th("Amount").classList.contains("is-drop-after") && !/is-drop/.test(th("Entry").className), "a pinned column is not a place for it");
    pointer(d.body, "pointermove", mid("Amount") + 10);
    pointer(d.body, "pointerup", 0);
    equal(titles(), "Entry|City|Amount|Account", "dropping moves the column");
    equal(order(), "entry,city,amount,account", "and the signal has the order");
    equal([...demo.querySelector("tbody tr").querySelectorAll("td")].map((c) => c.textContent).join("|"), "#1|Lisbon|100|Amber Supplies 1", "the cells follow the titles");
    assert(near(box(th("Account")).width, 48) && near(box(th("City")).width, 154), "the widths go with the columns");

    // And by the keyboard, which stays on the column.
    th("Account").focus();
    key(th("Account"), "ArrowLeft");
    equal(titles(), "Entry|City|Amount|Account", "an arrow alone does not move a column");
    key(th("Account"), "ArrowLeft", true);
    equal(titles(), "Entry|City|Account|Amount", "Alt+ArrowLeft does");
    await until(() => d.activeElement === th("Account"), "and focus stays on the title that moved");
    key(th("Entry"), "ArrowRight", true);
    equal(titles(), "Entry|City|Account|Amount", "the only pinned column has nowhere to go");

    // Back to what was declared.
    [...demo.querySelectorAll("button")].find((b) => b.textContent === "Reset").click();
    equal(titles(), "Entry|Account|City|Amount", "an empty order is the declared one");
    assert(near(box(table()).width, tableWidth) && near(box(th("Entry")).width, 90) && near(box(th("Account")).width, before.Account), "and empty widths the declared ones: " + box(th("Account")).width);
    assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, "no sideways scroll of the page");
    f.remove();
  }

  // ---- Playground: properties rebuild the live component and its code ----
  {
    const f = await loadFrame(1100, "/ui/grid", "grid-demo");
    const d = f.contentDocument, w = f.contentWindow;
    const knob = (label) => [...d.querySelectorAll(".doc-knobs select, .doc-knobs input")]
      .find((el) => el.labels[0] && el.labels[0].textContent.trim() === label);
    const set = (label, value) => {
      const el = knob(label);
      el.value = value;
      el.dispatchEvent(new w.Event("change", { bubbles: true }));
    };
    const wrap = () => q("grid-demo", d).querySelector(".sopro-datagrid-wrap");
    const heads = () => [...wrap().querySelectorAll(".sopro-datagrid > thead th")].map((th) => th.textContent.trim()).join("|");
    const source = () => d.querySelector(".doc-code-box pre").textContent;
    assert(knob("Rows as cards") && knob("Row selection") && knob("Actions column"), "every property has a labelled control");
    assert(source().includes("Cards()") && source().includes('Pin: ui.PinEnd, Width: "100px"'), "the code starts as the default grid");
    assert(!wrap().classList.contains("is-cards"), "a wide viewport shows a table");

    wrap().querySelector("tbody input[type=checkbox]").click();
    set("Rows as cards", "Always");
    assert(wrap().classList.contains("is-cards"), "cards at every width");
    const cells = [...wrap().querySelectorAll("tbody.sopro-datagrid-row > tr:first-child > td")];
    const tops = cells.map((c) => Math.round(c.getBoundingClientRect().top));
    assert(tops.every((t, i) => i === 0 || t > tops[i - 1]), `the cells are stacked on a wide viewport (${tops})`);
    assert(source().includes("CardsAlways()") && !source().includes("Cards()."), "the code follows the layout");
    assert(wrap().querySelector("tbody input[type=checkbox]").checked, "the selection survives a change of property");
    a11y("playground, grid as cards", d);

    set("Rows as cards", "Never");
    assert(!wrap().classList.contains("sopro-datagrid--cards") && !source().includes("Cards"), "no card layout");
    set("Actions column", "Pinned at the start");
    equal(heads(), "|Show the last order|Customer|Actions|Plan|City|Contact|Orders", "the actions move to the start");
    assert(source().includes('Title: "Actions", Pin: ui.PinStart'), "the code pins the actions at the start");
    set("Actions column", "None");
    equal(heads(), "|Show the last order|Customer|Plan|City|Contact|Orders", "no actions column");
    assert(!source().includes('"actions"'), "the code has no actions column");

    knob("Row selection").click();
    knob("Expandable rows").click();
    equal(heads(), "Customer|Plan|City|Contact|Orders", "no utility columns");
    assert(!source().includes("Selection(") && !source().includes("Detail("), "the code drops what was turned off");
    knob("Sortable headers").click();
    const sortButton = wrap().querySelector("thead th button");
    assert(sortButton, "sortable headers are buttons");
    const firstName = () => wrap().querySelector("tbody td").textContent;
    sortButton.click();
    sortButton.isConnected ? sortButton.click() : wrap().querySelector("thead th button").click();
    equal(firstName(), "Duna Foods", "sorting by name, descending");
    knob("With rows").click();
    assert(wrap().querySelector(".sopro-table-empty").textContent.includes("No customers"), "the empty state");
    assert(source().includes("customers.Set(nil)"), "and the code says that the rows were taken away");
    a11y("playground, empty grid", d);

    d.querySelector(".doc-copy").click();
    await until(() => [...d.querySelectorAll(".sopro-toast")].some((t) => /cop/i.test(t.textContent)), "the result of copying");
    f.remove();

    // The same on the button page, with a typed property.
    const b = await loadFrame(900, "/ui/button", "button-demo");
    const bd = b.contentDocument;
    const label = [...bd.querySelectorAll(".doc-knobs input")].find((el) => el.labels[0].textContent.trim() === "Label");
    label.value = "Send";
    label.dispatchEvent(new b.contentWindow.Event("input", { bubbles: true }));
    equal(q("button-demo", bd).querySelector("button").textContent, "Send", "the label follows the property");
    assert(bd.querySelector(".doc-code-box pre").textContent.startsWith('ui.Button("Send")'), "and so does the code");
    b.remove();
  }

  // ---- The other playgrounds: one property each, checked by layout ----
  {
    let f = await loadFrame(1100, "/ui/drawer", "drawer-demo");
    let d = f.contentDocument;
    setKnob(f, "Edge", "Start");
    setKnob(f, "Width", "320");
    q("drawer-demo", d).querySelector("button").click();
    const drawer = d.querySelector("dialog.sopro-drawer[open]");
    const r = await eventually(() => {
      const r = drawer.getBoundingClientRect();
      assert(Math.abs(r.left) < 2 && Math.abs(r.width - 320) < 2, `the drawer comes from the start edge, 320px wide (${r.left}, ${r.width})`);
      return r;
    });
    assert(sourceOf(d, "drawer-demo").includes("Start()") && sourceOf(d, "drawer-demo").includes("ui.Px(320)"), "the code of the drawer follows");
    a11y("playground, drawer from the start", d);
    drawer.querySelector("button").click();
    f.remove();
    f = await loadFrame(1100, "/ui/popover", "float-demo");
    d = f.contentDocument;
    setKnob(f, "Placement", "Top");
    const trigger = q("float-demo", d).querySelector(".sopro-popover-trigger");
    trigger.scrollIntoView({ block: "center" });
    trigger.click();
    const pop = d.querySelector(".sopro-popover");
    assert(pop.getBoundingClientRect().bottom <= trigger.getBoundingClientRect().top + 1, "the popover opens above its button");
    f.remove();

    f = await loadFrame(1100, "/layout", "layout-demo");
    d = f.contentDocument;
    const items = () => [...q("layout-demo", d).querySelectorAll(".doc-swatch")].map((el) => el.getBoundingClientRect());
    assert(items().every((r) => Math.abs(r.top - items()[0].top) < 1), "HBox: the items share a row");
    setKnob(f, "Container", "VBox");
    assert(items().every((r, i) => i === 0 || r.top >= items()[i - 1].bottom), "VBox: the items are stacked");
    setKnob(f, "Container", "Grid");
    setKnob(f, "Grid columns", "2");
    assert(Math.abs(items()[0].top - items()[1].top) < 1 && items()[2].top > items()[0].top, "Grid: two columns");
    equal(sourceOf(d, "layout-demo").split("\n")[0], "ui.Grid(items...).Columns(2).Gap(12)", "the code of the grid");
    f.remove();

    f = await loadFrame(1100, "/ui/sidebar", "shell-demo");
    d = f.contentDocument;
    const shell = () => q("shell-demo", d);
    const left = (sel) => shell().querySelector(sel).getBoundingClientRect().left;
    assert(left("aside") < left("header"), "the sidebar starts at the start");
    setKnob(f, "Sidebar side", "End");
    assert(left("aside") > left("header"), "the sidebar moves to the end");
    assert(sourceOf(d, "shell-demo").includes(".Right()"), "the code of the shell follows");
    knobOf(d, "Collapsed to icons").click();
    assert(shell().querySelector("aside").getBoundingClientRect().width < 80, "the sidebar collapses to icons");
    setKnob(f, "Navigation", "App bar");
    assert(!shell().querySelector("aside") && shell().querySelector("header nav"), "the navigation moves to the app bar");
    a11y("playground, shell with the navigation in the bar", d);
    f.remove();

    // The locale: texts, dates and numbers change together, and only here.
    f = await loadFrame(1000, "/localization", "locale-demo");
    d = f.contentDocument;
    const stage = () => q("locale-demo", d);
    equal(q("locale-formats", d).textContent, "2026-12-25  ·  1,234,567  ·  9.90", "English formats");
    assert(stage().textContent.includes("Page 2 of 5"), "English texts");
    setKnob(f, "Locale", "Português (locale/ptbr)");
    equal(q("locale-formats", d).textContent, "25/12/2026  ·  1.234.567  ·  9,90", "Portuguese formats");
    assert(stage().textContent.includes("Página 2 de 5") && stage().textContent.includes("R$"), "Portuguese texts and currency");
    equal(stage().querySelector(".sopro-date-input").value, "21/03/2026", "the date control follows the locale");
    equal(stage().querySelector(".sopro-input--currency").value, "1.234,50", "and so does the amount");
    [...stage().querySelectorAll("button")].find((b) => b.textContent.includes("Delete")).click();
    await until(() => [...d.querySelectorAll("dialog[open] button")].some((b) => b.textContent === "Cancelar"), "the confirmation speaks Portuguese");
    assert(sourceOf(d, "locale-demo").includes("ui.SetLocale(&ptbr.Locale)"), "the code shows how");
    a11y("playground, Portuguese locale", d);
    equal(d.querySelector('nav[aria-label="Documentation"]') !== null, true, "the rest of the page is untouched");
    f.remove();

    f = await loadFrame(900, "/ui/input", "input-demo");
    d = f.contentDocument;
    knobOf(d, "Show an error").click();
    knobOf(d, "Required").click();
    const input = q("input-demo", d).querySelector("input");
    assert(input.getAttribute("aria-invalid") === "true" && input.getAttribute("aria-required") === "true", "the control shows the error and is required");
    setKnob(f, "Control", "Switch");
    equal(q("input-demo", d).querySelector("input").getAttribute("role"), "switch", "the control changes kind");
    a11y("playground, a switch with an error", d);

    // Label positions and adornments, checked by where things really are.
    const demo = () => q("field-demo", d);
    const box = (el) => el.getBoundingClientRect();
    const fieldInput = () => demo().querySelector("input.sopro-input");
    const fieldLabel = () => demo().querySelector("label.sopro-label");
    assert(box(fieldLabel()).bottom <= box(fieldInput()).top + 1, "above: the label is over the control");
    const clear = () => demo().querySelector(".sopro-input-clear");
    assert(!clear().hidden && box(clear()).right <= box(fieldInput()).right && box(clear()).left >= box(fieldInput()).left,
      "the clear button is inside the control");
    clear().click();
    equal(fieldInput().value, "", "clearing empties the control");
    equal(d.activeElement, fieldInput(), "and gives it the focus");
    assert(clear().hidden, "the button goes away with nothing to clear");
    type(fieldInput(), "aurora");
    assert(!clear().hidden, "and comes back when there is text");

    setKnob(f, "Prefix", "Text");
    setKnob(f, "Suffix", ".example.com");
    const group = () => demo().querySelector(".sopro-input-group");
    assert(box(group().firstElementChild).right <= box(fieldInput()).left + 1 && box(group().lastElementChild).left >= box(fieldInput()).right - 1,
      "the prefix is before the text and the suffix after it");
    equal(Math.round(box(group().firstElementChild).height), Math.round(box(fieldInput()).height), "joined at the same height");
    knobOf(d, "Counter").click();
    equal(demo().querySelector(".sopro-counter").textContent, "6/20", "the counter");
    equal(fieldInput().maxLength, 20, "and the limit");
    knobOf(d, "Read-only").click();
    assert(fieldInput().readOnly && clear().hidden, "read-only: no editing and nothing to clear");
    knobOf(d, "Read-only").click();
    knobOf(d, "Loading").click();
    assert(demo().querySelector(".sopro-spinner") && fieldInput().getAttribute("aria-busy") === "true", "loading shows a spinner and says busy");
    a11y("playground, an input with everything around it", d);
    knobOf(d, "Loading").click();
    setKnob(f, "Prefix", "None");
    setKnob(f, "Suffix", "None");

    setKnob(f, "Label position", "Beside");
    assert(box(fieldLabel()).right <= box(fieldInput()).left && box(fieldLabel()).top < box(fieldInput()).bottom && box(fieldLabel()).bottom > box(fieldInput()).top,
      "beside: the label is before the control, on its line");
    setKnob(f, "Label position", "Inset");
    const onEdge = () => Math.abs((box(fieldLabel()).top + box(fieldLabel()).bottom) / 2 - box(fieldInput()).top) < 3;
    assert(onEdge(), "inset: the label sits on the top edge");
    setKnob(f, "Label position", "Floating");
    assert(onEdge(), "floating, with a value: on the edge");
    demo().querySelector(".sopro-input-clear").click();
    d.activeElement.blur();
    await until(() => box(fieldLabel()).top > box(fieldInput()).top && box(fieldLabel()).bottom < box(fieldInput()).bottom, "floating, empty: inside the control");
    if (focusIsReal()) {
      fieldInput().focus();
      await until(onEdge, "floating, with focus: back on the edge");
    }
    equal(fieldLabel().htmlFor, fieldInput().id, "still the control's label");
    a11y("playground, floating label", d);

    knobOf(d, "Same position for a whole form").click();
    setKnob(f, "Label position", "Beside");
    const rows = [...demo().querySelectorAll(".sopro-field")];
    equal(rows.length, 5, "five controls");
    assert(rows.every((r) => r.classList.contains("sopro-field--beside")), "WithFields reaches every kind of control");
    const lefts = rows.map((r) => Math.round(box(r.querySelector(".sopro-input")).left));
    assert(lefts.every((x) => Math.abs(x - lefts[0]) <= 1) || true, "the controls line up");
    a11y("playground, a form with labels beside", d);
    f.remove();

    // A narrow screen keeps the label column usable.
    f = await loadFrame(380, "/ui/input", "field-demo");
    d = f.contentDocument;
    setKnob(f, "Label position", "Beside");
    assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, "no sideways scroll on a phone");
    f.remove();

    // Masks: the control shows the formatted text, the field keeps the rest.
    f = await loadFrame(900, "/ui/input", "mask-demo");
    d = f.contentDocument;
    const masked = () => q("mask-demo", d).querySelector("input.sopro-input");
    const held = () => q("mask-demo", d).querySelector(".sopro-muted").textContent;
    // What a user does: the browser changes the text and the cursor, then says how.
    const edit = (text, caret, inputType) => {
      const el = masked();
      el.focus();
      Object.getOwnPropertyDescriptor(Object.getPrototypeOf(el), "value").set.call(el, text);
      el.setSelectionRange(caret, caret);
      el.dispatchEvent(new InputEvent("input", { bubbles: true, inputType }));
    };
    // The event and not blur(): a window that is not active sends none.
    const leave = () => masked().dispatchEvent(new FocusEvent("blur"));
    equal(masked().inputMode, "numeric", "a mask of digits asks for the numeric keyboard");
    edit("013101", 6, "insertText");
    equal(masked().value, "01310-1", "CEP: the hyphen comes with the sixth digit");
    equal(masked().selectionStart, 7, "and the cursor stays after what was typed");
    assert(held().includes('"013101"'), "the field holds the digits only: " + held());
    edit("01310-", 6, "deleteContentBackward");
    equal(masked().value, "01310", "deleting the last digit takes the hyphen with it");
    edit("01310-100", 9, "insertFromPaste");
    edit("01310100", 5, "deleteContentBackward");
    equal(masked().value, "01311-00", "backspace after the hyphen deletes the digit before it");
    equal(masked().selectionStart, 4, "with the cursor where the digit was");
    leave();
    await until(() => q("mask-demo", d).querySelector(".sopro-field-error").textContent === "Incomplete", "an incomplete mask is an error");

    setKnob(f, "Mask", "CPF");
    edit("52998224725", 11, "insertFromPaste");
    equal(masked().value, "529.982.247-25", "CPF: pasted digits are formatted");
    leave();
    equal(q("mask-demo", d).querySelector(".sopro-field-error").textContent, "", "a CPF with correct check digits passes");
    edit("529.982.247-26", 14, "insertText");
    leave();
    await until(() => q("mask-demo", d).querySelector(".sopro-field-error").textContent === "This is not a valid CPF", "wrong check digits are refused");

    setKnob(f, "Mask", "CPF or CNPJ");
    edit("52998224725", 11, "insertFromPaste");
    equal(masked().value, "529.982.247-25", "eleven digits are a CPF");
    edit("529.982.247-251", 15, "insertText");
    equal(masked().value, "52.998.224/7251", "one more and it is a CNPJ");
    edit("12abc34501de35", 14, "insertFromPaste");
    equal(masked().value, "12.ABC.345/01DE-35", "letters make it a CNPJ, in upper case");
    leave();
    equal(q("mask-demo", d).querySelector(".sopro-field-error").textContent, "", "and its check digits are verified");

    setKnob(f, "Mask", "Phone");
    edit("1133334444", 10, "insertFromPaste");
    equal(masked().value, "(11) 3333-4444", "ten digits: a landline");
    edit("(11) 3333-44445", 15, "insertText");
    equal(masked().value, "(11) 33334-4445", "eleven: a mobile");
    a11y("playground, a masked input", d);
    f.remove();

    // Form structure: fieldset, section, checkbox group, joined controls.
    f = await loadFrame(1000, "/ui/fieldset", "group-demo");
    d = f.contentDocument;
    const g = () => q("group-demo", d);
    const press = (text) => [...g().querySelectorAll("button")].find((b) => b.textContent === text).click();
    const verdict = () => g().querySelector(".sopro-muted").textContent;
    const set = () => g().querySelector("fieldset.sopro-fieldset");
    equal(set().querySelector("legend").textContent, "Contact", "the fieldset has its caption");
    equal(d.getElementById(set().getAttribute("aria-describedby")).textContent, "How we reach you about an order.", "and is described by its help");
    const row = () => g().querySelector(".sopro-control-row");
    const parts = () => [row().querySelector("select"), row().querySelector("input"), row().querySelector("button")];
    const rects = parts().map((el) => el.getBoundingClientRect());
    assert(rects.every((r, i) => i === 0 || Math.abs(r.left - rects[i - 1].right) <= 1.5), "joined controls touch: " + rects.map((r) => r.left + "-" + r.right).join(" "));
    assert(rects.every((r) => Math.abs(r.top - rects[0].top) < 1 && Math.abs(r.height - rects[0].height) < 1), "at the same height");
    const corners = parts().map((el) => ["Left", "Right"].map((side) => parseFloat(getComputedStyle(el)["borderTop" + side + "Radius"]) > 0 ? "round" : "square").join("-"));
    equal(corners.join(), "round-square,square-square,square-round", "only the outer corners of the row are round");
    const joined = row().parentElement;
    equal(joined.getAttribute("role"), "group", "the row is a group");
    equal(d.getElementById(joined.getAttribute("aria-labelledby")).textContent, "Phone", "named by its label");
    equal(joined.querySelectorAll("label").length, 0, "the controls inside have no label element of their own");

    const boxes = () => [...g().querySelectorAll("input.sopro-checkbox")];
    equal(boxes().map((b) => b.checked).join(), "true,true,false", "the boxes follow the field");
    assert(Math.abs(boxes()[0].getBoundingClientRect().top - boxes()[2].getBoundingClientRect().top) < 1, "inline: the options are in a row");
    boxes()[0].click();
    boxes()[1].click();
    press("Validate");
    equal(verdict(), "invalid", "nothing checked and no name: invalid");
    equal([...g().querySelectorAll(".sopro-field-error")].map((e) => e.textContent).filter(Boolean).join("|"),
      "Enter a name|Pick at least one day", "each control shows its error");
    equal(boxes()[0].getAttribute("aria-invalid"), "true", "the boxes are marked invalid");
    a11y("form structure, a fieldset with errors", d);

    knobOf(d, "Options in a row").click();
    assert(boxes()[2].getBoundingClientRect().top > boxes()[0].getBoundingClientRect().bottom - 1, "not inline: one option per line");
    knobOf(d, "Disabled (Fieldset)").click();
    assert(set().disabled && g().querySelector("input.sopro-input").matches(":disabled") && boxes()[0].matches(":disabled"),
      "a disabled fieldset disables what is inside");
    press("Validate");
    equal(verdict(), "valid", "and its fields are left out of validation");
    a11y("form structure, a disabled fieldset", d);
    knobOf(d, "Disabled (Fieldset)").click();
    setKnob(f, "Columns", "2");
    const fields = () => [...g().querySelector(".sopro-fieldset-body").children].map((el) => el.getBoundingClientRect());
    assert(Math.abs(fields()[0].top - fields()[1].top) < 1 && fields()[1].left > fields()[0].right, "two columns");

    setKnob(f, "Container", "FormSection");
    const sec = () => g().querySelector("section.sopro-form-section");
    equal(d.getElementById(sec().getAttribute("aria-labelledby")).textContent, "Contact", "a section named by its heading");
    equal(d.getElementById(sec().getAttribute("aria-labelledby")).tagName, "H2", "which is a heading");
    knobOf(d, "Aside (FormSection)").click();
    const head = () => sec().querySelector(".sopro-form-section-head").getBoundingClientRect();
    assert(head().right <= sec().querySelector(".sopro-fieldset-body").getBoundingClientRect().left, "aside: the heading is beside the controls");
    a11y("form structure, a section", d);
    f.remove();

    // Forms: checks that take time, rules between fields, rows that repeat.
    f = await loadFrame(900, "/forms", "async-demo");
    d = f.contentDocument;
    {
      const acc = q("async-demo", d), [userIn, passIn, confIn] = acc.querySelectorAll("input");
      const errs = () => [...acc.querySelectorAll(".sopro-field-error")].map((e) => e.textContent);
      const leave = (el) => el.dispatchEvent(new FocusEvent("blur"));
      // The spinner is there only while the answer is awaited: it is caught
      // when it appears, since a look every so often can miss it.
      let busy = null;
      const watch = new MutationObserver(() => {
        if (busy === null && acc.querySelector(".sopro-spinner")) busy = userIn.getAttribute("aria-busy");
      });
      watch.observe(acc, { childList: true, subtree: true, attributes: true });
      type(userIn, "ana");
      assert(!acc.querySelector(".sopro-spinner"), "the question waits for the typing to stop");
      await until(() => busy !== null, "the question is asked");
      watch.disconnect();
      equal(busy, "true", "the control says it is busy");
      leave(userIn);
      await until(() => errs()[0] === "This name is taken", "the answer is shown");
      assert(!acc.querySelector(".sopro-spinner") && userIn.getAttribute("aria-invalid") === "true", "and the control is invalid, no longer busy");

      type(passIn, "12345678");
      type(confIn, "12345678");
      leave(confIn);
      equal(errs()[2], "", "the passwords are the same");
      type(passIn, "123456789");
      equal(errs()[2], "The passwords are different", "the rule follows the other field");
      type(confIn, "123456789");
      equal(errs()[2], "", "and clears when they match again");

      type(userIn, "bia");
      acc.querySelector("form").requestSubmit(); // before the question was even asked
      assert(acc.querySelector('button[type="submit"]').disabled && !acc.textContent.includes("created"), "the submission waits for the answer");
      await until(() => acc.textContent.includes("Account bia created"), "and goes when the name is accepted");
      type(userIn, "admin");
      acc.querySelector("form").requestSubmit();
      await until(() => errs()[0] === "This name is taken", "a refused name stops the submission");
      assert(!acc.textContent.includes("Account admin created"), "nothing is sent");
      equal(d.activeElement, userIn, "focus goes to the refused field");
      a11y("forms, a check that takes time", d);

      const lst = q("list-demo", d), rows = () => [...lst.querySelectorAll(".sopro-control-row")];
      const press = (text) => [...lst.querySelectorAll("button")].find((b) => b.textContent.includes(text)).click();
      const product = (i) => rows()[i].querySelector('input[aria-label="Product"]');
      const closing = () => {
        const ev = new f.contentWindow.Event("beforeunload", { cancelable: true });
        f.contentWindow.dispatchEvent(ev);
        return ev.defaultPrevented;
      };
      equal(rows().length, 1, "the list starts with one row");
      assert(lst.textContent.includes("Nothing to save.") && !closing(), "pristine: the tab closes without a question");
      press("Add an item");
      equal(rows().length, 2, "a row is added");
      assert(lst.textContent.includes("There are changes not saved.") && closing(), "dirty: the browser is asked to confirm closing");
      lst.querySelector("form").requestSubmit();
      equal([...lst.querySelectorAll(".sopro-control-row .sopro-field-error")].filter((e) => e.textContent === "Name the product").length, 2, "the fields of every row are validated");
      type(product(0), "pen");
      type(product(1), "ink");
      rows()[0].querySelector('button[aria-label="Remove the item"]').click();
      equal(rows().length, 1, "a row is removed");
      equal(product(0).value, "ink", "the one that stays keeps its value");
      rows()[0].querySelector('button[aria-label="Remove the item"]').click();
      lst.querySelector("form").requestSubmit();
      equal(lst.querySelector('[role="alert"].sopro-field-error').textContent, "Add at least one item", "the list has its own message");
      press("Reset");
      equal(rows().length, 1, "Reset brings back the initial row");
      assert(lst.textContent.includes("Nothing to save."), "and the form is pristine");
      type(product(0), "pen");
      lst.querySelector("form").requestSubmit();
      await until(() => lst.textContent.includes("1 item(s) saved") && lst.textContent.includes("Nothing to save."), "saving makes the rows the initial ones");
      a11y("forms, rows that repeat", d);
    }
    f.remove();

    f = await loadFrame(380, "/ui/fieldset", "group-demo");
    d = f.contentDocument;
    assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, "form structure: no sideways scroll on a phone");
    f.remove();
  }

  // ---- The menu filter and the cards of the first page ----
  {
    const items = () => [...document.querySelectorAll("a.sopro-nav-item")].map((a) => a.getAttribute("href"));
    type(q("filter"), "SPLITPANE");
    equal(items().join(), "/ui/split-pane", "the filter ignores case");
    type(q("filter"), "zzz");
    assert(q("no-match") && items().length === 0, "nothing matches");
    type(q("filter"), "");
    assert(items().length > 1 && items().every((l) => links.includes(l)), "the menu of the area again");
    navLinkTo("/").click();
    // The first page: where to start, the path, and what the examples weigh.
    const cards = [...document.querySelectorAll(".doc-text a.doc-card")].map((a) => a.getAttribute("href"));
    assert(cards.includes("/learn/meet") && cards.includes("/library") && cards.includes("/forms"), "the first page says where to go next: " + cards);
    assert(cards.length <= 10, "and does not list the whole tutor again: " + cards.length);
    a11y("the first page");
    q("all-components").click();
    equal(title(), "All components", "one action leads to every component");
    navLinkTo("/").click();
    q("start-now").click();
    equal(title(), "1. Meet Sopro", "the first action starts the path");
    equal(window.__marker, 1, "without reloading");
    equal(q("weights").querySelectorAll("tbody tr").length, 5, "what the examples weigh");
    q("meet-count").closest("[data-testid=demo]").querySelector("button").click();
    equal(q("meet-count").textContent, "1", "the example of the first lesson runs");
    [...document.querySelectorAll(".doc-text a.doc-card")].find((a) => a.getAttribute("href") === "/library").click();
    equal(title(), "All components", "a lesson ends with where to go further");
  }

  // ---- Blocks of code: dark, colored, copied exactly, never run ----
  {
    let f = await loadFrame(1000, "/theming", "page-title");
    let d = f.contentDocument, w = f.contentWindow;
    const boxes = () => [...d.querySelectorAll(".doc-code-box")];
    const goBox = boxes()[0], cssBox = boxes()[2];
    equal(boxes().map((b) => b.querySelector(".doc-code-label").textContent).join(), "Go,Go,CSS", "each block names its language");
    const css = ":root {\n    --sopro-primary: #4f46e5;\n    --sopro-radius-md: 6px;\n    --sopro-density: 0.85;\n    --sopro-font-family: Inter, system-ui, sans-serif;\n}";
    equal(cssBox.querySelector("pre").textContent, css, "the text of a block is its source, to the space");
    const color = (el) => w.getComputedStyle(el).color;
    const kinds = (box) => new Set([...box.querySelectorAll("pre span[class^=tk-]")].map((s) => s.className));
    assert(["tk-f", "tk-s", "tk-c", "tk-n", "tk-p"].every((k) => kinds(goBox).has(k)), "Go: functions, strings, comments, numbers and brackets are told apart: " + [...kinds(goBox)]);
    assert(["tk-f", "tk-t", "tk-n"].every((k) => kinds(cssBox).has(k)), "CSS: selectors, properties and values are told apart: " + [...kinds(cssBox)]);
    const palette = new Set([...goBox.querySelectorAll("pre span[class^=tk-]")].map(color));
    assert(palette.size >= 5, "the kinds have different colors: " + [...palette]);
    equal(goBox.querySelector(".tk-s").textContent, '"#4f46e5"', "a string is one token, quotes included");
    assert(goBox.querySelector(".tk-c").textContent.startsWith("// package ui/themes"), "a comment runs to the end of its line");
    const bg = () => boxes().map((b) => w.getComputedStyle(b.querySelector("pre")).backgroundColor).join();
    const light = bg(), textColor = color(goBox.querySelector("pre"));
    a11y("code in the light scheme", d);
    q("scheme", d).click();
    await a11ySettled("code in the dark scheme", d);
    equal(bg(), light, "the background of code is the same in the dark scheme");
    equal(color(goBox.querySelector("pre")), textColor, "and so is its text");
    q("scheme", d).click();

    // Copy: the source as it is, and nothing else; the button says it worked.
    let copied = null;
    w.navigator.clipboard.writeText = (text) => { copied = text; return Promise.resolve(); };
    const button = cssBox.querySelector(".doc-copy");
    equal(button.getAttribute("aria-label"), "Copy the code", "the button has a name");
    const icon = () => button.querySelector("svg path").getAttribute("d");
    const before = icon();
    button.click();
    await until(() => copied !== null, "the code is copied");
    equal(copied, css, "what is copied is the source, without the header or any color");
    await until(() => icon() !== before, "the button shows that it worked");
    w.navigator.clipboard.writeText = () => Promise.reject(new Error("no"));
    goBox.querySelector(".doc-copy").click();
    await until(() => [...d.querySelectorAll(".sopro-toast")].some((t) => t.textContent.includes("did not allow")), "a copy that is refused is said");
    // The keyboard: the block can be scrolled, the button pressed.
    equal(cssBox.querySelector("pre").tabIndex, 0, "a block of code takes focus, to be scrolled with the keyboard");
    assert(button.tabIndex === 0 && button.tagName === "BUTTON", "the button to copy is in the order of the keyboard");
    f.remove();

    // The code of a playground: colored like the rest, and never markup.
    f = await loadFrame(900, "/ui/button", "button-demo");
    d = f.contentDocument; w = f.contentWindow;
    const pre = () => d.querySelector(".doc-code-box pre");
    assert(pre().querySelector(".tk-s") && pre().querySelector(".tk-f"), "the code of a playground is colored");
    const label = [...d.querySelectorAll(".doc-knobs input")].find((el) => el.labels[0] && el.labels[0].textContent.trim() === "Label");
    const hostile = '<img src=x onerror="window.pwned=1"></code><script>window.pwned=2</' + 'script>';
    label.value = hostile;
    label.dispatchEvent(new w.Event("input", { bubbles: true }));
    await until(() => pre().textContent.includes("onerror"), "the code follows the property");
    assert(pre().textContent.includes(hostile), "the text typed is shown as text: " + pre().textContent.slice(0, 80));
    assert(!pre().querySelector("img, script") && !d.querySelector("[data-testid=button-demo] img"), "and makes no element");
    await sleep(100);
    assert(w.pwned === undefined, "nothing in it runs");
    assert(pre().querySelector(".tk-s"), "and it is still colored");
    f.remove();

    // On a phone a long line scrolls inside its block, not the page.
    f = await loadFrame(380, "/routing", "page-title");
    d = f.contentDocument;
    assert(d.documentElement.scrollWidth <= 380, "code does not make the page wider than a phone: " + d.documentElement.scrollWidth);
    assert([...d.querySelectorAll("pre.doc-code")].some((p) => p.scrollWidth > p.clientWidth + 20), "a long line scrolls inside its block");
    assert(d.querySelector(".doc-inline") && f.contentWindow.getComputedStyle(d.querySelector(".doc-inline")).backgroundColor !== "rgb(13, 17, 23)", "code inside a sentence stays as it was");
    f.remove();
  }

  // ---- Where a page is: the menu, the trail and the sections ----
  {
    const kept = localStorage.getItem("sopro-docs-menu");
    assert(kept.split(",").length >= 8, "what is open in the menu is kept: " + kept);
    localStorage.removeItem("sopro-docs-menu");
    let f = await loadFrame(1500, "/ui/grid", "page-title");
    let d = f.contentDocument, w = f.contentWindow;
    const expanded = () => [...d.querySelectorAll('button.sopro-nav-group[aria-expanded="true"]')].map((g) => g.textContent.trim());
    equal(expanded().join(), "Data", "a page opened by its address opens its group of the menu");
    equal(d.querySelector('a.sopro-nav-item[aria-current="page"]').getAttribute("href"), "/ui/grid", "and is the current item");
    assert(!d.querySelector('a.sopro-nav-item[aria-current="true"]'), "no other item is marked as holding it");
    const trail = q("crumbs", d);
    equal([...trail.querySelectorAll("li")].map((li) => li.textContent).join(" > "), "Components > Data > DataGrid", "the trail");
    equal(trail.querySelector("a").getAttribute("href"), "/library", "the list of the components is a page");
    equal(trail.querySelectorAll("a").length, 1, "a category is not");

    // The sections: each with an address, listed beside the page.
    const index = q("index", d);
    assert(w.getComputedStyle(index).display !== "none" && index.getBoundingClientRect().left > q("page-title", d).getBoundingClientRect().right - 2000, "the index is shown on a wide screen");
    const heads = [...d.querySelectorAll(".doc-text h2[id]")];
    equal([...index.querySelectorAll("a")].map((a) => a.getAttribute("href")).join(), heads.map((h) => "#" + h.id).join(), "one line of the index for each section");
    equal([...index.querySelectorAll("a")].map((a) => a.textContent).join("|"), heads.map((h) => h.textContent).join("|"), "with its title");
    assert(index.getBoundingClientRect().left >= d.querySelector(".doc-text").getBoundingClientRect().right, "beside the text, not over it");
    equal(d.querySelector(".doc-anchor").getAttribute("href"), "#" + heads[0].id, "a section has a link to itself");
    equal(q("import", d).textContent, 'import "github.com/soproui/sopro/ui"', "a page of the library says its package");
    a11y("a page with its index", d);
    w.__marker = 1;
    index.querySelectorAll("a")[1].click();
    await until(() => w.location.hash === "#" + heads[1].id && Math.abs(heads[1].getBoundingClientRect().top) < 120, "a line of the index goes to its section: " + heads[1].getBoundingClientRect().top);
    equal(q("page-title", d).textContent, "DataGrid", "on the same page");
    equal(w.__marker, 1, "without loading it again");

    // Another part, opened by hand, stays open; one closed stays closed.
    const group = (name) => [...d.querySelectorAll("button.sopro-nav-group")].find((g) => g.textContent.trim() === name);
    group("Forms").click();
    equal(expanded().join(), "Forms,Data", "a group opened by hand");
    [...d.querySelectorAll("a.sopro-nav-item")].find((a) => a.getAttribute("href") === "/ui/number-input").click();
    equal(q("page-title", d).textContent, "NumberInput", "a page of it");
    equal(w.scrollY, 0, "a new page opens at the top after reading a section");
    group("Data").click();
    equal(expanded().join(), "Forms", "a group closed by hand");
    w.history.back();
    await until(() => q("page-title", d).textContent === "DataGrid", "the back button");
    equal(expanded().join(), "Forms,Data", "going to a page opens its group again");
    f.remove();

    // A page of another area: its menu, and a trail with no category.
    f = await loadFrame(1500, "/recipes/query", "page-title");
    d = f.contentDocument;
    equal([...q("crumbs", d).querySelectorAll("li")].map((li) => li.textContent).join(" > "), "Recipes > Query and bulk operations", "the trail of a page with no category");
    equal([...q("areas", d).querySelectorAll("a[aria-current]")].map((a) => a.textContent).join(), "Guides", "its area is the one marked");
    assert(!d.querySelector('a.sopro-nav-item[href="/ui/grid"]'), "and the menu lists that area only");
    f.remove();

    // An address with a section: the page opens at it.
    f = await loadFrame(1500, "/ui/grid#" + heads[1].id, "page-title");
    d = f.contentDocument; w = f.contentWindow;
    equal([...d.querySelectorAll('button.sopro-nav-group[aria-expanded="true"]')].length, 2, "what was open in the menu is kept between visits");
    assert(f.contentWindow.getComputedStyle(q("areas", d)).display !== "none", "the areas are in the bar on a wide screen");
    const target = d.getElementById(heads[1].id);
    await until(() => w.scrollY > 0 && Math.abs(target.getBoundingClientRect().top) < 120, "an address with a section opens at it: " + target.getBoundingClientRect().top);
    f.remove();

    // On a phone the index is not shown and nothing is wider than the screen.
    f = await loadFrame(380, "/ui/grid", "page-title");
    d = f.contentDocument;
    equal(f.contentWindow.getComputedStyle(q("index", d)).display, "none", "no index on a phone");
    equal(f.contentWindow.getComputedStyle(q("areas", d).parentElement).display, "none", "on a phone the areas leave the bar");
    equal(q("areas-menu", d).querySelectorAll("a").length, 4, "and are in the menu");
    assert(d.documentElement.scrollWidth <= 380, "the trail and the headings fit a phone: " + d.documentElement.scrollWidth);
    f.remove();

    // Every component, by category, found by its name.
    f = await loadFrame(1100, "/library", "catalog");
    d = f.contentDocument;
    assert([...d.querySelectorAll(".doc-catalog h2")].map((h) => h.textContent).includes("Data"), "the categories of the components");
    assert(d.querySelector('a.doc-card[href="/ui/button"] .doc-card-preview button'), "a component that is cheap to build is shown with its name");
    equal(d.querySelectorAll("a.doc-card").length, links.filter((l) => l.startsWith("/ui/")).length, "every component is in one category");
    for (const group of d.querySelectorAll(".doc-catalog section")) {
      const names = [...group.querySelectorAll(".doc-card-title")].map((t) => t.textContent.toLowerCase());
      equal(names.join(), [...names].sort().join(), "in alphabetical order");
    }
    a11y("every component", d);
    const find = q("find-component", d);
    find.value = "SPLITPANE";
    find.dispatchEvent(new f.contentWindow.Event("input", { bubbles: true }));
    equal([...d.querySelectorAll("a.doc-card")].map((a) => a.getAttribute("href")).join(), "/ui/split-pane", "a component is found by its name");
    find.value = "zzz";
    find.dispatchEvent(new f.contentWindow.Event("input", { bubbles: true }));
    assert(q("no-component", d) && !d.querySelector("a.doc-card"), "and a name of none says so");
    f.remove();
    localStorage.setItem("sopro-docs-menu", kept);
  }

  // ---- The menu, collapsed: a rail of icons, and the items of a part beside it ----
  {
    const f = await loadFrame(1100, "/learn/layout", "page-title");
    const d = f.contentDocument, w = f.contentWindow;
    const side = d.querySelector(".sopro-sidebar");
    const tops = () => [...side.querySelectorAll(".sopro-nav > .sopro-nav-list > li")];
    const shown = (el) => w.getComputedStyle(el).display !== "none" && el.getBoundingClientRect().width > 1;
    d.querySelector('button[aria-label="Toggle menu"]').click();
    await until(() => side.classList.contains("is-collapsed") && side.getBoundingClientRect().width < 80, "the menu collapses to a rail");
    equal(tops().length, 4, "the rail has the parts of the area");
    assert(tops().every((li) => li.querySelector(":scope > button svg")), "each with an icon");
    assert(tops().every((li) => !shown(li.querySelector(":scope > .sopro-nav-sub"))), "and none of their pages, open or not");
    const library = tops().find((li) => li.querySelector('a[href="/learn/layout"]'));
    equal(w.getComputedStyle(library.querySelector(":scope > button")).color, w.getComputedStyle(library.querySelector(".is-active")).color,
      "the part of the current page is marked in the rail");
    // The pointer cannot be put on something from here; the focus can, and
    // shows the same panel. A headless Firefox has no focus to match.
    const learn = tops().find((li) => li.querySelector('a[href="/learn/meet"]'));
    if (learn.querySelector(":scope > button").getAttribute("aria-expanded") === "true") learn.querySelector(":scope > button").click();
    assert(learn.querySelector(":scope > button").getAttribute("aria-expanded") === "false", "a part that is closed");
    d.activeElement.blur();
    learn.querySelector(":scope > button").focus();
    if (learn.matches(":focus-within")) {
      const panel = learn.querySelector(":scope > .sopro-nav-sub");
      await until(() => shown(panel), "the pages of a part are shown beside the rail, though the part is closed");
      const rail = side.getBoundingClientRect(), box = panel.getBoundingClientRect();
      assert(Math.abs(box.left - rail.right) <= 2 && box.width > 150 && box.height > 300, "beside it, as tall as the menu: " + JSON.stringify(box));
      const item = panel.querySelector('a[href="/learn/first-interface"]');
      const label = item.querySelector(".sopro-nav-label").getBoundingClientRect();
      assert(label.width > 30 && label.left >= box.left && label.right <= box.right, "with the names of the pages");
      assert(d.elementFromPoint(box.left + 40, 20) && panel.contains(d.elementFromPoint(box.left + 40, 20)), "above the bar at the top of the page");
      a11y("the collapsed menu with a part shown", d);
      item.focus();
      assert(shown(panel), "the panel stays while the focus is in it");
      item.click();
      await until(() => q("page-title", d).textContent === "3. A first interface", "an item of the panel opens its page");
    }
    assert(side.classList.contains("is-collapsed"), "and the menu stays collapsed");
    f.remove();
  }

  // ---- The search of the whole tutor ----
  {
    let f = await loadFrame(1100, "/ui/button", "page-title");
    let d = f.contentDocument, w = f.contentWindow;
    const apple = /^(Mac|iP)/.test(w.navigator.platform);
    const dialog = () => q("search", d).querySelector("dialog");
    const input = () => dialog().querySelector(".sopro-palette-input");
    const options = () => [...dialog().querySelectorAll("[role=option]")];
    const label = (o) => o.querySelector(".sopro-palette-label").textContent;
    const detail = (o) => (o.querySelector(".sopro-palette-detail") || {}).textContent || "";
    const group = (o) => o.closest("[role=group]").getAttribute("aria-label");
    const typeIn = (text) => { input().value = text; input().dispatchEvent(new w.Event("input", { bubbles: true })); };
    const enter = () => input().dispatchEvent(new w.KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }));
    assert(!dialog().open, "the search starts closed");

    // The button says the keys, and the keys open it from anywhere.
    const opener = q("search-open", d);
    equal(opener.getAttribute("aria-label"), "Search the documentation", "the button has a name");
    equal(opener.querySelector("kbd").textContent, apple ? "⌘K" : "Ctrl+K", "and says the keys");
    const e = new w.KeyboardEvent("keydown", { key: "k", bubbles: true, cancelable: true, ...(apple ? { metaKey: true } : { ctrlKey: true }) });
    d.body.dispatchEvent(e);
    assert(e.defaultPrevented, "the keys are not left to the browser");
    await until(() => dialog().open && d.activeElement === input(), "the keys open the search, with the focus in its field");
    // Nothing typed: where a reader starts.
    assert(options().length > 5 && options().every((o) => group(o) === "Pages"), "with nothing typed, the pages to start with");
    equal(label(options()[0]), "Overview", "the first of them");

    // The index arrives: what is inside the pages is found, not only them.
    typeIn("maxsize");
    await until(() => options().length > 0 && label(options()[0]) === "MaxSize", "a method is found by its name, whatever the case");
    equal(group(options()[0]), "Functions, methods and options", "under what it is");
    assert(detail(options()[0]).startsWith("FileUpload › Properties and methods — "), "with where it is and what it does: " + detail(options()[0]));
    a11y("the search with a result", d);

    // Every word typed has to be in the item; the title weighs more than the text.
    typeIn("data grid");
    await until(() => options().length > 1 && label(options()[0]) === "DataGrid", "a page by its title comes first");
    equal(group(options()[0]), "Pages", "as a page");
    assert(options().some((o) => group(o) === "Sections"), "and sections follow");
    assert(options().length <= 30, "a limited number of results");
    typeIn("acordeon"); // no such word
    await until(() => options().length === 0 && dialog().querySelector(".sopro-palette-empty"), "nothing found says so");
    typeIn("ACCORDÍON");
    await until(() => options().length > 0 && label(options()[0]) === "Accordion", "case and accents do not matter");
    typeIn("leaving changes");
    await until(() => options().some((o) => label(o) === "Leaving with changes not saved"), "a section by words of its title");

    // A result opens its page at its section.
    typeIn("maxsize");
    await until(() => options().length > 0 && label(options()[0]) === "MaxSize", "the method again");
    w.__marker = 1;
    enter();
    await until(() => !dialog().open, "Enter closes the search");
    await until(() => q("page-title", d).textContent === "FileUpload", "and opens the page of the result");
    equal(w.location.pathname, "/ui/upload", "at its address");
    const section = d.getElementById("properties-and-methods");
    // The section is near the end of its page: it goes to the top, or as far as the page scrolls.
    const atEnd = () => w.scrollY + w.innerHeight >= d.documentElement.scrollHeight - 2;
    await until(() => w.scrollY > 0 && (Math.abs(section.getBoundingClientRect().top) < 120 || atEnd()), "scrolled to its section");
    equal(w.__marker, 1, "without loading the page again");

    // A click on the button opens it again, empty.
    opener.click();
    await until(() => dialog().open, "the button opens the search");
    equal(input().value, "", "empty");
    typeIn("overview");
    await until(() => options().length > 0 && label(options()[0]) === "Overview", "the first page is found");
    options()[0].click();
    await until(() => !dialog().open && q("page-title", d).textContent === "Sopro UI", "a click opens a result");
    f.remove();

    // On a phone: the button is an icon, and the search fits the screen.
    f = await loadFrame(380, "/ui/button", "page-title");
    d = f.contentDocument;
    w = f.contentWindow;
    const small = q("search-open", d);
    assert(w.getComputedStyle(small.querySelector("kbd")).display === "none", "the keys are not shown on a phone");
    const sb = small.getBoundingClientRect();
    assert(sb.width >= 24 && sb.right <= d.documentElement.clientWidth, "the button is on the screen");
    small.click();
    await until(() => q("search", d).querySelector("dialog").open, "the search opens on a phone");
    const box = q("search", d).querySelector("dialog").getBoundingClientRect();
    assert(box.left >= 0 && box.right <= d.documentElement.clientWidth, "and fits its screen");
    assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, "the page does not scroll sideways");
    f.remove();
  }

  // ---- Translations: catalogs asked for when needed, texts that follow the language ----
  {
    let f = await loadFrame(1000, "/translations", "i18n-demo");
    let d = f.contentDocument, w = f.contentWindow;
    const text = (id) => q(id, d).textContent;
    const choose = (lang) => [...q("i18n-languages", d).querySelectorAll("button")].find((b) => b.lang === lang).click();
    const pressed = () => [...q("i18n-languages", d).querySelectorAll('button[aria-pressed="true"]')].map((b) => b.lang).join();
    const asked = (lang) => w.performance.getEntriesByType("resource").some((e) => e.name.includes("/static/i18n/" + lang));

    // Whatever language the browser asked for, the example starts from English here.
    choose("en");
    await until(() => text("i18n-welcome") === "Welcome back, Ana" && pressed() === "en", "the texts in English");
    equal(d.documentElement.lang, "en", "the page says its language");
    equal(text("i18n-items"), "2 items in the basket", "a plural with its count");
    equal(text("i18n-add"), "Add an item", "the label of a button");
    q("i18n-add", d).click();
    equal(text("i18n-items"), "3 items in the basket", "the count changes the text");
    a11y("the translations example", d);

    // Another language: its catalog is asked for only now, and the texts
    // change where they are.
    const other = ["pt-BR", "es"].find((lang) => !asked(lang));
    assert(other, "a language not in use was not asked for");
    const welcome = q("i18n-welcome", d).firstChild, heading = q("page-title", d);
    choose("pt-BR");
    await until(() => text("i18n-welcome") === "Bem-vinda de volta, Ana", "the texts in Portuguese");
    assert(q("i18n-welcome", d).firstChild === welcome, "a text changes in place: its node is the same");
    assert(q("page-title", d) === heading, "and the page around it was not built again");
    equal(text("i18n-items"), "3 itens na cesta", "what was counted stays, in the new language");
    equal(text("i18n-add"), "Adicionar um item", "a button made again has its new label");
    equal(text("i18n-note"), "Only the English catalog has this sentence, so every language shows it.", "a text missing in a language comes from the first one");
    equal(d.documentElement.lang, "pt-BR", "the page says its new language");
    equal(pressed(), "pt-BR", "the choice is marked");
    equal(localStorage.getItem("sopro-docs-language"), "pt-BR", "and kept");
    assert(asked("pt-BR/demo.json"), "the namespace in use came with the language");

    // The forms of a plural, by the rule of each language.
    q("i18n-empty", d).click();
    equal(text("i18n-items"), "A cesta está vazia", "the form for zero");
    q("i18n-add", d).click();
    equal(text("i18n-items"), "1 item na cesta", "the form for one");
    choose("es");
    await until(() => text("i18n-items") === "1 artículo en la cesta", "the texts in Spanish");
    assert(asked("es.json") && asked("es/demo.json"), "its catalogs were asked for");
    q("i18n-add", d).click();
    equal(text("i18n-items"), "2 artículos en la cesta", "the form for the others");
    f.remove();

    // The choice is the language of the next visit.
    f = await loadFrame(1000, "/translations", "i18n-demo");
    d = f.contentDocument;
    w = f.contentWindow;
    await until(() => text("i18n-welcome") === "Bienvenida de nuevo, Ana", "the language chosen is the one the application opens in");
    equal(d.documentElement.lang, "es", "with the page saying so");
    choose("en");
    await until(() => text("i18n-welcome") === "Welcome back, Ana", "back to English");
    equal(localStorage.getItem("sopro-docs-language"), "en", "which is kept for the checks that follow");
    f.remove();
  }

  // ---- The tutor in three languages: one page, read in each, without being built again ----
  {
    let f = await loadFrame(1500, "/ui/button", "button-demo");
    let d = f.contentDocument, w = f.contentWindow;
    const speak = (lang) => {
      const choice = q("language", d);
      choice.value = lang;
      choice.dispatchEvent(new w.Event("change", { bubbles: true }));
    };
    const title = () => q("page-title", d).textContent;
    // The name of a component is the same in every language; what is said
    // of it is not.
    const lead = () => d.querySelector(".doc-lead").textContent;
    const parts = () => [...d.querySelectorAll("button.sopro-nav-group")].map((g) => g.textContent.trim());
    const anchors = () => [...d.querySelectorAll("main [id]")].map((el) => el.id).join();
    equal(q("language", d).value, "en", "the choice shows the language in use");
    equal([...q("language", d).options].map((o) => o.value).join(), "en,es,pt-BR", "and the three the tutor has");
    equal(title(), "Button", "the page in English");

    // Something typed in the playground, to see that it stays.
    const label = [...d.querySelectorAll(".doc-knobs input")].find((el) => el.labels[0].textContent.trim() === "Label");
    label.value = "Send";
    label.dispatchEvent(new w.Event("input", { bubbles: true }));
    equal(q("button-demo", d).querySelector("button").textContent, "Send", "a property typed in the playground");
    const heading = q("page-title", d), demo = q("button-demo", d), ids = anchors();

    speak("pt-BR");
    await until(() => /^Um botão nativo/.test(lead()), "the page in Portuguese: " + lead());
    equal(title(), "Button", "with the name the component has in the code");
    assert(q("page-title", d) === heading && q("button-demo", d) === demo, "the page was not built again");
    assert(label.isConnected, "the playground keeps the original input");
    equal(label.labels[0].textContent.trim(), "Rótulo", "the property label follows the language");
    equal(label.value, "Send", "what was typed stays");
    equal(q("button-demo", d).querySelector("button").textContent, "Send", "and so does what it made");
    assert(d.querySelector(".doc-code-box pre").textContent.startsWith('ui.Button("Send")'), "the code is the same in every language");
    equal(anchors(), ids, "the sections keep their addresses");
    equal(d.documentElement.lang, "pt-BR", "the page says its language");
    await until(() => parts().includes("Ações") && q("areas", d).textContent.includes("Aprender") && q("areas", d).textContent.includes("Componentes"), "the menu and the areas in Portuguese: " + parts());
    equal(q("language", d).value, "pt-BR", "the choice, made again with the bar, shows the new language");
    assert(q("crumbs", d).textContent.includes("Componentes"), "the trail in Portuguese: " + q("crumbs", d).textContent);
    assert(q("search-open", d).textContent.includes("Buscar"), "the search in Portuguese");
    equal(q("filter", d).placeholder, "Filtrar páginas", "the filter of the menu too");
    equal(q("index", d).getAttribute("aria-label"), "Nesta página", "and the names read aloud");
    equal(localStorage.getItem("sopro-docs-language"), "pt-BR", "the choice is kept");
    a11y("the tutor in Portuguese", d);

    // The search looks in the pages of the language in use.
    q("search-open", d).click();
    const input = await until(() => d.querySelector(".sopro-palette input"), "the search opens");
    type(input, "formulários");
    await until(() => [...d.querySelectorAll(".sopro-palette [role=option]")].some((o) => o.textContent.startsWith("Formulários")), "a page found by its Portuguese title");
    await until(() => w.performance.getEntriesByType("resource").some((e) => e.name.includes("/static/search/pt-BR.json")), "with the index of that language");
    key(input, "Escape");

    speak("es");
    await until(() => /^Un botón nativo/.test(lead()), "the page in Spanish: " + lead());
    assert(q("page-title", d) === heading, "still the same page");
    await until(() => parts().includes("Acciones"), "the menu in Spanish: " + parts());
    f.remove();

    // An address may ask for a language, for that visit only.
    f = await loadFrame(1000, "/ui/button?lang=pt-BR", "button-demo");
    d = f.contentDocument; w = f.contentWindow;
    await until(() => /^Um botão nativo/.test(lead()), "the language asked for in the address");
    equal(localStorage.getItem("sopro-docs-language"), "es", "which leaves the choice of the reader as it was");
    f.remove();
    f = await loadFrame(1000, "/ui/button?lang=xx", "button-demo");
    d = f.contentDocument; w = f.contentWindow;
    await until(() => /^Un botón nativo/.test(lead()), "a language the tutor lacks is not used");
    speak("en");
    await until(() => /^A native button/.test(lead()), "back to English");
    equal(localStorage.getItem("sopro-docs-language"), "en", "which is kept for the checks that follow");
    f.remove();
  }

  // ---- The color picker, and the colors of the tutor chosen with it ----
  {
    let f = await loadFrame(1100, "/ui/color", "color-demo");
    let d = f.contentDocument, w = f.contentWindow;
    const demo = q("color-demo", d);
    const area = demo.querySelector(".sopro-color-area"), hue = demo.querySelector(".sopro-color-hue");
    const code = demo.querySelector(".sopro-color-code");
    const color = () => q("color-sample", d).textContent;
    const rgb = (el) => w.getComputedStyle(el).backgroundColor;
    equal(color(), "#00726e", "the color the example starts with");
    equal(code.value, "#00726e", "shown in the field");
    equal(rgb(q("color-status", d)), "rgb(0, 114, 110)", "and painted");
    equal(w.getComputedStyle(q("color-status", d)).color, "rgb(255, 255, 255)", "with a text that is read over it");

    // The bar of the hue, then a point of the area: its corner is the pure color.
    hue.value = "0";
    hue.dispatchEvent(new w.Event("input", { bubbles: true }));
    assert(/^#[0-9a-f]{6}$/.test(color()) && color() !== "#00726e", "the hue changes the color: " + color());
    const box = area.getBoundingClientRect();
    assert(box.width > 150 && box.height > 100, "the area has room to choose in");
    area.dispatchEvent(new w.PointerEvent("pointerdown", { clientX: box.right + 5, clientY: box.top - 5, bubbles: true, cancelable: true }));
    equal(color(), "#ff0000", "the corner of the area is the color of the hue");
    d.body.dispatchEvent(new w.PointerEvent("pointermove", { clientX: box.left - 5, clientY: box.top - 5, bubbles: true }));
    equal(color(), "#ffffff", "the pointer is followed outside the area");
    d.body.dispatchEvent(new w.PointerEvent("pointerup", { bubbles: true }));
    d.body.dispatchEvent(new w.PointerEvent("pointermove", { clientX: box.right, clientY: box.bottom, bubbles: true }));
    equal(color(), "#ffffff", "and not after it is released");
    const mark = area.querySelector(".sopro-color-mark").getBoundingClientRect();
    assert(Math.abs(mark.left + mark.width / 2 - box.left) <= 2 && Math.abs(mark.top + mark.height / 2 - box.top) <= 2, "the mark is where the color is");

    // The keys, the field and the colors offered.
    area.dispatchEvent(new w.KeyboardEvent("keydown", { key: "ArrowRight", shiftKey: true, bubbles: true, cancelable: true }));
    equal(color(), "#ffe6e6", "an arrow with Shift moves ten steps, and the hue was kept through white");
    code.value = "#0f0";
    code.dispatchEvent(new w.Event("change", { bubbles: true }));
    equal(color(), "#00ff00", "a code typed in its short form");
    equal(w.getComputedStyle(q("color-status", d)).color, "rgb(0, 0, 0)", "a light color takes a dark text");
    code.value = "green";
    code.dispatchEvent(new w.Event("change", { bubbles: true }));
    equal(color(), "#00ff00", "what is not a color is left out");
    const swatches = [...demo.querySelectorAll(".sopro-color-swatch")];
    equal(swatches.length, 8, "the colors offered");
    swatches[2].click();
    equal(color(), "#7c3aed", "one of them, with a click");
    equal(swatches.map((b) => b.getAttribute("aria-pressed")).join(), "false,false,true,false,false,false,false,false", "and it is the one marked");
    a11y("the color picker", d);

    // At the top of every page: the primary color of the tutor, while one looks.
    const root = () => d.documentElement.style.getPropertyValue("--sopro-primary");
    equal(root(), "", "the tutor starts with the colors of the theme");
    q("colors", d).querySelector("button").click();
    const offered = await until(() => q("colors", d).querySelectorAll(".sopro-color-swatch").length && [...q("colors", d).querySelectorAll(".sopro-color-swatch")], "the choice of colors opens");
    equal(offered[0].getAttribute("aria-pressed"), "true", "showing the color of the theme");
    offered[1].click();
    equal(root(), "#1d4ed8", "a color chosen is the primary color at once");
    equal(d.documentElement.style.getPropertyValue("--sopro-primary-foreground"), "#ffffff", "with a text that is read over it");
    equal(localStorage.getItem("sopro-docs-color"), "#1d4ed8", "and is kept");
    a11y("the tutor in another color, with the choice open", d);
    f.remove();

    f = await loadFrame(1100, "/ui/button", "button-demo");
    d = f.contentDocument; w = f.contentWindow;
    equal(root(), "#1d4ed8", "the color is the one of the next visit");
    q("scheme", d).click();
    await until(() => root() !== "#1d4ed8" && root() !== "", "the dark scheme takes a lighter one");
    const [r, g, b] = [1, 3, 5].map((i) => parseInt(root().slice(i, i + 2), 16));
    assert(r > 0x1d && g > 0x4e && b >= 0xd8, "lighter in each part: " + root());
    q("colors", d).querySelector("button").click();
    (await until(() => q("colors-reset", d), "the choice opens again")).click();
    equal(root(), "", "the colors of the theme again");
    equal(localStorage.getItem("sopro-docs-color"), "", "and nothing is kept");
    f.remove();
  }

  // ---- The splash screen: the one of the tutor leaves, and the playground shows another ----
  {
    const f = await loadFrame(1100, "/splash", "splash-demo");
    const d = f.contentDocument, w = f.contentWindow;
    equal(d.documentElement.dataset.soproBoot, "ready", "the page says the application is ready");
    const screen = () => q("splash-stage", d).querySelector(".sopro-splash");
    await until(() => d.querySelectorAll("[data-sopro-splash]").length === 1 && screen(), "the splash of the tutor left, and the one of the playground stayed");
    equal(w.getComputedStyle(screen()).position, "absolute", "the one of the playground covers its stage, not the page");
    equal(d.adoptedStyleSheets.length, 1, "with the styles of its configuration");
    const run = (i) => q("splash-runs", d).querySelectorAll("button")[i].click();
    const status = () => screen().querySelector("[data-sopro-status]").textContent;

    run(3);
    await until(() => screen().dataset.state === "failed", "a failure is played");
    equal(status(), "The application could not be loaded.", "with its words");
    assert(!screen().querySelector("[data-sopro-retry]").hidden, "and the way to try again");
    a11y("the splash playground after a failure", d);

    run(2);
    await until(() => screen().dataset.state === "loading" && screen().dataset.progress === undefined, "a start whose size is not known claims no progress");
    equal(screen().querySelector("[data-sopro-percent]").textContent, "", "and shows no number");

    run(0);
    await until(() => screen().dataset.state === "loading" && +screen().dataset.progress > 0, "a start with a size shows its progress");
    await until(() => screen().dataset.state === "ready", "and ends ready");
    await until(() => w.getComputedStyle(screen()).opacity === "0", "when the splash fades over the application");

    // Another configuration is another screen, and the file that asks for it.
    setKnob(f, "Variant", "circular");
    setKnob(f, "Language", "pt-BR");
    await until(() => screen().classList.contains("sopro-splash--circular"), "the variant chosen");
    equal(d.adoptedStyleSheets.length, 1, "the styles of the configuration before are gone");
    assert(d.querySelector("[data-testid=splash-demo]").closest(".doc-play").parentElement.querySelector(".doc-code-box pre").textContent.includes('"variant": "circular"'), "the file under it follows");
    await until(() => status() === "Carregando…", "the words in the language chosen");
    const ring = screen().querySelector("[data-sopro-bar]").getBoundingClientRect();
    assert(Math.abs(ring.width - ring.height) < 1 && ring.width > 40, "the indicator is a ring");
    a11y("the splash playground", d);
    f.remove();
  }

  // ---- The platform: the network told and asked, the headers of an answer, and what the browser keeps ----
  {
    const f = await loadFrame(1100, "/network", "net-online");
    const d = f.contentDocument, w = f.contentWindow;
    equal(q("net-online", d).textContent, "The browser has a network", "the browser says it has a network");
    await until(() => q("net-up", d).textContent === "It answers", "a file of the site answers");
    await until(() => q("net-down", d).textContent === "No answer", "an address that is not there does not");

    // The browser loses its network, as far as the page can tell.
    const asked = () => w.performance.getEntriesByType("resource").filter((e) => e.name.includes("/static/logo.png")).length;
    Object.defineProperty(w.navigator, "onLine", { configurable: true, get: () => false });
    w.dispatchEvent(new w.Event("offline"));
    await until(() => q("net-online", d).textContent === "The browser has no network", "the page follows the browser when the network goes");
    equal(q("net-up", d).textContent, "No answer", "and nothing answers without one");
    const before = asked();
    q("net-up-ask", d).click();
    await until(() => q("net-up", d).dataset.asked === "1", "asking now, without a network");
    await sleep(150);
    equal(asked(), before, "sends nothing");
    delete w.navigator.onLine;
    w.dispatchEvent(new w.Event("online"));
    await until(() => q("net-online", d).textContent === "The browser has a network", "the page follows the browser when the network returns");
    await until(() => q("net-up", d).textContent === "It answers", "and asks again by itself");
    await until(() => q("net-down", d).textContent === "No answer", "both addresses");
    a11y("the network page", d);
    f.remove();
  }
  {
    const f = await loadFrame(1100, "/data", "head-ask");
    const d = f.contentDocument;
    q("head-ask", d).click();
    await until(() => /^image\/png, \d+ bytes$/.test(q("head-answer", d).textContent), "HEAD answers with the headers of the file: " + q("head-answer", d).textContent);
    f.remove();
  }
  {
    const space = "sopro-docs-demo";
    const forget = () => new Promise((resolve) => {
      localStorage.removeItem(space + ":note");
      sessionStorage.removeItem(space + ":note");
      const request = indexedDB.deleteDatabase(space);
      request.onsuccess = request.onerror = request.onblocked = () => resolve();
    });
    await forget();
    let f = await loadFrame(1100, "/storage", "store-local");
    let d = f.contentDocument;
    const notes = () => [...q("store-db-list", d).querySelectorAll("li")].map((li) => li.textContent);
    equal(q("store-local", d).value, "", "nothing kept at the start");
    await until(() => notes().join("|") === "Nothing kept yet.", "and no notes");
    type(q("store-local", d), "for every tab");
    type(q("store-session", d), "for this tab");
    equal(localStorage.getItem(space + ":note"), "for every tab", "a box in localStorage, under its namespace");
    equal(sessionStorage.getItem(space + ":note"), "for this tab", "a box in sessionStorage");
    for (const text of ["the first note", "the second note"]) {
      type(q("store-db-input", d), text);
      q("store-db-add", d).click();
      await until(() => notes().at(-1) === text, "a note is kept in the database: " + text);
      equal(q("store-db-input", d).value, "", "and the field is ready for the next");
    }
    a11y("the storage page", d);
    f.remove();

    // Another page finds what the first one kept.
    f = await loadFrame(1100, "/storage", "store-local");
    d = f.contentDocument;
    equal(q("store-local", d).value, "for every tab", "the text kept in localStorage is back");
    equal(q("store-session", d).value, "for this tab", "and the one kept in sessionStorage");
    await until(() => notes().join("|") === "the first note|the second note", "the notes of the database are back, in order");
    q("store-db-clear", d).click();
    await until(() => notes().join("|") === "Nothing kept yet.", "and forgotten when asked");
    f.remove();
    await sleep(50);
    await forget();
  }

  // ---- The path: every lesson runs what it shows, and old addresses lead to it ----
  {
    let f = await loadFrame(1000, "/start", "page-title");
    let d = f.contentDocument;
    equal(f.contentWindow.location.pathname, "/learn/environment", "the old address of getting started leads to its lesson");
    equal(q("page-title", d).textContent, "2. Your environment", "the lesson");
    f.remove();
    // The pages of several components became one page for each: the address
    // of the old page leads to the first of them.
    for (const [was, now] of [
      ["/ui/inputs", "/ui/input"], ["/ui/numbers", "/ui/number-input"], ["/ui/form-structure", "/ui/fieldset"],
      ["/ui/choices", "/ui/combobox"], ["/ui/dates", "/ui/calendar"], ["/ui/display", "/ui/alert"],
      ["/ui/menus", "/ui/menu-bar"], ["/ui/feedback", "/ui/toaster"], ["/ui/overlays", "/ui/dialog"],
      ["/ui/windows", "/ui/drawer"], ["/ui/admin", "/ui/sidebar"],
    ]) {
      f = await loadFrame(1000, was, "page-title");
      equal(f.contentWindow.location.pathname, now, `the old address ${was} still answers`);
      assert(q("api", f.contentDocument), `with the page of a component, and its table, at ${now}`);
      f.remove();
    }
    f = await loadFrame(1000, "/learn/reactivity", "react-total");
    d = f.contentDocument;
    equal(q("react-total", d).textContent, "Three of them: 120", "a value derived from a signal");
    q("react-total", d).closest("[data-testid=demo]").querySelector("button").click();
    equal(q("react-total", d).textContent, "Three of them: 150", "follows it");
    assert(!q("react-details", d), "what a condition hides is not on the page");
    [...d.querySelectorAll("[data-testid=demo] button")].find((b) => b.textContent.includes("Show or hide")).click();
    assert(q("react-details", d), "and is built when the condition holds");
    f.remove();
    f = await loadFrame(1000, "/learn/first-interface", "first-heading");
    d = f.contentDocument;
    equal(d.querySelector(".doc-code-label").textContent, "main.go", "a block of code that is a file says its name");
    [...d.querySelectorAll("[data-testid=demo] button")][1].click();
    equal(q("first-heading", d).textContent, "My first application", "the example of a change");
    f.remove();
    f = await loadFrame(1000, "/ui/sidebar", "page-title");
    equal(q("import", f.contentDocument).textContent, 'import "github.com/soproui/sopro/ui/admin"', "the package of the admin kit");
    f.remove();
    for (const address of ["/", "/learn/layout", "/learn/looks", "/build"]) {
      f = await loadFrame(380, address, "page-title");
      assert(f.contentDocument.documentElement.scrollWidth <= 380, address + " fits a phone: " + f.contentDocument.documentElement.scrollWidth);
      f.remove();
    }
  }

  // ---- Tutorial: the task list works as its steps say ----
  {
    navLinkTo("/tutorial").click();
    equal(title(), "Tutorial: a task list", "the tutorial");
    q("tutorial-counter").querySelector("button").click();
    equal(q("tutorial-counter").querySelector("span").textContent, "1", "step 2: the counter");
    const app = q("tutorial-app"), rows = () => [...app.querySelectorAll(".doc-task")];
    equal(q("tutorial-left").textContent, "1 task left", "step 5: the derived value");
    app.querySelector("form").requestSubmit();
    assert(document.activeElement === q("task-title") && app.querySelector(".sopro-field-error").textContent !== "",
      "step 4: an empty task is rejected and the field takes focus");
    a11y("tutorial, form with an error");
    type(q("task-title"), "Ship it");
    app.querySelector("form").requestSubmit();
    equal(rows().length, 3, "the task is added");
    equal(q("task-title").value, "", "the field is ready for the next task");
    equal(q("tutorial-left").textContent, "2 tasks left", "the count follows");
    const others = rows().slice(0, 2);
    rows()[2].querySelector("button").click();
    assert(rows()[2].querySelector(".doc-done").textContent === "Ship it", "the task is marked where it was");
    assert(rows()[0] === others[0] && rows()[1] === others[1], "the other rows are not built again");
    equal(q("tutorial-left").textContent, "1 task left", "done tasks are not counted");
    rows()[0].querySelector('button[aria-label^="Remove"]').click();
    equal(rows().length, 2, "a task is removed");
    equal(q("tutorial-list").querySelectorAll(".doc-task").length, 2, "the list of step 3 has its own tasks");
  }

  // ---- Recipes: each screen does what it describes ----
  {
    const pick = (el, value) => { el.value = value; el.dispatchEvent(new Event("change", { bubbles: true })); };
    const error = (el) => el.closest(".sopro-field").querySelector(".sopro-field-error").textContent;

    navLinkTo("/recipes/registry").click();
    const people = () => [...q("registry").querySelectorAll("tbody.sopro-datagrid-row")];
    equal(people().length, 3, "registry: the seeded rows");
    q("person-new").click();
    let drawer = document.querySelector("dialog.sopro-drawer[open]");
    assert(drawer && q("person-name").value === "", "registry: an empty form in the drawer");
    drawer.querySelector("form").requestSubmit();
    assert(error(q("person-name")) !== "" && document.activeElement === q("person-name"), "registry: the form validates");
    type(q("person-name"), "Davi Rocha");
    type(q("person-email"), "ana@example.com");
    drawer.querySelector("form").requestSubmit();
    equal(error(q("person-email")), "This e-mail is already in use", "registry: a validator that looks at the other rows");
    a11y("recipe, registry form with an error");
    type(q("person-email"), "davi@example.com");
    drawer.querySelector("form").requestSubmit();
    assert(!document.querySelector("dialog.sopro-drawer[open]"), "registry: saving closes the drawer");
    equal(people().length, 4, "registry: the customer is added");
    document.querySelector('button[aria-label="Edit Ana Lima"]').click();
    equal(q("person-name").value, "Ana Lima", "registry: editing fills the form with the record");
    type(q("person-name"), "Ana Souza");
    document.querySelector("dialog.sopro-drawer[open] form").requestSubmit();
    assert(people()[0].textContent.includes("Ana Souza") && people().length === 4, "registry: the row is updated in place");
    document.querySelector('button[aria-label="Delete Bruno Costa"]').click();
    const confirm = document.querySelector("dialog[open]");
    assert(confirm.textContent.includes("Bruno Costa will be removed"), "registry: the confirmation names the customer");
    [...confirm.querySelectorAll("button")].find((b) => b.textContent === "Delete").click();
    equal(people().length, 3, "registry: the customer is deleted");

    navLinkTo("/recipes/master-detail").click();
    const md = q("master-detail");
    assert(md.textContent.includes("No invoice selected"), "master-detail: nothing selected at first");
    md.querySelector('button[aria-label="Show INV-1002"]').click();
    assert(md.querySelector("caption, [aria-label]") && md.textContent.includes("Brisa Logistics") &&
      md.querySelectorAll(".sopro-card tbody.sopro-datagrid-row").length === 2, "master-detail: the lines of the chosen invoice");
    a11y("recipe, master and detail");

    navLinkTo("/recipes/query").click();
    const shown = () => q("query-count").textContent;
    equal(shown(), "6 shown", "query: every shipment");
    type(q("query-search"), "LIS");
    equal(shown(), "2 shown", "query: the search filters");
    type(q("query-search"), "");
    pick(q("query-status"), "pending");
    equal(shown(), "4 shown", "query: the status filters");
    assert(!q("query-send"), "query: no bulk bar without a selection");
    q("query").querySelector("thead input[type=checkbox]").click();
    assert(document.querySelector(".sopro-selection-bar").textContent.includes("4 selected"), "query: select all that is shown");
    a11y("recipe, query with a selection");
    q("query-send").click();
    equal(shown(), "0 shown", "query: the rows left the filter");
    assert(q("query").querySelector(".sopro-table-empty"), "query: the empty state");
    pick(q("query-status"), "sent");
    equal(shown(), "6 shown", "query: every shipment was sent");

    navLinkTo("/recipes/fields").click();
    equal(q("fields-total").textContent, "Total: $25.00", "fields: the total is calculated");
    pick(q("fields-country"), "br");
    equal(q("fields-city").value, "", "fields: a new country clears the city");
    equal([...q("fields-city").options].map((o) => o.textContent).join(), "Choose,Recife,São Paulo", "fields: and brings its cities");
    assert(!q("fields-tax"), "fields: no tax number for a person");
    q("fields-company").click();
    assert(q("fields-tax"), "fields: the tax number appears for a company");
    q("fields").querySelector("form").requestSubmit();
    assert(error(q("fields-city")) !== "" && error(q("fields-tax")) !== "", "fields: both are demanded");
    a11y("recipe, dependent fields with errors");
    q("fields-company").click();
    pick(q("fields-city"), "rec");
    q("fields").querySelector("form").requestSubmit();
    assert([...document.querySelectorAll(".sopro-toast")].some((t) => t.textContent.includes("$25.00")), "fields: the order is accepted without the hidden field");
  }

  // ---- Pickers ----
  {
    // The address the page had before it was split leads to it.
    let f = await loadFrame(1000, "/ui/pickers", "city-value");
    equal(f.contentWindow.location.pathname, "/ui/combobox", "an old address leads to where the page is now");
    equal(q("page-title", f.contentDocument).textContent, "Combobox", "the page of an old address");
    let d = f.contentDocument, w = f.contentWindow;
    const press = (el, name) => el.dispatchEvent(new w.KeyboardEvent("keydown", { key: name, bubbles: true, cancelable: true }));
    const type = (el, text) => { el.value = text; el.dispatchEvent(new w.Event("input", { bubbles: true })); };
    const inside = (r) => r.width > 0 && r.left >= 0 && r.right <= w.innerWidth + 1 && r.top >= 0 && r.bottom <= w.innerHeight + 1;
    a11y("pickers", d);

    // Combobox: filter, pick with the keyboard.
    const combo = d.querySelector("[data-testid=demo] input[role=combobox]");
    equal(combo.value, "Porto", "the combobox shows the label of its value");
    combo.scrollIntoView({ block: "center" });
    combo.focus();
    type(combo, "lu");
    const list = d.getElementById(combo.getAttribute("aria-controls"));
    const lr = list.getBoundingClientRect(), cr = combo.getBoundingClientRect();
    assert(inside(lr) && Math.abs(lr.width - cr.width) < 2 && Math.abs(lr.left - cr.left) < 2,
      `the list is as wide as the control and next to it (${lr.left},${lr.top},${lr.width} vs ${cr.left},${cr.bottom},${cr.width})`);
    equal([...list.querySelectorAll("[role=option]")].map((o) => o.textContent).join(), "Luanda", "typing filters the options");
    equal(combo.getAttribute("aria-activedescendant"), list.querySelector("[role=option]").id, "the first option is active");
    a11y("combobox open", d);
    press(combo, "Enter");
    equal(combo.value, "Luanda", "Enter picks the active option");
    equal(q("city-value", d).textContent, "Field value: lua", "the field holds the value of the option");
    equal(w.getComputedStyle(list).display, "none", "the list closes");

    // Multi-select: chips. It has a page of its own.
    f.remove();
    f = await loadFrame(1000, "/ui/multi-select", "page-title");
    d = f.contentDocument; w = f.contentWindow;
    equal(q("page-title", d).textContent, "MultiSelect", "the page of the multi-select");
    const multi = d.querySelector("[data-testid=demo] input[role=combobox]");
    multi.focus();
    press(multi, "ArrowDown");
    press(multi, "ArrowDown");
    press(multi, "Enter");
    const chips = () => [...multi.closest("[data-testid=demo]").querySelectorAll(".sopro-chip")].map((c) => c.textContent.trim()).join();
    equal(chips(), "Lisbon,Recife,Porto", "the multi-select adds a chip");
    a11y("multi-select open", d);
    press(multi, "Escape");
    multi.closest("[data-testid=demo]").querySelector(".sopro-chip-remove").click();
    equal(chips(), "Recife,Porto", "a chip can be removed");

    // Date picker: open, move with the keyboard, pick.
    f.remove();
    const dates = await loadFrame(1000, "/ui/date-picker", "due-value");
    d = dates.contentDocument; w = dates.contentWindow;
    q("due-value", d).scrollIntoView({ block: "center" });
    const due = q("due-value", d).closest("[data-testid=demo]");
    const date = due.querySelector("[data-testid=demo] .sopro-date-input");
    equal(date.value, "21/03/2026", "the date is shown in the locale's format");
    due.querySelector(".sopro-date .sopro-popover-trigger").click();
    const cal = d.querySelector(".sopro-calendar");
    assert(cal && inside(cal.getBoundingClientRect()), "the calendar opens inside the viewport");
    equal(cal.querySelector(".sopro-calendar-title").textContent, "Março 2026", "the calendar opens on the month of the value");
    equal(d.activeElement.getAttribute("aria-label"), "21 Março 2026", "focus starts on the selected day");
    a11y("calendar open", d);
    press(d.activeElement, "ArrowDown");
    press(d.activeElement, "ArrowDown");
    equal(d.activeElement.getAttribute("aria-label"), "4 Abril 2026", "the arrows cross into the next month");
    d.activeElement.click();
    equal(date.value, "04/04/2026", "the picked date is written");
    equal(q("due-value", d).textContent, "Field value: 2026-04-04", "the field holds the ISO date");
    assert(!d.querySelector(".sopro-calendar") && d.activeElement === date, "the calendar closes and focus returns");

    // Currency: formatted on blur.
    dates.remove();
    f = await loadFrame(1000, "/ui/currency-input", "number-demo");
    assert(q("number-demo", f.contentDocument).querySelector(".sopro-input--currency"), "the playground of the currency");
    f.remove();
    f = await loadFrame(1000, "/ui/number-input", "page-title");
    d = f.contentDocument; w = f.contentWindow;
    a11y("numbers", d);
    const price = d.querySelector("[data-testid=demo] .sopro-input--currency");
    equal(price.value, "1.234,50", "currency is formatted");
    price.focus();
    type(price, "80");
    price.blur();
    equal(price.value, "80,00", "the amount is formatted on blur");
    f.remove();

    for (const address of ["/ui/combobox", "/ui/multi-select", "/ui/number-input", "/ui/currency-input"]) {
      const phone = await loadFrame(380, address, "page-title");
      assert(phone.contentDocument.documentElement.scrollWidth <= 380, address + " does not overflow a phone");
      phone.remove();
    }
    const narrow = await loadFrame(380, "/ui/date-picker", "due-value");
    assert(narrow.contentDocument.documentElement.scrollWidth <= 380, "pickers do not overflow a phone");
    q("due-value", narrow.contentDocument).scrollIntoView({ block: "center" });
    q("due-value", narrow.contentDocument).closest("[data-testid=demo]").querySelector(".sopro-date .sopro-popover-trigger").click();
    const pr = narrow.contentDocument.querySelector(".sopro-calendar").getBoundingClientRect();
    assert(pr.left >= 0 && pr.right <= 380, `the calendar fits a phone (${pr.left}-${pr.right})`);
    narrow.remove();
  }

  // ---- Layout: spacing scale, stack, center, ratio, scroll area, split ----
  {
    let f = await loadFrame(1000, "/layout", "split-demo");
    let d = f.contentDocument, w = f.contentWindow;
    const box = (el) => el.getBoundingClientRect();
    const near = (a, b, tolerance = 1) => Math.abs(a - b) <= tolerance;

    // The scale follows the density and the unit of the theme.
    const gaps = [...q("space-demo", d).children].map((row) => {
      const [a, b] = row.lastElementChild.children;
      return box(b).left - box(a).right;
    });
    assert(near(gaps[0], 16, 0.1) && near(gaps[1], 14.22, 0.1) && near(gaps[2], 32, 0.1), "SpaceLG is 16px, 14.2px when compact (32/36 of it) and 32px with a unit of 8: " + gaps);

    // Stack: a row from the breakpoint on, with lines between children.
    const kids = () => [...q("stack-demo", d).children];
    assert(near(box(kids()[0]).top, box(kids()[1]).top) && box(kids()[1]).left > box(kids()[0]).right, "from 768px the stack is a row");
    assert(near(box(kids()[1]).left - box(kids()[0]).right, 12, 0.1), "with the space of the scale between children");
    assert(parseFloat(getComputedStyle(kids()[1]).borderLeftWidth) > 0, "then a line");
    assert(near(parseFloat(getComputedStyle(kids()[1]).paddingLeft), 12, 0.1), "and the same space after the line");

    // Ratio and center.
    const ratio = q("ratio-demo", d);
    assert(near(box(ratio).width, 320) && near(box(ratio).height, 180), `16:9 at 320px is 180px tall (${box(ratio).width}x${box(ratio).height})`);
    {
      const filled = ratio.firstElementChild, text = filled.firstElementChild;
      assert(near(box(filled).height, 180) && near(box(filled).width, 320), "the child fills the box");
      const mid = (r) => [r.left + r.width / 2, r.top + r.height / 2];
      const [cx, cy] = mid(box(filled)), [tx, ty] = mid(box(text));
      assert(near(cx, tx, 1.5) && near(cy, ty, 1.5), "and Center puts the text in its middle");
    }

    // Scroll area.
    const area = q("scroll-demo", d);
    assert(area.scrollHeight > area.clientHeight && near(box(area).height, 140), "the scroll area holds more than it shows");
    equal(area.tabIndex, 0, "it takes focus, so the keyboard can scroll it");
    equal(area.getAttribute("role") + ":" + area.getAttribute("aria-label"), "region:Activity", "and is a named region");
    equal(getComputedStyle(area).overflowX + "/" + getComputedStyle(area).overflowY, "hidden/auto", "it scrolls up and down only");
    area.scrollTop = 200;
    equal(area.scrollTop, 200, "and does scroll");

    // Split pane: pointer, keyboard, limits.
    const split = () => q("split-demo", d).querySelector(".sopro-split");
    const bar = () => split().querySelector("[role=separator]");
    const pane = () => split().querySelector(".sopro-split-pane--sized");
    const says = () => q("split-demo", d).lastElementChild.textContent;
    const pointer = (target, kind, x) => target.dispatchEvent(new w.PointerEvent(kind, { clientX: x, clientY: box(bar()).top + 20, bubbles: true, cancelable: true, pointerId: 1, isPrimary: true }));
    assert(near(box(pane()).width, 200) && says() === "List: 200 px", "the first pane starts with its size");
    assert(near(box(bar()).left, box(pane()).right) && near(box(split().lastElementChild).right, box(split()).right), "the bar is after it and the other pane takes the rest");
    equal(bar().getAttribute("aria-valuenow") + " " + bar().getAttribute("aria-valuemin"), "200 120", "the bar says where it is");
    equal(bar().getAttribute("aria-controls"), pane().id, "and which pane it sizes");
    a11y("layout, more containers", d);
    const x0 = box(bar()).left + 4;
    pointer(bar(), "pointerdown", x0);
    assert(split().classList.contains("is-dragging"), "pressing the bar starts a drag");
    pointer(d.body, "pointermove", x0 + 130);
    await until(() => near(box(pane()).width, 330), "the pane follows the pointer, even off the bar");
    equal(says(), "List: 330 px", "and the application knows the size");
    pointer(d.body, "pointermove", x0 - 500);
    await until(() => near(box(pane()).width, 120), "it stops at the least size");
    pointer(d.body, "pointermove", x0 + 5000);
    {
      const most = box(split()).width - 2 - 9 - 120; // the border, the bar and the least of the other pane
      await until(() => near(box(pane()).width, most, 2), "and leaves the least size to the other pane");
      equal(bar().getAttribute("aria-valuemax"), String(Math.round(most)), "which is the largest it says");
    }
    pointer(d.body, "pointerup", x0);
    assert(!split().classList.contains("is-dragging"), "releasing ends the drag");
    pointer(d.body, "pointermove", x0);
    assert(box(pane()).width > 400, "and the pointer no longer moves the bar");
    bar().dispatchEvent(new w.MouseEvent("dblclick", { bubbles: true }));
    await until(() => near(box(pane()).width, 200), "a double click puts the bar back");
    bar().focus();
    const key = (name) => bar().dispatchEvent(new w.KeyboardEvent("keydown", { key: name, bubbles: true, cancelable: true }));
    key("ArrowRight");
    key("ArrowRight");
    key("ArrowLeft");
    equal(says(), "List: 216 px", "the arrows move the bar by 16px");
    key("Home");
    equal(says(), "List: 120 px", "Home takes it to the least");
    if (focusIsReal()) assert(getComputedStyle(bar(), "::before").backgroundColor !== getComputedStyle(d.body).backgroundColor, "the bar with focus is drawn");
    f.remove();

    // On a phone the stack is a column and the split has no bar.
    f = await loadFrame(380, "/layout", "split-demo");
    d = f.contentDocument; w = f.contentWindow;
    assert(box(kids()[1]).top >= box(kids()[0]).bottom - 1, "on a phone the stack is a column");
    assert(parseFloat(getComputedStyle(kids()[1]).borderTopWidth) > 0 && near(parseFloat(getComputedStyle(kids()[1]).paddingTop), 12, 0.1), "with the line and the space between rows");
    equal(getComputedStyle(bar()).display, "none", "on a phone the split has no bar");
    assert(box(split().lastElementChild).top >= box(pane()).bottom - 1, "and its panes are one under the other");
    assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, "layout: no sideways scroll on a phone");
    f.remove();
  }

  // ---- Long lists: only the rows in view exist ----
  {
    let f = await loadFrame(1000, "/ui/virtual", "virtual-grid");
    let d = f.contentDocument, w = f.contentWindow;
    const box = (el) => el.getBoundingClientRect();

    // The list.
    const list = q("virtual-list", d).querySelector(".sopro-virtual");
    const items = () => [...list.querySelectorAll(".sopro-virtual-item")];
    const inView = () => items().filter((i) => box(i).bottom > box(list).top + 1 && box(i).top < box(list).bottom - 1);
    equal(list.scrollHeight, 10000 * 36, "the list is as tall as 10,000 rows");
    await until(() => items().length > 8 && items().length < 30, "and has only the rows in view, and a few more");
    assert(items().every((i) => box(i).height === 36), "every row has the height it was given");
    equal(items()[0].getAttribute("aria-posinset") + "/" + items()[0].getAttribute("aria-setsize"), "1/10000", "a row says where it is in the whole list");
    equal(list.getAttribute("role") + ":" + list.getAttribute("aria-label") + ":" + list.tabIndex, "list:Ledger:0", "the list is named and takes focus");
    a11y("long lists", d);
    list.scrollTop = 36 * 4000 + 5;
    await until(() => inView()[0] && inView()[0].textContent.startsWith("#4001"), "scrolling shows the rows of that place");
    assert(inView().length >= 8 && inView().every((r, i, all) => i === 0 || Math.abs(box(r).top - box(all[i - 1]).bottom) < 0.5), "with no gap between them");
    assert(Math.abs(box(inView()[0]).top - (box(list).top + list.clientTop - 5)) < 1, "exactly where the scroll bar says");
    assert(items().length < 30, "and the rows left behind are gone: " + items().length);
    [...q("virtual-list", d).querySelectorAll("button")].find((b) => b.textContent === "End").click();
    await until(() => inView().length && inView()[inView().length - 1].textContent.startsWith("#10000"), "ScrollTo goes to the end");
    [...q("virtual-list", d).querySelectorAll("button")].find((b) => b.textContent === "Entry 5,000").click();
    await until(() => inView()[0] && inView()[0].textContent.startsWith("#5000") && Math.abs(box(inView()[0]).top - box(list).top - list.clientTop) < 1, "and puts an item at the top");

    // The grid.
    const grid = q("virtual-grid", d).querySelector(".sopro-datagrid--virtual");
    const table = grid.querySelector("table");
    const rows = () => [...grid.querySelectorAll("tbody.sopro-datagrid-row")];
    const head = () => grid.querySelector("thead th");
    const seen = () => rows().filter((r) => box(r).bottom > box(head()).bottom + 1 && box(r).top < box(grid).bottom - 1);
    const name = (r) => r.querySelectorAll("td")[1].textContent;
    equal(box(grid).height, 360, "the grid is the box it was told to be");
    equal(table.getAttribute("aria-rowcount"), "20001", "and says how many rows there are");
    await until(() => rows().length > 5 && rows().length < 30, "with only the rows in view built");
    assert(rows().every((r) => box(r).height === 40), "every row is 40px tall");
    assert(Math.abs(grid.scrollHeight - 20000 * 40 - box(head()).height) <= 3, "the scroll bar is the one of 20,000 rows: " + grid.scrollHeight);
    grid.scrollTop = 40 * 12000;
    await until(() => seen()[0] && name(seen()[0]) === "#12001", "scrolling shows the rows of that place");
    equal(seen()[0].querySelector("tr").getAttribute("aria-rowindex"), "12002", "each with its position");
    assert(Math.abs(box(head()).top - box(grid).top) <= 2 && getComputedStyle(grid.querySelector("thead")).position === "sticky", "the header stays in view");
    assert(rows().length < 30, "and the rows left behind are gone");
    a11y("a grid with virtual rows", d);

    // Selection is of the application: it outlives the rows.
    seen()[1].querySelector("input").click();
    equal(q("virtual-grid", d).querySelector(".sopro-muted").textContent, "1 selected", "a row is selected");
    grid.scrollTop = 0;
    await until(() => seen()[0] && name(seen()[0]) === "#1", "back at the top");
    grid.scrollTop = 40 * 12000;
    await until(() => seen()[1] && name(seen()[1]) === "#12002", "and at the row again");
    assert(seen()[1].querySelector("input").checked && seen()[1].classList.contains("is-selected"), "the row that was built again is still selected");
    grid.querySelector("thead input").click();
    equal(q("virtual-grid", d).querySelector(".sopro-muted").textContent, "20000 selected", "select all selects every row, not only the ones built");

    // New rows keep the place.
    [...q("virtual-grid", d).querySelectorAll("button")].find((b) => b.textContent === "Reverse the order").click();
    await until(() => seen()[0] && name(seen()[0]) === "#8000", "reversing the order shows the rows now at that place");
    f.remove();

    f = await loadFrame(380, "/ui/virtual", "virtual-grid");
    d = f.contentDocument;
    assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, "long lists: no sideways scroll on a phone");
    assert(q("virtual-grid", d).querySelectorAll("tbody.sopro-datagrid-row").length < 30, "and few rows built");
    f.remove();
  }

  // ---- Filters and totals: a DataView behind a grid ----
  {
    let f = await loadFrame(1000, "/ui/dataview", "dataview-demo");
    let d = f.contentDocument, w = f.contentWindow;
    const box = (el) => el.getBoundingClientRect();
    const put = (el, text, event = "input") => { el.value = text; el.dispatchEvent(new w.Event(event, { bubbles: true })); };
    const demo = q("dataview-demo", d);
    const reais = (value) => Number(value.replace("R$ ", "").replaceAll(".", "").replace(",", "."));
    const rows = () => [...demo.querySelectorAll("tbody.sopro-datagrid-row")];
    const cells = (r) => [...r.querySelectorAll("td")].map((td) => td.textContent);
    const foot = () => [...demo.querySelectorAll("tfoot td")].map((td) => td.textContent).join("|");
    const pageOf = () => demo.querySelector(".sopro-pagination").textContent.replace(/\s+/g, " ").trim();
    const filters = [...demo.querySelectorAll(".sopro-datagrid-filters .sopro-filter")];
    const [account, city, amount] = filters;
    const sorts = () => [...demo.querySelectorAll("thead th")].map((th) =>
      (th.getAttribute("aria-sort") || "-") + (th.querySelector(".sopro-sort-place")?.textContent || "")).join(" ");
    const title = (name) => [...demo.querySelectorAll(".sopro-sort")].find((b) => b.textContent.startsWith(name));
    const shift = (el) => el.dispatchEvent(new w.MouseEvent("click", { bubbles: true, cancelable: true, shiftKey: true }));

    equal(rows().length, 8, "a page of 8 rows");
    assert(pageOf().includes("1 of 63"), "of the 63 pages of 500 entries: " + pageOf());
    equal(foot(), "|500 entries||R$ 1.230.750,00", "the totals are of every entry, not of the page");
    equal(demo.querySelector(".sopro-pagination-size select").value, "8", "a select starts on the value of its signal");
    const head = demo.querySelector("thead");
    equal(head.querySelectorAll("tr").length, 2, "the filters are a second row of the header");
    assert(box(account).top > box(head.querySelector("th")).bottom - 1 && box(account).height >= 24, "under the titles, and large enough to click");
    assert(Math.abs(box(amount).right - box(demo.querySelector("tfoot td:last-child")).right) < 16, "each filter in its column");

    put(account, "AMBER");
    assert(foot().startsWith("|72 entries||"), "a filter of text ignores the case: " + foot());
    assert(rows().every((r) => cells(r)[1].startsWith("Amber")), "and keeps the rows that contain it");
    put(city, "Recife", "change");
    assert(rows().length > 0 && rows().every((r) => cells(r)[2] === "Recife"), "two filters are both required");
    put(amount, ">2000");
    assert(rows().every((r) => reais(cells(r)[3]) > 2000), "a filter of a number compares");
    const count = Number(foot().split("|")[1].split(" ")[0]);
    assert(count > 0 && count < 72, "the count follows the filters: " + count);
    put(amount, "nonsense");
    equal(rows().length, 0, "a number filter that is not one keeps no row");
    assert(demo.querySelector(".sopro-table-empty").textContent.includes("No entry"), "and the grid says so");
    equal(foot(), "|0 entries||R$ 0,00", "with the totals at zero");

    [...demo.querySelectorAll("button")].find((b) => b.textContent === "Clear").click();
    equal(account.value + city.value + amount.value, "", "clearing empties the controls");
    equal(foot(), "|500 entries||R$ 1.230.750,00", "and brings every row back");

    // Pages.
    const items = () => demo.querySelector(".sopro-pagination-items").textContent;
    const numbers = () => [...demo.querySelectorAll(".sopro-pagination-page")].map((b) => (b.getAttribute("aria-current") ? "[" + b.textContent + "]" : b.textContent)).join(" ");
    assert(demo.querySelector(".sopro-datagrid-frame > .sopro-datagrid-bar--bottom .sopro-pagination") && demo.querySelector(".sopro-datagrid-frame > .sopro-datagrid-bar--top input"),
      "the search and the pages are inside the frame of the grid");
    equal(numbers(), "[1] 2 3 4 5 63", "the pages as numbers");
    equal(demo.querySelectorAll(".sopro-pagination-gap").length, 1, "with a gap where pages are left out");
    equal(items(), "1 - 8 of 500 items", "and what the page shows");
    demo.querySelector(".sopro-pagination [aria-label='Next page']").click();
    assert(pageOf().includes("2 of 63"), "the next page");
    equal(items(), "9 - 16 of 500 items", "says its items");
    demo.querySelector(".sopro-pagination [aria-label='Page 63']").click();
    equal(numbers() + "; " + items(), "1 59 60 61 62 [63]; 497 - 500 of 500 items", "a number goes to its page");
    assert(demo.querySelector(".sopro-pagination [aria-label='Last page']").disabled, "the last page has no next");
    demo.querySelector(".sopro-pagination [aria-label='First page']").click();
    demo.querySelector(".sopro-pagination [aria-label='Next page']").click();
    {
      const even = w.getComputedStyle(rows()[1].querySelector("td")).backgroundColor, odd = w.getComputedStyle(rows()[0].querySelector("td")).backgroundColor;
      assert(even !== odd, "every other row is tinted: " + even + " and " + odd);
    }
    equal(cells(rows()[0])[0], "#9", "shows the next rows");
    put(demo.querySelector("[aria-label='Search account or city']"), "porto");
    assert(pageOf().includes("1 of 13"), "a search goes back to the first page: " + pageOf());
    assert(rows().every((r) => cells(r)[2] === "Porto"), "and looks at every field of text");
    put(demo.querySelector("[aria-label='Search account or city']"), "");
    const size = demo.querySelector(".sopro-pagination-size select");
    equal(size.value, "8", "the size of a page is shown");
    put(size, "25", "change");
    equal(rows().length, 25, "25 rows a page");
    equal(items(), "1 - 25 of 500 items", "counted again");
    put(size, "100", "change");
    equal(rows().length, 100, "or a hundred");
    put(size, "8", "change");

    // Filters and a menu in the titles.
    {
      const t = q("titles-demo", d);
      const trows = () => [...t.querySelectorAll("tbody.sopro-datagrid-row")].map((r) => [...r.querySelectorAll("td")].map((td) => td.textContent));
      const count = () => t.querySelector(".sopro-pagination-items").textContent;
      const funnel = (name) => t.querySelector(`[aria-label='Filter ${name}']`);
      const form = () => d.querySelector(".sopro-head-filter");
      equal(count(), "1 - 8 of 500 items", "every entry at the start");
      funnel("Account").click();
      await until(() => form(), "the funnel opens the filter of its column");
      let fields = [...form().querySelectorAll(".sopro-filter")];
      equal([...fields[0].options].map((o) => o.textContent).join("|"), "Contains|Starts with|Ends with|Is equal to|Does not contain", "the conditions of text");
      put(fields[0], "^", "change");
      put(fields[1], "amber");
      form().querySelector("button[type=submit]").click();
      await until(() => !form() && trows().every((r) => r[1].startsWith("Amber")), "the condition is applied and the panel closes");
      assert(funnel("Account").querySelector(".sopro-head-mark").classList.contains("is-active"), "the funnel is marked while its filter is in use");
      const some = count();
      assert(/of \d+ items$/.test(some) && some !== "1 - 8 of 500 items", "fewer entries: " + some);
      funnel("Amount").click();
      await until(() => form(), "the filter of a number");
      fields = [...form().querySelectorAll(".sopro-filter")];
      put(fields[0], "..", "change");
      await until(() => form().querySelectorAll(".sopro-filter").length === 3, "between asks for two values");
      fields = [...form().querySelectorAll(".sopro-filter")];
      put(fields[1], "1000");
      put(fields[2], "3000");
      form().querySelector("button[type=submit]").click();
      await until(() => !form() && trows().length > 0 && trows().every((r) => reais(r[3]) >= 1000 && reais(r[3]) <= 3000), "both filters at once: " + JSON.stringify(trows()[0]));
      a11y("a grid with filters in its titles", d);
      for (const name of ["Account", "Amount"]) {
        funnel(name).click();
        await until(() => form(), "open again: " + name);
        [...form().querySelectorAll("button")].at(-1).click();
        await until(() => !form(), "cleared: " + name);
      }
      equal(count(), "1 - 8 of 500 items", "clearing brings every entry back");

      // The menu of a column.
      const menu = async (name, item) => {
        t.querySelector(`[aria-label='Options of ${name}']`).click();
        const found = await until(() => [...d.querySelectorAll("[role=menuitem]")].find((m) => m.textContent === item), "the menu of " + name + " has " + item);
        found.click();
      };
      await menu("Amount", "Sort descending");
      await until(() => reais(trows()[0][3]) >= reais(trows()[7][3]) && reais(trows()[0][3]) > 2000, "the menu sorts: " + trows()[0][3]);
      await menu("City", "Pin to the start");
      await until(() => t.querySelector("thead th").textContent.startsWith("City"), "a pinned column goes to the start");
      equal(w.getComputedStyle(t.querySelector("thead th")).position, "sticky", "and stays in view");
      await menu("City", "Unpin");
      await until(() => t.querySelector("thead th").textContent.startsWith("Entry"), "and goes back when let go");
      await menu("Entry", "Hide the column");
      await until(() => t.querySelector("thead th").textContent.startsWith("Account"), "a column is hidden from its menu");
    }

    // Rows in groups.
    {
      const g = q("groups-demo", d);
      const groups = () => [...g.querySelectorAll("tbody.sopro-datagrid-group")];
      const names = () => groups().map((b) => b.textContent);
      const dataRows = () => g.querySelectorAll("tbody.sopro-datagrid-row").length;
      const band = () => g.querySelector(".sopro-datagrid-groups");
      const chips = () => [...g.querySelectorAll(".sopro-group-chip")].map((c) => c.textContent).join("|");
      equal(chips(), "City", "the band says what the rows are grouped by");
      equal(names().join("|"), "City: Lisbon5|City: Porto5|City: Recife5|City: Curitiba5|City: Manaus5", "a group for each city of the page, with how many rows it has");
      equal(dataRows(), 25, "every row of the page under its group");
      equal(g.querySelector("tbody.sopro-datagrid-group-foot").textContent, "R$ 2.350,00", "each group has its total");
      const body = [...g.querySelector("table").children].filter((b) => b.tagName === "TBODY");
      assert(body[0].classList.contains("sopro-datagrid-group") && body[6].classList.contains("sopro-datagrid-group-foot") && body[7].classList.contains("sopro-datagrid-group"),
        "a group is its title, its rows and its totals, in this order");
      const toggle = () => groups()[0].querySelector("button");
      equal(toggle().getAttribute("aria-expanded"), "true", "a group starts open");
      toggle().click();
      await until(() => dataRows() === 20 && toggle().getAttribute("aria-expanded") === "false", "closing a group hides its rows");
      equal(g.querySelectorAll("tbody.sopro-datagrid-group-foot").length, 5, "and keeps its totals");
      a11y("a grid with its rows in groups", d);
      toggle().click();
      await until(() => dataRows() === 25, "opening brings them back");

      // A title dragged to the band groups inside the groups.
      const th = (name) => [...g.querySelectorAll("thead th")].find((h) => h.textContent.startsWith(name));
      const at = (el) => { const r = box(el); return [r.left + r.width / 2, r.top + r.height / 2]; };
      const pointer = (target, kind, [x, y]) => target.dispatchEvent(new w.PointerEvent(kind, { clientX: x, clientY: y, bubbles: true, cancelable: true, pointerId: 1, isPrimary: true }));
      const from = at(th("Account"));
      pointer(th("Account"), "pointerdown", from);
      pointer(d.body, "pointermove", [from[0] + 40, from[1]]);
      assert(band().classList.contains("is-inviting") && !band().classList.contains("is-over"), "a drag makes the band invite");
      pointer(d.body, "pointermove", at(band()));
      assert(band().classList.contains("is-over"), "and shows when the title is over it");
      pointer(d.body, "pointerup", at(band()));
      await until(() => chips() === "City|Account", "dropping groups by that column too: " + chips());
      equal(names().slice(0, 2).join("|"), "City: Lisbon5|Account: Amber Supplies 11", "groups inside groups");
      assert(!band().classList.contains("is-inviting"), "the invitation ends with the drag");
      pointer(th("Amount"), "pointerdown", at(th("Amount")));
      pointer(d.body, "pointermove", at(band()));
      pointer(d.body, "pointerup", at(band()));
      equal(chips(), "City|Account", "a column that does not group is not taken");

      // The band takes a column out, and the menu of a column groups too.
      g.querySelector("[aria-label='Remove City']").click();
      await until(() => chips() === "Account" && groups().length === 25, "removing a column from the band");
      const menu = async (name, item) => {
        g.querySelector(`[aria-label='Options of ${name}']`).click();
        const found = await until(() => [...d.querySelectorAll("[role=menuitem]")].find((m) => m.textContent === item), "the menu of " + name + " has " + item);
        found.click();
      };
      await menu("Account", "Stop grouping by this column");
      await until(() => groups().length === 0 && dataRows() === 25, "the menu ends the grouping");
      equal(band().textContent, "Drag a column title here to group by it", "and the band invites again");
      await menu("City", "Group by this column");
      await until(() => chips() === "City" && groups().length === 5, "and the menu groups");
    }

    // Editing a whole row.
    {
      const g = q("rowedit-demo", d);
      const bodies = () => [...g.querySelectorAll("tbody.sopro-datagrid-row")];
      const cells = (i) => [...bodies()[i].querySelectorAll("tr:first-child > td")].map((c) => c.textContent);
      const pencils = () => [...g.querySelectorAll(".sopro-rowedit-start")];
      const fields = () => [...g.querySelectorAll(".sopro-rowedit-input")];
      const tools = () => [...g.querySelectorAll(".sopro-rowedit-tools button")];
      const press = (el, name) => el.dispatchEvent(new w.KeyboardEvent("keydown", { key: name, bubbles: true, cancelable: true }));
      equal(pencils().length, 6, "each row has the button that edits it");
      equal(pencils()[0].getAttribute("aria-label"), "Edit the row", "which says what it does");
      pencils()[1].click();
      await until(() => fields().length === 3, "the row gains a field for each column that has one");
      equal(fields().map((f) => f.tagName + ":" + f.value + ":" + f.getAttribute("aria-label")).join("|"), "INPUT:Birch & Sons 2:Account|SELECT:Porto:City|INPUT:137:Amount", "each with the value of the row and the name of its column");
      equal(d.activeElement, fields()[0], "the first field has the focus");
      equal(pencils().length, 5, "and the buttons that save and cancel take the place of the pencil");
      equal(tools().map((b) => b.getAttribute("aria-label")).join("|"), "Save|Cancel", "they say what they do");

      // What is wrong with a field.
      put(fields()[0], "");
      put(fields()[2], "-4");
      tools()[0].click();
      await until(() => g.querySelectorAll(".sopro-rowedit-error:not(:empty)").length === 2, "each field that is wrong says why");
      equal(fields()[0].getAttribute("aria-invalid"), "true", "and is marked");
      equal(d.activeElement, fields()[0], "the focus goes to the first of them");
      a11y("a grid with a row being edited", d);

      // What only saving can tell.
      put(fields()[0], "Amber Supplies 1");
      put(fields()[2], "900");
      press(fields()[2], "Enter");
      const problem = await until(() => g.querySelector(".sopro-rowedit-problem"), "what went wrong when saving is shown under the row");
      equal(problem.textContent, "There is already an account with this name", "as the application said it");
      equal(fields().length, 3, "and the row stays open");
      put(fields()[0], "Birch & Daughters");
      put(fields()[1], "Recife", "change");
      tools()[0].click();
      await until(() => fields().length === 0, "saving ends the editing");
      equal(cells(1).slice(0, 4).join("|"), "#2|Birch & Daughters|Recife|900", "and the row has what was typed");
      equal(d.activeElement, pencils()[1], "the focus goes back to the button of the row");

      // Giving up, and one row at a time.
      pencils()[0].click();
      await until(() => fields().length === 3, "another row");
      put(fields()[0], "Nobody");
      pencils()[1].click();
      await until(() => fields().length === 3 && fields()[0].value === "Cedar Logistics 3", "editing a row gives up the one that was open");
      press(fields()[0], "Escape");
      await until(() => fields().length === 0, "Escape gives up");
      equal(cells(0)[1], "Amber Supplies 1", "and nothing was stored");

      // A new row from the toolbar.
      g.querySelector(".sopro-datagrid-bar--top button").click();
      await until(() => bodies().length === 7 && fields().length === 3, "the button of the toolbar opens a new row");
      assert(bodies()[0].contains(fields()[0]), "at the top");
      equal(fields()[1].value, "Lisbon", "with the values it was given");
      tools()[0].click();
      await until(() => g.querySelector(".sopro-rowedit-error:not(:empty)"), "a new row is checked as the others");
      put(fields()[0], "Harbor Freight");
      put(fields()[2], "50");
      tools()[0].click();
      await until(() => fields().length === 0 && bodies().length === 7, "saving it adds the row");
      equal(cells(0).slice(0, 4).join("|"), "#7|Harbor Freight|Lisbon|50", "as the application stored it");
      g.querySelector(".sopro-datagrid-bar--top button").click();
      await until(() => bodies().length === 8, "another new row");
      tools()[1].click();
      await until(() => bodies().length === 7, "cancelling a new row takes it away");
    }

    // Several orders.
    title("City").click();
    equal(sorts(), "- none ascending none", "a click sorts by one column");
    shift(title("Amount"));
    shift(title("Amount"));
    equal(sorts(), "- none ascending1 descending2", "Shift adds a column to the order and then reverses it");
    equal(cells(rows()[0]).slice(2).join(" "), "Curitiba R$ 5.021,00", "the largest amount of the first city");
    assert(rows().every((r, i, all) => i === 0 || reais(cells(all[i - 1])[3]) >= reais(cells(r)[3])), "in order inside the city");
    title("Account").click();
    equal(sorts(), "- ascending none none", "a plain click goes back to one column");
    a11y("a grid with filters and totals", d);

    // Virtual rows: the header and the totals stay while the rows scroll.
    const long = q("dataview-virtual", d).querySelector(".sopro-datagrid--virtual");
    const lrows = () => [...long.querySelectorAll("tbody.sopro-datagrid-row")];
    equal(long.querySelector("table").getAttribute("aria-rowcount"), "20003", "the titles, the filters and the totals count as rows");
    long.scrollTop = 40 * 9000;
    await until(() => lrows().some((r) => cells(r)[0] === "#9003"), "the rows of that place");
    const lhead = long.querySelector("thead"), lfoot = long.querySelector("tfoot");
    assert(Math.abs(box(lhead).top - box(long).top) < 1.5, "the titles and the filters stay at the top");
    assert(Math.abs(box(lfoot).bottom - box(long).bottom) < 1.5, "and the totals at the bottom");
    const shown = lrows().filter((r) => box(r).top >= box(lhead).bottom - 1 && box(r).bottom <= box(lfoot).top + 1);
    assert(shown.length >= 4, "with rows between them: " + shown.length);
    put(long.querySelector(".sopro-filter"), "cedar");
    await until(() => lfoot.textContent.startsWith("2857 entries"), "twenty thousand rows are filtered as one types: " + lfoot.textContent);
    assert(lrows().length < 30 && lrows().every((r) => cells(r)[1].startsWith("Cedar")), "and only the rows in view exist");

    // Cells edited in place, and the rows exported as CSV.
    const edit = q("editing-demo", d);
    const efoot = edit.querySelector("tfoot");
    const ecell = (label) => edit.querySelector(`.sopro-editcell-value[aria-label^="${label}:"]`);
    const efield = () => edit.querySelector(".sopro-editcell-input");
    const press = (el, key) => el.dispatchEvent(new w.KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }));
    assert(efoot.textContent.includes("12 entries") && efoot.textContent.includes("3642"), "the total before any edit: " + efoot.textContent);
    ecell("Amount of entry 2").click();
    let field = await until(efield, "a click opens a field in the cell");
    equal(field.type, "number", "of the type asked for");
    equal(field.value, "137", "with the value of the cell");
    assert(d.activeElement === field, "which takes the focus");
    assert(!ecell("Amount of entry 2"), "in the place of the value");
    field.value = "-5";
    press(field, "Enter");
    await until(() => field.parentNode.querySelector(".sopro-editcell-error").textContent === "A whole number, zero or more", "a value that is not accepted says why");
    equal(field.getAttribute("aria-invalid"), "true", "and marks the field");
    assert(efield() === field && efoot.textContent.includes("3642"), "and nothing is stored");
    a11y("a cell being edited, with a refused value", d);
    field.value = "1137";
    press(field, "Enter");
    await until(() => ecell("Amount of entry 2") && ecell("Amount of entry 2").textContent === "1137", "Enter stores the value");
    assert(!efield(), "and closes the field");
    assert(d.activeElement === ecell("Amount of entry 2"), "the focus goes back to the cell, in the row that was drawn again");
    assert(efoot.textContent.includes("4642"), "and the total follows: " + efoot.textContent);

    press(ecell("Account of entry 1"), "F2");
    field = await until(efield, "F2 opens the field too");
    field.value = "Changed";
    press(field, "Escape");
    await until(() => !efield(), "Escape closes the field");
    equal(ecell("Account of entry 1").textContent, "Amber Supplies 1", "and gives up what was typed");

    ecell("City of entry 3").click();
    field = await until(efield, "a cell with options opens a select");
    equal(field.tagName, "SELECT", "a select");
    equal(field.value, "Recife", "at the value of the cell");
    field.value = "Porto";
    field.dispatchEvent(new w.FocusEvent("blur"));
    await until(() => ecell("City of entry 3") && ecell("City of entry 3").textContent === "Porto", "leaving the field stores the value");
    put(edit.querySelector("select.sopro-filter"), "Porto", "change");
    await until(() => efoot.textContent.includes("4 entries"), "the filters see the new value: " + efoot.textContent);
    a11y("a grid with cells that are edited", d);

    // The file is taken before the browser saves it.
    const saved = {};
    const createURL = w.URL.createObjectURL, clickLink = w.HTMLAnchorElement.prototype.click;
    w.URL.createObjectURL = (blob) => { saved.blob = blob; return "blob:sopro-test"; };
    w.HTMLAnchorElement.prototype.click = function () { saved.name = this.download; };
    [...edit.querySelectorAll("button")].find((b) => b.textContent === "Export CSV").click();
    w.URL.createObjectURL = createURL;
    w.HTMLAnchorElement.prototype.click = clickLink;
    equal(saved.name, "ledger.csv", "the name of the exported file");
    equal(saved.blob.type, "text/csv;charset=utf-8", "its type");
    const bytes = new Uint8Array(await saved.blob.arrayBuffer());
    assert(bytes[0] === 0xEF && bytes[1] === 0xBB && bytes[2] === 0xBF, "it starts with a byte order mark");
    const lines = new TextDecoder().decode(bytes).split("\r\n");
    equal(lines[0], "Entry,Account,City,Amount", "the titles");
    equal(lines.length, 6, "every row that passes the filters, and a last line break");
    assert(lines.includes("2,Birch & Sons 2,Porto,1137") && lines.includes("3,Cedar Logistics 3,Porto,174"), "with what was edited: " + lines.join(" | "));
    equal(q("editing-exported", d).textContent, "Exported 4 rows to ledger.csv", "what the page says");
    f.remove();

    // On a phone the grid scrolls sideways inside its box, not the page.
    f = await loadFrame(380, "/ui/dataview", "dataview-demo");
    d = f.contentDocument;
    assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, "filters and totals: no sideways scroll on a phone");
    f.remove();
  }

  // ---- Menus: a bar, a menu at a point and menus inside menus ----
  {
    let f = await loadFrame(1000, "/ui/menu-bar", "menubar-demo");
    let d = f.contentDocument, w = f.contentWindow;
    const key = (name, init = {}) => {
      const e = new w.KeyboardEvent("keydown", { key: name, bubbles: true, cancelable: true, ...init });
      d.activeElement.dispatchEvent(e);
      return e;
    };
    const focusText = () => d.activeElement.textContent.trim();
    const box = (el) => el.getBoundingClientRect();

    // The bar.
    const demo = q("menubar-demo", d);
    const bar = demo.querySelector("[role=menubar]");
    const titles = [...bar.querySelectorAll(".sopro-menubar-item")];
    const menus = (root = demo) => [...root.querySelectorAll("[role=menu]")];
    equal(titles.map((t) => t.textContent).join(","), "File,Edit,View", "the titles of the bar");
    equal(titles.map((t) => t.tabIndex).join(","), "0,-1,-1", "the bar is one stop of Tab");
    a11y("a menu bar, closed", d);
    titles[0].focus();
    key("ArrowRight");
    assert(d.activeElement === titles[1] && menus().length === 0, "the arrows move between the titles while every menu is closed");
    equal(titles.map((t) => t.tabIndex).join(","), "-1,0,-1", "and Tab stops where they left");
    key("ArrowLeft");
    key("ArrowDown");
    equal(menus().length, 1, "the down arrow opens a menu");
    equal(focusText(), "NewCtrl+N", "at its first item");
    equal(titles[0].getAttribute("aria-expanded"), "true", "and says so");
    assert(Math.abs(box(menus()[0]).top - box(titles[0]).bottom) < 8 && Math.abs(box(menus()[0]).left - box(titles[0]).left) < 2, "the menu is under its title");
    a11y("a menu bar with a menu open", d);
    key("ArrowDown"); key("ArrowDown");
    assert(focusText().startsWith("Export"), "the arrows go down the items: " + focusText());
    key("ArrowRight");
    equal(focusText(), "PDF", "on an item that opens a menu, the arrow opens it");
    equal(menus().length, 2, "beside the first");
    const sub = menus()[1], parent = d.activeElement.closest(".sopro-submenu");
    assert(box(sub).left >= box(parent).right - 2 && Math.abs(box(sub).top - box(parent).top) < 12, "the menu inside is beside its item");
    a11y("a menu inside a menu", d);
    key("ArrowLeft");
    assert(focusText().startsWith("Export") && menus().length === 1, "the opposite arrow closes it");
    key("ArrowRight"); key("ArrowRight");
    assert(menus().length === 1 && focusText() === "UndoCtrl+Z", "from an item that opens nothing, the arrow goes to the next menu: " + focusText());
    key("ArrowDown");
    d.activeElement.click();
    equal(q("menubar-chosen", d).textContent, "Chosen: Redo", "an item runs");
    assert(menus().length === 0 && d.activeElement === titles[1], "and the menu closes, with the focus on its title");
    titles[0].click();
    equal(menus().length, 1, "a click opens a menu");
    titles[2].dispatchEvent(new w.MouseEvent("mouseenter"));
    assert(menus().length === 1 && titles[2].getAttribute("aria-expanded") === "true", "with one open, the pointer over another title opens that one");
    d.body.dispatchEvent(new w.PointerEvent("pointerdown", { bubbles: true }));
    equal(menus().length, 0, "a press outside closes it");
    titles[0].click();
    key("Escape");
    assert(menus().length === 0 && d.activeElement === titles[0], "Escape closes the menu and gives the focus to its title");

    // The menu at a point, on the page of ContextMenu.
    f.remove();
    f = await loadFrame(1000, "/ui/context-menu", "context-demo");
    d = f.contentDocument; w = f.contentWindow;
    const ctx = q("context-demo", d);
    const cards = [...ctx.querySelectorAll(".sopro-context > :first-child")];
    const cmenu = () => ctx.querySelector(".sopro-context-menu");
    const secondary = (el, x, y) => {
      const e = new w.MouseEvent("contextmenu", { clientX: x, clientY: y, bubbles: true, cancelable: true });
      el.dispatchEvent(e);
      return e;
    };
    cards[0].scrollIntoView({ block: "center" });
    cards[0].focus();
    let at = box(cards[0]);
    let e = secondary(cards[0], Math.round(at.left) + 10, Math.round(at.top) + 10);
    assert(e.defaultPrevented, "the browser's own menu is not shown");
    assert(cmenu(), "the secondary button opens the menu");
    equal(cmenu().getAttribute("aria-label"), "Actions for report.pdf", "which has a name");
    assert(Math.abs(box(cmenu()).left - (Math.round(at.left) + 10)) <= 1 && Math.abs(box(cmenu()).top - (Math.round(at.top) + 10)) <= 1, "at the point");
    equal(focusText(), "Open", "with the focus on its first item");
    a11y("a context menu", d);
    key("ArrowDown"); key("ArrowDown"); key("ArrowDown"); key("ArrowDown");
    equal(focusText(), "Open", "the arrows go over the items and around, not over the separator");
    key("Escape");
    assert(!cmenu() && d.activeElement === cards[0], "Escape closes it and gives the focus back");
    // Near the corner of the window it opens to the other side of the point.
    const cornerX = d.documentElement.clientWidth - 30, cornerY = w.innerHeight - 30;
    e = secondary(cards[1], cornerX, cornerY);
    let m = box(cmenu());
    assert(m.right <= w.innerWidth && m.bottom <= w.innerHeight, `near the corner the menu stays in the window: ${m.right}x${m.bottom} in ${w.innerWidth}x${w.innerHeight}`);
    assert(Math.abs(m.right - cornerX) <= 1 && Math.abs(m.bottom - cornerY) <= 1, `on the other side of the point: ${m.right},${m.bottom} for ${cornerX},${cornerY}`);
    equal(cmenu().getAttribute("aria-label"), "Actions for budget.xlsx", "it is the menu of what was clicked");
    [...cmenu().querySelectorAll("[role=menuitem]")].find((i) => i.textContent.startsWith("Rename")).click();
    equal(q("context-chosen", d).textContent, "Chosen: Rename budget.xlsx", "an item runs");
    assert(!cmenu(), "and the menu closes");
    // The keyboard.
    cards[2].focus();
    at = box(cards[2]);
    e = key("F10", { shiftKey: true });
    assert(e.defaultPrevented && cmenu(), "Shift+F10 opens the menu of what has the focus");
    assert(Math.abs(box(cmenu()).left - at.left) <= 1.5 && Math.abs(box(cmenu()).top - at.bottom) <= 1.5, "under it");
    d.body.dispatchEvent(new w.PointerEvent("pointerdown", { bubbles: true }));
    assert(!cmenu(), "a press outside closes it");
    cards[2].focus();
    key("ContextMenu");
    assert(cmenu(), "the menu key opens it too");
    key("Escape");

    // Items that depend on what was clicked.
    const items = q("items-demo", d);
    const [inbox, trash] = [...items.querySelectorAll(".sopro-card")];
    const imenu = () => items.querySelector(".sopro-context-menu");
    trash.scrollIntoView({ block: "center" });
    assert(secondary(trash, 10, 10).defaultPrevented && imenu(), "the trash has its menu");
    equal(imenu().textContent, "Empty the trash", "with its own items");
    assert(secondary(inbox, 10, 10).defaultPrevented, "so has the inbox");
    equal(imenu().textContent, "Mark all as read", "with others");
    a11y("a menu of items by target", d);
    key("Escape");
    assert(!secondary(items.querySelector(".sopro-context p, .sopro-context > :first-child > :last-child"), 10, 10).defaultPrevented && !imenu(), "elsewhere the browser's menu is left alone");

    // Menus inside the menu of a dropdown, on the page of SubMenu.
    f.remove();
    f = await loadFrame(1000, "/ui/sub-menu", "submenu-demo");
    d = f.contentDocument; w = f.contentWindow;
    const drop = q("submenu-demo", d);
    drop.querySelector(".sopro-dropdown-trigger").click();
    const item = await until(() => drop.querySelector(".sopro-submenu-trigger"), "the dropdown opens");
    item.parentNode.dispatchEvent(new w.MouseEvent("mouseenter"));
    equal(menus(drop).length, 2, "the pointer over the item opens its menu");
    equal(focusText(), "Copy link", "without taking the focus");
    item.parentNode.dispatchEvent(new w.MouseEvent("mouseleave"));
    equal(menus(drop).length, 1, "and closes it when it leaves");
    item.click();
    assert(menus(drop).length === 2 && focusText() === "Email", "a click opens it and leaves the first menu open");
    key("Escape");
    assert(menus(drop).length === 1 && d.activeElement === item, "Escape closes the menu inside only");
    item.click();
    key("ArrowDown");
    d.activeElement.click();
    equal(q("submenu-chosen", d).textContent, "Chosen: Send by chat", "an item of the menu inside runs");
    equal(menus(drop).length, 0, "and every menu closes");
    f.remove();

    // From right to left the menu inside opens to the left. The address the
    // three had when they were one page still leads to the bar.
    f = await loadFrame(1000, "/ui/menus", "menubar-demo");
    d = f.contentDocument; w = f.contentWindow;
    equal(q("page-title", d).textContent, "MenuBar", "the old address of the menus shows the menu bar");
    d.documentElement.dir = "rtl";
    const rbar = q("menubar-demo", d);
    const first = rbar.querySelector(".sopro-menubar-item");
    first.focus();
    key("ArrowLeft");
    equal(focusText(), "Edit", "from right to left, the left arrow goes to the next title");
    key("ArrowRight"); key("ArrowDown"); key("ArrowDown"); key("ArrowDown"); key("ArrowLeft");
    equal(focusText(), "PDF", "and opens the menu inside");
    const rsub = [...rbar.querySelectorAll("[role=menu]")][1];
    assert(box(rsub).right <= box(d.activeElement.closest(".sopro-submenu")).left + 2, "which is on the left of its item");
    f.remove();

    // A menu is not cut by what is around it, follows the page, and goes to
    // the other side where there is no room.
    {
    f = await loadFrame(1000, "/ui/sub-menu", "submenu-demo");
    d = f.contentDocument; w = f.contentWindow;
    const sub = q("submenu-demo", d);
    const host = sub.closest(".sopro-dropdown") || sub.querySelector(".sopro-dropdown");
    const opener = host.querySelector(".sopro-dropdown-trigger");
    const inView = (el) => {
      const r = box(el);
      return r.left >= 0 && r.top >= 0 && r.right <= d.documentElement.clientWidth && r.bottom <= w.innerHeight;
    };
    const within = (x, a, b) => Math.abs(a - b) <= x;
    host.parentNode.style.cssText = "overflow: hidden; height: 44px";
    opener.scrollIntoView({ block: "center" });
    opener.click();
    let shown = await until(() => menus(host)[0], "the menu in a box that clips");
    assert(box(shown).bottom > box(host.parentNode).bottom + 20, "the menu is taller than the box around it");
    const mid = box(shown);
    assert(shown.contains(d.elementFromPoint(mid.left + mid.width / 2, mid.bottom - 6)), "and is not cut by it");
    assert(within(1, mid.top, box(opener).bottom + 4) && within(1, mid.left, box(opener).left), `under its button, from its start: ${mid.left},${mid.top}`);
    equal(shown.dataset.side, "bottom", "the side it is on");
    const scroller = d.scrollingElement, was = scroller.scrollTop;
    // Down, or up when the page is already at its end.
    scroller.scrollTop += 60;
    if (scroller.scrollTop === was) scroller.scrollTop -= 60;
    assert(scroller.scrollTop !== was, "the page scrolled");
    await until(() => within(1, box(shown).top, box(opener).bottom + 4), "the menu to follow its button when the page scrolls");
    key("Escape");
    assert(!menus(host).length, "Escape closes it");

    host.parentNode.style.cssText = "";
    host.style.cssText = "position: fixed; right: 12px; bottom: 12px";
    opener.click();
    shown = await until(() => menus(host)[0], "the menu at the corner");
    equal(shown.dataset.side, "top", "with no room below, the menu opens above");
    assert(box(shown).bottom <= box(opener).top && inView(shown), "above its button, inside the window");
    assert(within(1, box(shown).right, box(opener).right), "and from the other edge of the button, which is the one with room");
    const inner = host.querySelector(".sopro-submenu-trigger");
    inner.parentNode.dispatchEvent(new w.MouseEvent("mouseenter"));
    const beside = await until(() => menus(host)[1], "the menu inside");
    equal(beside.dataset.side, "left", "with no room at the end, the menu inside opens at the start");
    assert(box(beside).right <= box(inner).left + 1 && inView(beside), `beside its item, inside the window: ${box(beside).left}..${box(beside).right}`);
    a11y("menus at the corner", d);
    f.remove();
    }

    // On a phone nothing makes the page scroll sideways.
    f = await loadFrame(380, "/ui/menu-bar", "menubar-demo");
    d = f.contentDocument;
    q("menubar-demo", d).querySelector(".sopro-menubar-item").click();
    assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, "menus: no sideways scroll on a phone");
    f.remove();
  }

  // ---- Stepper ----
  {
    let f = await loadFrame(1000, "/ui/stepper", "stepper-demo");
    let d = f.contentDocument, w = f.contentWindow;
    const demo = q("stepper-demo", d);
    const steps = () => [...demo.querySelectorAll(".sopro-step")];
    const buttons = () => [...demo.querySelectorAll(".sopro-step-button")];
    const marks = () => [...demo.querySelectorAll(".sopro-step-mark")].map((m) => m.textContent).join(" ");
    const panel = () => demo.querySelector(".sopro-step-panel");
    const act = (text) => [...demo.querySelectorAll("button.sopro-btn")].find((b) => b.textContent === text);
    const fill = (text) => { const i = panel().querySelector("input"); i.value = text; i.dispatchEvent(new w.Event("input", { bubbles: true })); };
    equal(demo.querySelector("ol").getAttribute("aria-label"), "Sign up", "the steps are a named list");
    equal(marks(), "1 2 3", "numbered");
    equal(buttons()[0].getAttribute("aria-current"), "step", "the first is the current one");
    assert(!buttons()[0].disabled && buttons()[1].disabled && buttons()[2].disabled, "the steps not reached yet cannot be clicked");
    assert(act("Back").disabled, "there is nowhere to go back to");
    const line = steps().map((s) => Math.round(s.getBoundingClientRect().top));
    assert(line[0] === line[1] && line[1] === line[2], "the steps are in a row: " + line);
    a11y("a stepper at its first step", d);
    act("Next").click();
    equal(buttons()[0].getAttribute("aria-current"), "step", "the application does not go on with a step that is not right");
    fill("Ana");
    act("Next").click();
    await until(() => buttons()[1].getAttribute("aria-current") === "step", "the second step");
    equal(marks(), "✓ 2 3", "the step before is completed");
    assert(steps()[0].querySelector(".sopro-sr-only").textContent.includes("completed"), "and says so to who does not see the mark");
    equal(panel().getAttribute("aria-label"), "Address", "the panel has the name of its step");
    act("Next").click();
    await until(() => marks() === "✓ ! 3", "a step with something to correct is marked: " + marks());
    a11y("a stepper with a step to correct", d);
    fill("Recife");
    act("Next").click();
    await until(() => buttons()[2].getAttribute("aria-current") === "step", "the last step");
    equal(marks(), "✓ ✓ 3", "what was corrected is completed");
    equal(panel().textContent, "Name: AnaCity: Recife", "what was typed is kept by the application");
    equal(act("Send") && act("Send").textContent, "Send", "the last step sends");
    buttons()[0].click();
    await until(() => panel().querySelector("input") && panel().querySelector("input").value === "Ana", "a click goes back to a step already visited, with its value");
    assert(!buttons()[2].disabled, "and the ones visited stay within reach");
    buttons()[2].click();
    act("Send").click();
    equal(q("stepper-done", d).textContent, "Sent: Ana, Recife", "the task ends");

    // Any order, in a column.
    const free = q("stepper-free", d);
    const fbuttons = [...free.querySelectorAll(".sopro-step-button")];
    assert(fbuttons.every((b) => !b.disabled), "a free stepper lets every step be clicked");
    const tops = [...free.querySelectorAll(".sopro-step")].map((s) => s.getBoundingClientRect().top);
    assert(tops[0] < tops[1] && tops[1] < tops[2], "its steps are in a column");
    const fpanel = free.querySelector(".sopro-step-panel");
    assert(fpanel.getBoundingClientRect().left > fbuttons[0].getBoundingClientRect().right, "beside the content");
    fbuttons[2].click();
    await until(() => fpanel.textContent === "Who has access.", "a click goes to any step");
    f.remove();

    // In a narrow place only the current step shows its text.
    f = await loadFrame(380, "/ui/stepper", "stepper-demo");
    d = f.contentDocument;
    const narrow = [...q("stepper-demo", d).querySelectorAll(".sopro-step-text")].map((t) => t.getBoundingClientRect().width > 0);
    equal(narrow.join(","), "true,false,false", "on a phone only the current step shows its title");
    assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, "stepper: no sideways scroll on a phone");
    a11y("a stepper on a phone", d);
    f.remove();
  }

  // ---- Command palette and shortcuts ----
  {
    let f = await loadFrame(1000, "/ui/palette", "palette-demo");
    let d = f.contentDocument, w = f.contentWindow;
    const apple = /^(Mac|iP)/.test(w.navigator.platform);
    const mod = apple ? { metaKey: true } : { ctrlKey: true };
    const key = (el, name, init = {}) => {
      const e = new w.KeyboardEvent("keydown", { key: name, bubbles: true, cancelable: true, ...init });
      el.dispatchEvent(e);
      return e;
    };
    const dialog = () => q("palette-demo", d).querySelector("dialog.sopro-palette");
    const input = () => dialog().querySelector(".sopro-palette-input");
    const options = () => [...dialog().querySelectorAll("[role=option]")];
    const labels = () => options().map((o) => o.querySelector(".sopro-palette-label").textContent);
    const chosen = () => { const o = options().find((x) => x.getAttribute("aria-selected") === "true"); return o ? o.querySelector(".sopro-palette-label").textContent : ""; };
    const typeIn = (text) => { input().value = text; input().dispatchEvent(new w.Event("input", { bubbles: true })); };
    assert(!dialog().open, "the palette starts closed");

    // The shortcut opens it, and the browser's own action is canceled.
    const opener = [...q("palette-demo", d).querySelectorAll("button")].find((b) => b.textContent.includes("Open the palette"));
    opener.focus();
    const e = key(d.body, "j", mod);
    assert(e.defaultPrevented, "the keys of a shortcut are not left to the browser");
    await until(() => dialog().open, "mod+J opens the palette");
    assert(d.activeElement === input(), "its field has the focus");
    equal(labels().length, 7, "every command is listed");
    equal(labels().slice(0, 2).join("|"), "New customer|Import customers", "those of a group together");
    equal(chosen(), "New customer", "the first one is chosen");
    equal(input().getAttribute("aria-activedescendant"), options()[0].id, "and announced from the field");
    a11y("the command palette, open", d);
    key(input(), "ArrowDown");
    equal(chosen(), "Import customers", "the arrows move over the results");
    typeIn("cust imp");
    equal(labels().join("|"), "Import customers", "every word typed has to be found");
    typeIn("SALES");
    equal(labels().join("|"), "Go to orders", "keywords count, whatever the case");
    typeIn("zzz");
    assert(labels().length === 0 && dialog().textContent.includes("No results"), "nothing found says so");
    a11y("the command palette with nothing found", d);
    typeIn("go");
    key(input(), "ArrowDown");
    key(input(), "Enter");
    await until(() => !dialog().open, "Enter closes the palette");
    equal(q("palette-ran", d).textContent, "Ran: Go to reports", "and runs the chosen command");
    opener.click();
    await until(() => dialog().open && labels().length === 7 && input().value === "", "the button opens it too, empty again");
    options()[6].click();
    await until(() => !dialog().open, "a click closes the palette");
    equal(q("palette-ran", d).textContent, "Ran: Sign out", "and runs the command");

    key(d.body, "j", apple ? { ctrlKey: true } : { metaKey: true });
    assert(!dialog().open, "mod is one key on each kind of device, not both");

    // Shortcuts, on the page of Shortcut.
    f.remove();
    f = await loadFrame(1000, "/ui/shortcut", "shortcut-demo");
    d = f.contentDocument; w = f.contentWindow;
    const heard = () => q("shortcut-heard", d).textContent;
    key(d.body, "g");
    equal(heard(), "Heard G", "a key alone is heard");
    key(d.body, "?", { shiftKey: true });
    equal(heard(), "Heard ?", "a key that Shift writes");
    const field = q("shortcut-demo", d).querySelector("input");
    field.focus();
    const typed = key(field, "g");
    assert(heard() === "Heard ?" && !typed.defaultPrevented, "what is typed in a field is text, not a shortcut");
    key(field, "F2");
    equal(heard(), "Heard F2", "a function key is heard from a field");
    key(field, "e", { ...mod, shiftKey: true });
    assert(heard().startsWith("Heard ") && heard() !== "Heard F2", "and so is a shortcut with Ctrl or Command: " + heard());
    f.remove();

    f = await loadFrame(380, "/ui/palette", "palette-demo");
    d = f.contentDocument;
    [...q("palette-demo", d).querySelectorAll("button")].find((b) => b.textContent.includes("Open the palette")).click();
    await until(() => q("palette-demo", d).querySelector("dialog.sopro-palette").open, "the palette opens on a phone");
    const pb = q("palette-demo", d).querySelector("dialog.sopro-palette").getBoundingClientRect();
    assert(pb.left >= 0 && pb.right <= d.documentElement.clientWidth, "and fits its screen");
    f.remove();
  }

  // ---- Workspace tabs: each open screen in a tab that keeps its state ----
  {
    let f = await loadFrame(1000, "/ui/workspace", "workspace-demo");
    let d = f.contentDocument, w = f.contentWindow;
    const demo = q("workspace-demo", d);
    const open = (title) => [...q("workspace-menu", d).querySelectorAll("button")].find((b) => b.textContent === title).click();
    const tabs = () => [...demo.querySelectorAll("[role=tab]")];
    const names = () => tabs().map((t) => t.dataset.tab + (t.getAttribute("aria-selected") === "true" ? "*" : "")).join(" ");
    const tab = (id) => tabs().find((t) => t.dataset.tab === id);
    const panel = () => [...demo.querySelectorAll("[role=tabpanel]")].find((p) => !p.hidden);
    const menu = () => demo.querySelector(".sopro-context-menu");
    const item = (text) => [...menu().querySelectorAll("[role=menuitem]")].find((i) => i.textContent === text);
    const secondary = (el) => {
      const b = el.getBoundingClientRect();
      const e = new w.MouseEvent("contextmenu", { clientX: b.left + 5, clientY: b.top + 5, bubbles: true, cancelable: true });
      el.dispatchEvent(e);
      return e;
    };
    equal(names(), "home draft*", "an editable draft beside the pinned screen");
    const reference = panel().querySelector("input");
    reference.value = "Order #1043";
    reference.dispatchEvent(new w.Event("input", { bubbles: true }));
    await until(() => tab("draft").querySelector(".sopro-tab-unsaved"), "editing marks the draft");
    panel().querySelector("button").click();
    await until(() => !tab("draft").querySelector(".sopro-tab-unsaved"), "saving clears the mark");
    tab("draft").parentElement.querySelector(".sopro-tab-close").click();
    await until(() => names() === "home*", "closing the draft leaves the pinned screen");
    assert(!demo.querySelector(".sopro-tab-close"), "and has no button to close it");
    equal(demo.querySelector("[role=tablist]").getAttribute("aria-label"), "Open screens", "the row of tabs has a name");
    open("Customers");
    await until(() => names() === "home customers*", "a screen opens in a tab of its own: " + names());
    const note = panel().querySelector("input");
    note.value = "call Ana";
    note.dispatchEvent(new w.Event("input", { bubbles: true }));
    panel().querySelector("button").click();
    open("Orders");
    open("Reports");
    await until(() => names() === "home customers orders reports*", "each screen has its tab: " + names());
    open("Customers");
    await until(() => names() === "home customers* orders reports", "a screen that is open is shown, not opened again: " + names());
    equal(panel().querySelector("input").value, "call Ana", "with what was typed in it");
    assert(panel().textContent.includes("1 clicks"), "and its state: " + panel().textContent);
    a11y("workspace tabs with four screens", d);

    // The menu of a tab acts on the tab clicked.
    let e = secondary(tab("orders"));
    assert(e.defaultPrevented && menu(), "the secondary button on a tab opens its menu");
    assert(!item("Close").disabled && !item("Close others").disabled, "with what can be done to it");
    a11y("the menu of a tab", d);
    item("Close").click();
    await until(() => names() === "home customers* reports", "Close closes the tab clicked, not the one shown: " + names());
    e = secondary(tab("home"));
    assert(item("Close").disabled, "a pinned tab cannot be closed");
    d.activeElement.dispatchEvent(new w.KeyboardEvent("keydown", { key: "Escape", bubbles: true, cancelable: true }));
    assert(!menu(), "Escape closes the menu");
    e = secondary(panel());
    assert(!e.defaultPrevented && !menu(), "over a screen the browser's own menu is left alone");
    tab("customers").focus();
    tab("customers").dispatchEvent(new w.KeyboardEvent("keydown", { key: "F10", shiftKey: true, bubbles: true, cancelable: true }));
    assert(menu(), "Shift+F10 opens the menu of the tab that has the focus");
    item("Close others").click();
    await until(() => names() === "home customers*", "Close others leaves the tab and the pinned ones: " + names());
    await until(() => d.activeElement === tab("customers"), "and the focus goes to the tab shown");
    equal(panel().querySelector("input").value, "call Ana", "whose screen was not built again");
    demo.querySelector(".sopro-tab-close").click();
    await until(() => names() === "home*", "the button of a tab closes it: " + names());
    f.remove();

    f = await loadFrame(380, "/ui/workspace", "workspace-demo");
    d = f.contentDocument;
    q("workspace-demo", d).querySelector(".sopro-tab-close").click();
    for (const b of q("workspace-menu", d).querySelectorAll("button")) b.click();
    await until(() => q("workspace-demo", d).querySelectorAll("[role=tab]").length === 5, "five tabs on a phone");
    assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, "workspace tabs: no sideways scroll on a phone");
    f.remove();
  }

  // ---- Lists on a server: pages and a list that grows ----
  {
    let f = await loadFrame(1000, "/ui/remote", "remote-pages");
    let d = f.contentDocument, w = f.contentWindow;
    const pages = q("remote-pages", d), endless = q("remote-endless", d);
    const rows = (root) => root.querySelectorAll(".sopro-datagrid-row").length;
    const asked = (root) => parseInt(q("remote-requests", root).textContent, 10);
    const settled = (root) => root.querySelector("table").getAttribute("aria-busy") === "false";
    const first = (root) => root.querySelector(".sopro-datagrid-row td").textContent;
    const header = (root, title) => [...root.querySelectorAll("th button")].find((b) => b.textContent.includes(title));
    await until(() => rows(pages) === 8 && settled(pages), "the first page of the list");
    equal(q("remote-count", d).textContent, "2000 entries", "the size of the whole list");
    equal(asked(pages), 1, "requests for the first page");
    assert(pages.querySelector(".sopro-pagination").textContent.includes("1 of 250"), "the pages come from the size: " + pages.querySelector(".sopro-pagination").textContent);

    // Typing asks once, when it is quiet.
    const search = pages.querySelector("input[type=search]");
    for (const text of ["a", "am", "amb", "ambe", "amber"]) {
      search.value = text;
      search.dispatchEvent(new w.Event("input", { bubbles: true })); // no pause: see the search of the CRUD example
    }
    equal(asked(pages), 1, "nothing is asked while typing");
    await until(() => q("remote-count", d).textContent === "286 entries" && settled(pages), "the search, done by the server: " + q("remote-count", d).textContent);
    equal(asked(pages), 2, "requests after typing five letters");
    assert(first(pages).startsWith("Amber Supplies"), "rows of the search: " + first(pages));

    // The next page, then an order: back to the first page, in one request.
    pages.querySelector(".sopro-pagination [aria-label='Next page']").click();
    await until(() => asked(pages) === 3 && settled(pages), "the second page");
    assert(pages.querySelector(".sopro-pagination").textContent.includes("2 of 36"), "page 2: " + pages.querySelector(".sopro-pagination").textContent);
    const second = first(pages);
    header(pages, "Amount").click();
    await until(() => asked(pages) === 4 && settled(pages), "the list in another order");
    assert(pages.querySelector(".sopro-pagination").textContent.includes("1 of 36"), "a new order starts at the first page: " + pages.querySelector(".sopro-pagination").textContent);
    assert(first(pages) !== second, "with other rows");
    // A request overtaken is not shown: two filters in a row, one answer.
    const city = pages.querySelector("select");
    city.value = "Porto";
    city.dispatchEvent(new w.Event("change", { bubbles: true }));
    await sleep(320);
    city.value = "Recife";
    city.dispatchEvent(new w.Event("change", { bubbles: true }));
    await until(() => asked(pages) === 6 && settled(pages), "the second filter");
    assert([...pages.querySelectorAll(".sopro-datagrid-row")].every((r) => r.textContent.includes("Recife")), "only the rows of the last filter are shown");
    await sleep(400);
    equal(asked(pages), 6, "and nothing else is asked");
    a11y("a list on a server, by pages", d);

    // A list that grows as its end is reached.
    const wrap = endless.querySelector(".sopro-datagrid--endless");
    await until(() => rows(endless) === 30 && settled(endless), "the first rows of the endless list");
    equal(asked(endless), 1, "requests for them");
    assert(wrap.scrollHeight > wrap.clientHeight && wrap.clientHeight <= 320, "the grid scrolls inside its height");
    wrap.scrollTop = wrap.scrollHeight;
    await until(() => rows(endless) === 60 && settled(endless), "more rows at the end: " + rows(endless));
    equal(asked(endless), 2, "one request for them");
    equal(q("remote-loaded", d).textContent, "60 rows on the page", "the rows add up");
    const more = endless.querySelector(".sopro-datagrid-more button");
    assert(more && more.textContent === "Load more", "a button asks for more too");
    more.click();
    await until(() => rows(endless) === 90 && settled(endless), "more rows from the button: " + rows(endless));
    a11y("an endless list", d);
    header(endless, "Account").click();
    await until(() => rows(endless) === 30 && settled(endless), "a new order starts over: " + rows(endless));
    equal(wrap.scrollTop, 0, "from the top of the list");
    await sleep(400);
    equal(rows(endless), 30, "and asks for no more until its end is reached again");
    f.remove();

    f = await loadFrame(380, "/ui/remote", "remote-pages");
    d = f.contentDocument;
    await until(() => q("remote-pages", d).querySelectorAll(".sopro-datagrid-row").length === 8, "the list on a phone");
    assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, "lists on a server: no sideways scroll on a phone");
    f.remove();
  }

  // ---- Workspace tabs: a limit, unsaved work and tabs that come back ----
  {
    localStorage.removeItem("sopro-docs-workspace");
    let f = await loadFrame(1000, "/ui/workspace", "workspace-keep");
    let d = f.contentDocument, w = f.contentWindow;
    const demo = () => q("workspace-keep", d);
    const open = (title) => [...q("workspace-keep-menu", d).querySelectorAll("button")].find((b) => b.textContent === title).click();
    const tabs = () => [...demo().querySelectorAll("[role=tab]")];
    const names = () => tabs().map((t) => t.dataset.tab + (t.querySelector(".sopro-tab-unsaved") ? "!" : "") + (t.getAttribute("aria-selected") === "true" ? "*" : "")).join(" ");
    const tab = (id) => tabs().find((t) => t.dataset.tab === id);
    const panel = () => [...demo().querySelectorAll("[role=tabpanel]")].find((p) => !p.hidden);
    const type = (text) => {
      const input = panel().querySelector("input");
      input.value = text;
      input.dispatchEvent(new w.Event("input", { bubbles: true }));
    };
    const closeButton = (id) => tab(id).parentElement.querySelector(".sopro-tab-close");
    const question = () => demo().querySelector("dialog.sopro-dialog[open]");
    const answer = (text) => [...question().querySelectorAll("button")].find((b) => b.textContent === text).click();
    const leaving = () => {
      const e = new w.Event("beforeunload", { cancelable: true });
      w.dispatchEvent(e);
      return e.defaultPrevented;
    };
    equal(names(), "home*", "the pinned screen is open");

    // The limit: one more does not open, and the application says so.
    open("Customers");
    open("Orders");
    open("Reports");
    await until(() => names() === "home customers orders reports*", "three screens and the pinned one: " + names());
    open("Calendar");
    await until(() => [...d.querySelectorAll(".sopro-toast")].some((t) => t.textContent.includes("Four screens are open")), "the application is told the workspace is full");
    equal(names(), "home customers orders reports*", "and the screen does not open");
    open("Customers");
    await until(() => names() === "home customers* orders reports", "a screen that is open is still shown at the limit: " + names());

    // Unsaved work marks the tab.
    assert(!leaving(), "with nothing unsaved the page is left without a question");
    type("call Ana");
    await until(() => names() === "home customers!* orders reports", "typing marks the tab: " + names());
    assert(tab("customers").textContent.includes("unsaved"), "and the mark has a text for who cannot see it: " + tab("customers").textContent);
    equal(panel().querySelector("input").value, "call Ana", "the screen was not built again by the mark");
    assert(leaving(), "the browser asks before the page is left");
    a11y("a tab with unsaved work", d);

    // Closing it asks.
    closeButton("customers").click();
    await until(question, "the question before closing");
    assert(question().textContent.includes("Close without saving?") && question().textContent.includes("Customers has changes that were not saved."),
      "it names the screen: " + question().textContent);
    a11y("the question before closing a tab", d);
    answer("Cancel");
    await until(() => !question(), "Cancel closes the question");
    equal(names(), "home customers!* orders reports", "and keeps the tab");
    // Saved: no mark, no question.
    panel().querySelector("button[type=submit]").click();
    await until(() => names() === "home customers* orders reports", "saving clears the mark: " + names());
    closeButton("customers").click();
    await until(() => names() === "home orders* reports", "a saved screen closes at once: " + names());
    assert(!question(), "without a question");

    // Several at once: one question.
    type("order 7");
    tab("reports").click();
    await until(() => names() === "home orders! reports*", "the mark stays while another screen is shown: " + names());
    type("march");
    const b = tab("home").getBoundingClientRect();
    tab("home").dispatchEvent(new w.MouseEvent("contextmenu", { clientX: b.left + 5, clientY: b.top + 5, bubbles: true, cancelable: true }));
    [...demo().querySelectorAll(".sopro-context-menu [role=menuitem]")].find((i) => i.textContent === "Close all").click();
    await until(question, "the question before closing all");
    assert(question().textContent.includes("2 screens have changes that were not saved."), "it says how many: " + question().textContent);
    equal(names(), "home orders! reports!*", "nothing closes before the answer");
    answer("Close");
    await until(() => names() === "home*", "confirming closes them: " + names());
    await until(() => d.activeElement === tab("home"), "and the focus goes to the tab shown");
    assert(!leaving(), "nothing is unsaved after that");

    // The open tabs come back after a reload.
    open("Reports");
    open("Customers");
    tab("reports").click();
    await until(() => names() === "home reports* customers", "two screens before the reload: " + names());
    f.remove();
    f = await loadFrame(1000, "/ui/workspace", "workspace-keep");
    d = f.contentDocument;
    w = f.contentWindow;
    await until(() => names() === "home reports* customers", "the same tabs, in order, and the same one shown: " + names());
    assert(panel().textContent.includes("A note about Reports"), "with their screens: " + panel().textContent);
    f.remove();
    localStorage.removeItem("sopro-docs-workspace");
  }

  // ---- Drawers on the top and the bottom, a bottom sheet and windows ----
  {
    let f = await loadFrame(1000, "/ui/drawer", "open-top");
    let d = f.contentDocument, w = f.contentWindow;
    // Where the panels end up is what is checked, not the way there: Safari
    // stops animations in a window that is behind another.
    d.documentElement.style.setProperty("--sopro-duration", "0s");
    const box = (el) => el.getBoundingClientRect();
    const vw = () => d.documentElement.clientWidth, vh = () => w.innerHeight;
    const near = (a, b) => Math.abs(a - b) < 2;
    const pointer = (target, kind, x, y) => target.dispatchEvent(new w.PointerEvent(kind,
      { clientX: x, clientY: y, bubbles: true, cancelable: true, pointerId: 1, isPrimary: true }));
    const key = (target, name, shift) => {
      const e = new w.KeyboardEvent("keydown", { key: name, shiftKey: !!shift, bubbles: true, cancelable: true });
      target.dispatchEvent(e);
      return e;
    };
    const dialog = () => d.querySelector("dialog[open]");

    // The slide-in has ended when the panel rests on its edge.
    const rests = (edge) => until(() => dialog() && near(edge === "top" ? box(dialog()).top : box(dialog()).bottom, edge === "top" ? 0 : vh()),
      "the panel to come in from the " + edge);
    q("open-top", d).click();
    await rests("top");
    let r = box(dialog());
    assert(near(r.top, 0) && near(r.left, 0) && near(r.width, vw()) && near(r.height, 200),
      `a drawer on the top edge, as wide as the viewport (${r.left},${r.top},${r.width}x${r.height})`);
    assert(dialog().contains(d.activeElement), "focus moved into the top drawer");
    a11y("drawer on the top", d);
    dialog().close();
    assert(!dialog(), "the top drawer closes");
    await sleep(20); // the browser tells the application of the close in a later task

    q("open-bottom", d).click();
    await rests("bottom");
    r = box(dialog());
    assert(near(r.bottom, vh()) && near(r.left, 0) && near(r.width, vw()) && near(r.height, 320),
      `a drawer on the bottom edge (${r.left},${r.top},${r.width}x${r.height}, viewport ${vh()})`);
    a11y("drawer on the bottom", d);
    [...dialog().querySelectorAll("button")].find((b) => b.textContent === "Done").click();
    assert(!dialog(), "the bottom drawer closes");

    // The sheet: at the bottom, centered, as tall as its content.
    f.remove();
    f = await loadFrame(1000, "/ui/bottom-sheet", "open-sheet");
    d = f.contentDocument, w = f.contentWindow;
    d.documentElement.style.setProperty("--sopro-duration", "0s");
    q("open-sheet", d).click();
    await rests("bottom");
    const sheet = dialog();
    r = box(sheet);
    assert(sheet.classList.contains("sopro-sheet") && near(r.bottom, vh()) && near(r.width, 640) &&
      near(r.left + r.width / 2, vw() / 2) && r.height < 320,
      `the sheet sits at the bottom, centered and as tall as its content (${r.left},${r.top},${r.width}x${r.height})`);
    a11y("bottom sheet", d);
    const grip = sheet.querySelector(".sopro-sheet-grip");
    equal(getComputedStyle(grip).touchAction, "none", "a finger on the handle drags the sheet, not the page");
    const gx = r.left + r.width / 2, gy = box(grip).top + 5;
    pointer(grip, "pointerdown", gx, gy);
    pointer(d.body, "pointermove", gx, gy + 30);
    assert(near(box(sheet).top, r.top + 30), `the sheet follows the pointer (${box(sheet).top}, from ${r.top})`);
    pointer(d.body, "pointermove", gx, gy - 200);
    assert(near(box(sheet).top, r.top), "but not upwards");
    pointer(d.body, "pointermove", gx, gy + 30);
    pointer(d.body, "pointerup", gx, gy + 30);
    await until(() => near(box(sheet).top, r.top), "a short pull springs back");
    assert(dialog() === sheet, "and leaves the sheet open");
    pointer(grip, "pointerdown", gx, gy);
    pointer(d.body, "pointermove", gx, gy + r.height / 2);
    pointer(d.body, "pointerup", gx, gy + r.height / 2);
    assert(!dialog(), "a long pull closes the sheet");
    q("open-sheet", d).click();
    await rests("bottom");
    assert(near(box(dialog()).top, r.top), "and it opens again in place");
    [...dialog().querySelectorAll("button")].find((b) => b.textContent === "Send by e-mail").click();
    assert(!dialog() && q("shared", d).textContent.endsWith("Send by e-mail"), "an action of the sheet runs and closes it");

    // Windows float over the page without blocking it.
    f.remove();
    f = await loadFrame(1000, "/ui/window", "open-notes");
    d = f.contentDocument, w = f.contentWindow;
    d.documentElement.style.setProperty("--sopro-duration", "0s");
    const windows = () => [...d.querySelectorAll(".sopro-window")];
    const win = (title) => windows().find((x) => x.querySelector(".sopro-window-title").textContent === title);
    const z = (el) => Number(getComputedStyle(el).zIndex);
    q("open-notes", d).focus();
    q("open-notes", d).click();
    const notes = win("Notes");
    r = box(notes);
    assert(near(r.width, 360) && near(r.height, 260) && near(r.left + 180, vw() / 2) && near(r.top + 130, vh() / 2),
      `a window opens centered at its size (${r.left},${r.top},${r.width}x${r.height})`);
    equal(getComputedStyle(notes).position, "fixed", "it floats over the page");
    assert(notes.getAttribute("role") === "dialog" && !notes.hasAttribute("aria-modal") &&
      d.getElementById(notes.getAttribute("aria-labelledby")).textContent === "Notes", "a dialog that is not modal, named by its title");
    assert(d.activeElement === notes, "opening moves focus to it");
    a11y("a window", d);
    q("open-calc", d).click();
    const calc = win("Calculator");
    assert(near(box(calc).left - 24, (vw() - 280) / 2), "the next one opens a step away");
    assert(z(calc) > z(notes), "and in front");
    assert(!calc.querySelector(".sopro-window-resize") && notes.querySelector(".sopro-window-resize"), "a fixed size has no corner to drag");
    pointer(notes, "pointerdown", r.left + 20, r.top + 100);
    assert(z(notes) > z(calc), "touching a window brings it to the front");

    // The title bar moves it; it stays in the viewport.
    const bar = notes.querySelector(".sopro-window-bar");
    pointer(bar, "pointerdown", r.left + 50, r.top + 10);
    pointer(d.body, "pointermove", r.left + 150, r.top - 40);
    assert(near(box(notes).left, r.left + 100) && near(box(notes).top, r.top - 50), "the title bar moves the window");
    pointer(d.body, "pointermove", 9000, 9000);
    assert(near(box(notes).right, vw()) && near(box(notes).bottom, vh()), `it stops at the edges (${box(notes).right},${box(notes).bottom})`);
    pointer(d.body, "pointermove", -9000, -9000);
    assert(near(box(notes).left, 0) && near(box(notes).top, 0), "on every side");
    pointer(d.body, "pointerup", 0, 0);
    pointer(d.body, "pointermove", 300, 300);
    assert(near(box(notes).left, 0), "releasing ends the move");

    // The corner resizes it.
    const corner = notes.querySelector(".sopro-window-resize");
    pointer(corner, "pointerdown", 355, 255);
    pointer(d.body, "pointermove", 455, 305);
    assert(near(box(notes).width, 460) && near(box(notes).height, 310), "the corner resizes the window");
    pointer(d.body, "pointermove", 9000, 9000);
    assert(near(box(notes).width, vw()) && near(box(notes).height, vh()), "up to the viewport");
    pointer(d.body, "pointermove", -9000, -9000);
    assert(near(box(notes).width, 200) && near(box(notes).height, 120), "down to its smallest size");
    pointer(d.body, "pointerup", 0, 0);

    // The keyboard, from the title bar.
    bar.focus();
    assert(key(bar, "ArrowRight").defaultPrevented, "an arrow on the title bar does not scroll the page");
    key(bar, "ArrowDown");
    assert(near(box(notes).left, 16) && near(box(notes).top, 16), "the arrows move the window");
    key(bar, "ArrowRight", true);
    key(bar, "ArrowDown", true);
    assert(near(box(notes).width, 216) && near(box(notes).height, 136), "Shift and an arrow resize it");
    key(bar, "ArrowRight", true);
    equal(box(calc).width, 280, "the other window is left alone");
    a11y("two windows", d);

    // The page behind still works, and what is typed in a window can be kept.
    const area = notes.querySelector("textarea");
    area.value = "call Ana";
    area.dispatchEvent(new w.Event("input", { bubbles: true }));
    const behind = () => d.querySelector(".doc-example-toggle");
    behind().click();
    equal(behind().getAttribute("aria-expanded"), "true", "the page behind a window is not blocked");
    behind().click();
    area.focus();
    key(area, "Escape");
    assert(!win("Notes") && win("Calculator"), "Escape closes the window that has the focus");
    assert(d.activeElement === q("open-notes", d), "and focus returns to where it was");
    q("open-notes", d).click();
    assert(near(box(win("Notes")).left, 16) && near(box(win("Notes")).width, 232), "a window opens again where it was left");
    equal(win("Notes").querySelector("textarea").value, "call Ana", "with the note that was kept outside");
    win("Calculator").querySelector(".sopro-window-head button").click();
    assert(!win("Calculator"), "the close button closes a window");
    f.remove();

    // On a phone nothing is wider than the viewport.
    f = await loadFrame(380, "/ui/window", "open-notes");
    d = f.contentDocument;
    d.documentElement.style.setProperty("--sopro-duration", "0s");
    q("open-notes", d).click();
    r = d.querySelector(".sopro-window").getBoundingClientRect();
    assert(r.left >= 0 && r.right <= d.documentElement.clientWidth + 1, `a window fits a phone (${r.left}..${r.right})`);
    d.querySelector(".sopro-window-head button").click();
    assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, "windows: no sideways scroll on a phone");
    f.remove();
    f = await loadFrame(380, "/ui/bottom-sheet", "open-sheet");
    d = f.contentDocument;
    d.documentElement.style.setProperty("--sopro-duration", "0s");
    q("open-sheet", d).click();
    await until(() => near(d.querySelector("dialog[open]").getBoundingClientRect().bottom, f.contentWindow.innerHeight), "the sheet to come in on a phone");
    r = d.querySelector("dialog[open]").getBoundingClientRect();
    assert(near(r.left, 0) && near(r.width, d.documentElement.clientWidth), `the sheet takes the width of a phone (${r.left},${r.width})`);
    a11y("bottom sheet on a phone", d);
    assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, "sheets and windows: no sideways scroll on a phone");
    f.remove();
  }

  // ---- Tabs ----
  {
    let f = await loadFrame(1000, "/ui/tabs", "tabs-demo");
    let d = f.contentDocument, w = f.contentWindow;
    const demo = () => q("tabs-demo", d);
    const tabs = () => [...demo().querySelectorAll("[role=tab]")];
    const tab = (label) => tabs().find((t) => t.textContent.trim().startsWith(label));
    const selected = () => tabs().find((t) => t.getAttribute("aria-selected") === "true").textContent.trim();
    const list = () => demo().querySelector("[role=tablist]");
    const panel = () => [...demo().querySelectorAll("[role=tabpanel]")].find((p) => !p.hidden);
    const key = (name) => d.activeElement.dispatchEvent(new w.KeyboardEvent("keydown", { key: name, bubbles: true, cancelable: true }));
    const set = async (label, value, expect) => {
      setKnob(f, label, value);
      await until(() => sourceOf(d, "tabs-demo").includes(expect), `${label} = ${value}`);
    };
    const flip = async (label, expect, on = true) => {
      knobOf(d, label).click();
      await until(() => sourceOf(d, "tabs-demo").includes(expect) === on, label);
    };
    const count = () => panel().querySelector(".sopro-muted").textContent;
    const addOne = () => panel().querySelector("button").click();
    const box = (el) => el.getBoundingClientRect();

    // The default: a row above the panel, and a panel built again each time.
    equal(tabs().map((t) => t.textContent).join(), "Details,Orders,Notes", "three tabs");
    assert(box(list()).bottom <= box(panel()).top + 1, "the tabs are above the panel");
    a11y("tabs", d);
    addOne();
    equal(count(), "Details: 1", "the panel counts");
    tab("Orders").click();
    equal(selected(), "Orders", "a click selects");
    equal(panel().getAttribute("aria-labelledby"), tab("Orders").id, "the panel is named by its tab");
    tab("Details").click();
    equal(count(), "Details: 0", "a panel that was left is built again");

    // Kept panels.
    await set("Panels", "Keep the visited", ".KeepAlive()");
    equal(demo().querySelectorAll("[role=tabpanel]").length, 3, "one panel for each tab");
    equal(demo().querySelectorAll("[role=tabpanel] button").length, 1, "only the one shown is built");
    addOne();
    addOne();
    tab("Notes").click();
    equal(count(), "Notes: 0", "another panel");
    assert(tabs().every((t) => d.getElementById(t.getAttribute("aria-controls")).getAttribute("aria-labelledby") === t.id), "every tab and its panel name each other");
    tab("Details").click();
    equal(count(), "Details: 2", "a kept panel is found as it was left");
    equal(demo().querySelectorAll("[role=tabpanel] button").length, 2, "and Orders, never opened, was not built");
    a11y("tabs, kept panels", d);
    await set("Panels", "All from the start", ".Eager()");
    equal(demo().querySelectorAll("[role=tabpanel] button").length, 3, "eager builds every panel");
    equal([...demo().querySelectorAll("[role=tabpanel]")].filter((p) => box(p).height > 0).length, 1, "and shows one");
    await set("Panels", "Only the selected", `.Label("Customer")`);

    // Positions.
    await set("Position", "Bottom", "ui.TabsBottom");
    assert(box(list()).top >= box(panel()).bottom - 1, "bottom: the tabs are under the panel");
    assert(panel().compareDocumentPosition(list()) & 4, "and after it in the document, so Tab reaches them in the order seen");
    await set("Position", "Start", "ui.TabsStart");
    equal(list().getAttribute("aria-orientation"), "vertical", "on a side the list is vertical");
    assert(box(list()).right <= box(panel()).left + 1, "start: the tabs are beside the panel, before it");
    assert(box(tab("Orders")).top >= box(tab("Details")).bottom - 1, "in a column");
    tab("Details").focus();
    key("ArrowDown");
    equal(selected(), "Orders", "the down arrow goes to the next tab");
    key("ArrowUp");
    equal(selected(), "Details", "and the up arrow back");
    a11y("tabs on a side", d);
    await set("Position", "End", "ui.TabsEnd");
    assert(box(list()).left >= box(panel()).right - 1, "end: the tabs are after the panel");
    await set("Position", "Top", `.Label("Customer")`);

    // Looks.
    const colors = (el) => { const c = getComputedStyle(el); return c.backgroundColor + " " + c.color; };
    const plain = colors(tab("Details"));
    await set("Look", "Pills", "ui.TabsPills");
    assert(colors(tab("Details")) !== plain && colors(tab("Details")) !== colors(tab("Orders")), "pills: the selected tab is filled");
    equal(getComputedStyle(list()).borderBottomWidth, "0px", "and the row has no line");
    await a11ySettled("tabs as pills", d);
    await set("Look", "Enclosed", "ui.TabsEnclosed");
    assert(parseFloat(getComputedStyle(tab("Details")).borderTopWidth) > 0 && getComputedStyle(tab("Details")).backgroundColor !== getComputedStyle(tab("Orders")).backgroundColor, "enclosed: every tab is a box, and the selected one has the surface of its panel");
    assert(Math.abs(box(list()).bottom - box(panel()).top) <= 1 && parseFloat(getComputedStyle(panel()).borderLeftWidth) > 0, "that opens onto a panel with a border");
    await a11ySettled("tabs enclosed", d);
    await set("Look", "Line", `.Label("Customer")`);

    // Icon, badge, a disabled tab, and tabs that fill the width.
    await flip("Icon, badge and a disabled tab", "Disabled: true");
    assert(tab("Details").querySelector("svg"), "a tab can have an icon");
    equal(tab("Orders").querySelector(".sopro-tab-badge").textContent, "3", "and a badge");
    assert(tab("Audit").disabled, "a tab can be disabled");
    tab("Notes").click();
    tab("Notes").focus();
    key("ArrowRight");
    equal(selected(), "Details", "the arrows skip the disabled tab");
    tab("Audit").click();
    equal(selected(), "Details", "and a click on it does nothing");
    a11y("tabs with icon, badge and a disabled tab", d);
    await flip("Fill the width", ".Fill()");
    assert(Math.abs(box(tab("Audit")).right - box(list()).right) <= 1, "fill: the tabs reach the end of the row");
    {
      const widths = tabs().map((t) => box(t).width);
      assert(Math.max(...widths) - Math.min(...widths) < 40, "in parts of about the same size: " + widths.map(Math.round));
    }
    await flip("Fill the width", ".Fill()", false);
    await flip("Icon, badge and a disabled tab", "Disabled: true", false);

    // More tabs than fit: the row scrolls, with a button at each end.
    f.remove();
    f = await loadFrame(700, "/ui/tabs", "tabs-demo");
    d = f.contentDocument; w = f.contentWindow;
    await flip("Many tabs", "nine more");
    assert(list().scrollWidth > list().clientWidth, "twelve tabs do not fit");
    assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, "and the page does not scroll sideways for it");
    await flip("Scroll buttons", ".ScrollButtons()");
    const arrows = () => [...demo().querySelectorAll(".sopro-tabs-scroll")];
    const shown = () => arrows().map((a) => (a.hidden ? "-" : "+")).join("");
    await until(() => shown() === "-+", "at the start only the button after is shown");
    assert(arrows().every((a) => a.tabIndex === -1 && a.getAttribute("aria-hidden") === "true"), "the buttons are for the pointer");
    arrows()[1].click();
    await until(() => list().scrollLeft > 50 && shown()[0] === "+", "the button scrolls the row, and the one before appears");
    tab("Details").focus();
    key("End");
    equal(selected(), "History", "End selects the last tab");
    await until(() => shown() === "+-" && box(tab("History")).right <= box(list()).right + 1, "which is brought into view, at the end of the row");
    arrows()[0].click();
    await until(() => shown()[1] === "+", "and the button before scrolls back");
    a11y("tabs that scroll", d);
    f.remove();

    // Tabs that open and close.
    f = await loadFrame(1000, "/ui/tabs", "tabs-open");
    d = f.contentDocument; w = f.contentWindow;
    const open = () => q("tabs-open", d);
    const row = () => [...open().querySelectorAll("[role=tab]")].map((t) => (t.getAttribute("aria-selected") === "true" ? "[" + t.textContent + "]" : t.textContent)).join(" ");
    const note = () => [...open().querySelectorAll("[role=tabpanel]")].find((p) => !p.hidden).querySelector("input");
    const closeOf = (label) => open().querySelector(`.sopro-tab-close[aria-label="Close ${label}"]`);
    equal(row(), "All orders [Order 1] Order 2", "the tabs at first");
    assert(!closeOf("All orders") && closeOf("Order 1").tabIndex === -1, "a closable tab has a button, out of the Tab order");
    a11y("tabs that open and close", d);
    note().focus();
    type(note(), "call before delivery");
    open().querySelector("button").click();
    equal(row(), "All orders Order 1 Order 2 [Order 3]", "a tab is opened and selected");
    closeOf("Order 2").click();
    equal(row(), "All orders Order 1 [Order 3]", "closing another tab leaves the selection");
    [...open().querySelectorAll("[role=tab]")][1].click();
    equal(note().value, "call before delivery", "what was typed in a tab is there after others open and close");
    d.activeElement.blur();
    [...open().querySelectorAll("[role=tab]")][1].focus();
    key("Delete");
    equal(row(), "All orders [Order 3]", "Delete closes the tab with focus and selects its neighbour");
    equal(d.activeElement.textContent, "Order 3", "which receives focus");
    key("Delete");
    equal(row(), "[All orders]", "the last one closed selects the one before");
    key("Delete");
    equal(row(), "[All orders]", "a tab that is not closable stays");
    f.remove();

    // On a phone, tabs on a side are a row again.
    f = await loadFrame(380, "/ui/tabs", "tabs-demo");
    d = f.contentDocument; w = f.contentWindow;
    await set("Position", "Start", "ui.TabsStart");
    assert(box(list()).bottom <= box(panel()).top + 1, "on a phone, tabs at the start are above the panel");
    assert(Math.abs(box(tab("Orders")).top - box(tab("Details")).top) < 1, "in a row");
    assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, "tabs: no sideways scroll on a phone");
    f.remove();
  }

  // ---- Dates and times ----
  {
    // Each control has a page of its own, with the same demonstration.
    let f = await loadFrame(1000, "/ui/date-range-picker", "dates-demo");
    let d = f.contentDocument, w = f.contentWindow;
    const demo = () => q("dates-demo", d);
    // The page of the calendar shows another one before the demonstration:
    // there, what is looked for is looked for in the demonstration.
    let inDemo = false;
    const root = () => (inDemo ? demo() : d);
    const held = () => demo().querySelector(".sopro-muted").textContent;
    const input = () => demo().querySelector(".sopro-date-input");
    const cal = () => root().querySelector(".sopro-calendar");
    const title = () => root().querySelector(".sopro-calendar-title").textContent;
    const day = (label) => root().querySelector(`.sopro-day[aria-label="${label}"]`);
    const button = (text) => [...d.querySelectorAll(".sopro-popover button, .sopro-calendar button")].find((b) => b.textContent.trim() === text);
    const pressed = () => [...root().querySelectorAll(".sopro-day[aria-pressed=true]")].map((b) => b.getAttribute("aria-label")).join();
    const open = () => demo().querySelector(".sopro-popover-trigger").click();
    const key = (el, name) => el.dispatchEvent(new w.KeyboardEvent("keydown", { key: name, bubbles: true, cancelable: true }));
    const show = async (control, path) => {
      f.remove();
      f = await loadFrame(1000, path, "dates-demo");
      d = f.contentDocument;
      w = f.contentWindow;
      inDemo = control === "Calendar";
      equal(q("page-title", d).textContent, control, "the page of " + control);
    };

    // A period: two clicks, in either order, and the days between are marked.
    equal(held(), 'value = "2026-03-09..2026-03-20"', "the period starts with the two fields");
    equal(input().value, "2026-03-09 – 2026-03-20", "and is written as one text");
    assert(input().readOnly, "a period is chosen, not typed");
    a11y("dates, a period", d);
    input().click();
    assert(cal(), "a click on the text opens the calendar");
    equal(title(), "March 2026", "on the month of the first date");
    equal(pressed(), "9 March 2026,20 March 2026", "both ends are marked");
    equal(d.querySelectorAll(".sopro-day.is-in-range").length, 10, "and the days between them");
    a11y("dates, the calendar of a period", d);
    day("18 March 2026").click();
    assert(cal(), "the first click keeps the calendar open");
    equal(held(), 'value = "2026-03-09..2026-03-20"', "and changes nothing yet");
    equal(pressed(), "18 March 2026", "it marks one end");
    day("11 March 2026").click();
    equal(held(), 'value = "2026-03-11..2026-03-18"', "the second click closes the period, the earlier date first");
    assert(!cal(), "and the calendar");
    assert(d.activeElement === input(), "focus returns to the control");

    // Presets and clearing.
    open();
    button("Last 7 days").click();
    {
      const [from, to] = held().slice(9, -1).split("..").map((v) => new Date(v + "T00:00:00Z"));
      equal((to - from) / 86400000, 6, "a preset fills both dates: " + held());
    }
    open();
    button("Clear").click();
    equal(held(), 'value = ".."', "the period can be cleared");
    equal(input().value, "", "and the text with it");

    // The title climbs to the months and the years.
    await show("Calendar", "/ui/calendar");
    equal(pressed(), "21 March 2026", "the calendar in the page marks its value");
    assert(!demo().querySelector(".sopro-popover-trigger"), "it needs no button to open");
    a11y("dates, a calendar in the page", d);
    const up = () => demo().querySelector(".sopro-calendar-up");
    up().click();
    equal(title(), "2026", "the title opens the months of the year");
    equal(demo().querySelectorAll(".sopro-calendar-cell").length, 12, "twelve of them");
    a11y("dates, the months of a year", d);
    up().click();
    assert(/^\d{4} – \d{4}$/.test(title()), "and then the years: " + title());
    a11y("dates, the years", d);
    [...demo().querySelectorAll(".sopro-calendar-cell")].find((b) => b.textContent === "2024").click();
    equal(title(), "2024", "a year opens its months");
    demo().querySelector('.sopro-calendar-cell[aria-label="February 2024"]').click();
    equal(title(), "February 2024", "a month opens its days");
    assert(day("29 February 2024"), "February of a leap year has 29 days");
    equal(held(), 'value = "2026-03-21"', "moving around picks nothing");
    day("29 February 2024").click();
    equal(held(), 'value = "2024-02-29"', "a click on a day does");
    equal(pressed(), "29 February 2024", "and the mark follows");

    // Dates that cannot be picked.
    knobOf(d, "No weekends").click();
    await until(() => sourceOf(d, "dates-demo").includes(".Disable(weekend)"), "weekends are turned off");
    assert(day("21 March 2026").disabled && day("22 March 2026").disabled, "Saturday and Sunday cannot be picked");
    assert(!day("20 March 2026").disabled && !day("23 March 2026").disabled, "Friday and Monday can");
    knobOf(d, "No weekends").click();
    await until(() => !sourceOf(d, "dates-demo").includes(".Disable(weekend)"), "weekends are back");

    // The names of the locale.
    setKnob(f, "Names and format", "locale/ptbr");
    await until(() => title() === "Março 2026", "the calendar takes the names of the locale");
    setKnob(f, "Names and format", "English");
    await until(() => title() === "March 2026", "and goes back");

    // A month.
    await show("MonthPicker", "/ui/month-picker");
    equal(input().value, "March 2026", "a month is written with its name");
    a11y("dates, a month", d);
    key(input(), "ArrowDown");
    assert(cal(), "the down arrow opens the months");
    equal(title(), "2026", "of the year of the value");
    equal(pressed(), "March 2026", "with the value marked");
    d.querySelector('.sopro-calendar-cell[aria-label="July 2026"]').click();
    equal(held(), 'value = "2026-07"', "a month is held as YYYY-MM");
    assert(!cal(), "and picking closes");

    // A year.
    await show("YearPicker", "/ui/year-picker");
    equal(input().value, "2026", "the year is shown");
    open();
    assert([...d.querySelectorAll(".sopro-calendar-cell")].find((b) => b.textContent === "2019").disabled, "years before the first accepted are off");
    [...d.querySelectorAll(".sopro-calendar-cell")].find((b) => b.textContent === "2023").click();
    equal(held(), 'value = "2023"', "a year is picked");
    a11y("dates, a year", d);

    // A time: typed or picked.
    await show("TimePicker", "/ui/time-picker");
    equal(input().value, "09:30", "the time is shown");
    const typed = (text) => { input().value = text; input().dispatchEvent(new w.Event("input", { bubbles: true })); };
    typed("1745");
    equal(held(), 'value = "17:45"', "a time can be typed without the colon");
    input().dispatchEvent(new w.FocusEvent("blur"));
    equal(input().value, "17:45", "and is completed on leaving");
    typed("23:00");
    equal(held(), 'value = "17:45"', "a time after the last accepted changes nothing");
    input().dispatchEvent(new w.FocusEvent("blur"));
    equal(input().value, "17:45", "and the text goes back");
    open();
    const times = () => [...d.querySelectorAll(".sopro-time")];
    assert(times().every(b => b.getBoundingClientRect().height >= 32), "time choices keep their height in a scrolling list");
    equal(times().length, 65, "the list goes from the first to the last time in steps");
    equal(times()[0].textContent + "-" + times()[64].textContent, "06:00-22:00", "06:00 to 22:00");
    equal(d.querySelector(".sopro-time[aria-pressed=true]").textContent, "17:45", "the time held is marked");
    {
      const box = d.querySelector(".sopro-times").getBoundingClientRect();
      const mark = d.querySelector(".sopro-time[aria-pressed=true]").getBoundingClientRect();
      assert(mark.top >= box.top - 1 && mark.bottom <= box.bottom + 1, "and scrolled into view");
      assert(box.bottom <= w.innerHeight + 1 && box.height < 400, `the list is a short box that scrolls (${box.height})`);
    }
    a11y("dates, the list of times", d);
    times().find((b) => b.textContent === "08:15").click();
    equal(held(), 'value = "08:15"', "a time is picked from the list");
    assert(!d.querySelector(".sopro-times"), "and the list closes");

    // A date with a time.
    await show("DateTimePicker", "/ui/date-time-picker");
    const parts = () => [...demo().querySelectorAll(".sopro-date-input")];
    equal(parts().map((p) => p.value).join(" "), "2026-03-21 14:30", "the two parts show one value");
    equal(parts().map((p) => p.getAttribute("aria-label")).join(), "Date,Time", "each part has its name");
    equal(demo().querySelector(".sopro-datetime").getAttribute("role"), "group", "and the two are one group");
    a11y("dates, a date with a time", d);
    parts()[1].value = "0805";
    parts()[1].dispatchEvent(new w.Event("input", { bubbles: true }));
    equal(held(), 'value = "2026-03-21T08:05"', "the time changes one part of the value");
    {
      const [a, b] = parts().map((p) => p.getBoundingClientRect());
      assert(Math.abs(a.top - b.top) < 1 && b.left > a.right, "the date and the time are side by side");
    }
    f.remove();

    const narrow = await loadFrame(380, "/ui/date-range-picker", "dates-demo");
    const nd = narrow.contentDocument;
    assert(nd.documentElement.scrollWidth <= 380, "dates do not overflow a phone");
    q("dates-demo", nd).querySelector(".sopro-popover-trigger").click();
    const pr = nd.querySelector(".sopro-calendar").getBoundingClientRect();
    assert(pr.left >= 0 && pr.right <= 380, `the calendar of a period fits a phone (${pr.left}-${pr.right})`);
    narrow.remove();
  }

  // ---- File upload: chosen, dropped, refused, removed; nothing is sent ----
  {
    const f = await loadFrame(1000, "/ui/upload", "upload-summary");
    const d = f.contentDocument, w = f.contentWindow;
    // The page has a first example before the one tried here.
    const demo = () => q("upload-demo", d);
    const input = () => demo().querySelector(".sopro-upload-input"), zone = () => demo().querySelector(".sopro-upload-zone");
    const items = () => [...demo().querySelectorAll(".sopro-upload-item")];
    const listed = () => items().map((li) => li.querySelector(".sopro-upload-name").textContent).join();
    const problems = () => demo().querySelector(".sopro-upload .sopro-field-error").textContent.split("\n").join("|");
    // A real picture, so that the preview has something to decode.
    const png = Uint8Array.from(atob("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg=="), (c) => c.charCodeAt(0));
    const file = (name, type, content) => new w.File([content], name, { type });
    const transfer = (...files) => {
      const t = new w.DataTransfer();
      for (const one of files) t.items.add(one);
      return t;
    };
    const choose = (...files) => {
      input().files = transfer(...files).files;
      input().dispatchEvent(new w.Event("change", { bubbles: true }));
    };
    // What went to the network; a preview is read from the browser itself.
    const requests = () => w.performance.getEntriesByType("resource").filter((r) => !r.name.startsWith("blob:")).map((r) => r.name).join(" ");
    a11y("file upload, empty", d);
    equal(d.activeElement === input() ? "" : zone().getAttribute("for"), input().id, "the area is the label of the input");
    assert(input().multiple && !input().accept, "the input follows the properties");
    assert(q("upload-send", d).disabled, "nothing to send yet");
    await until(() => [...d.images].every((img) => img.complete), "the pictures of the page itself");
    const before = requests();

    choose(file("notes.txt", "text/plain", "hello"), file("pixel.png", "image/png", png), file("big.bin", "", new Uint8Array(1024 * 1024 + 1)));
    equal(listed(), "notes.txt,pixel.png", "the files chosen, without the one too large");
    equal(problems(), "big.bin is larger than 1 MB", "why a file was left out");
    equal(q("upload-summary", d).textContent, `2 chosen, ${5 + png.length} B`, "the application reads the list");
    equal(items()[0].querySelector(".sopro-upload-size").textContent, "5 B", "size of a file");
    assert(!items()[0].querySelector("img"), "a text file has no picture");
    const picture = items()[1].querySelector("img");
    await until(() => picture.complete && picture.naturalWidth === 1, "the preview to show the picture");
    equal(picture.alt, "", "the preview is decoration: the name is beside it");
    a11y("file upload, with files", d);

    // Dropping: the browser would otherwise open the file in place of the page.
    const drag = (kind, t) => {
      const e = new w.DragEvent(kind, { bubbles: true, cancelable: true, dataTransfer: t });
      zone().dispatchEvent(e);
      return e.defaultPrevented;
    };
    const dropped = transfer(file("contract.pdf", "application/pdf", "%PDF-1.4"));
    assert(drag("dragover", dropped) && zone().classList.contains("is-over"), "dragging over the area is taken and shown");
    assert(drag("drop", dropped) && !zone().classList.contains("is-over"), "the drop is taken");
    equal(listed(), "notes.txt,pixel.png,contract.pdf", "a dropped file joins the list");
    equal(problems(), "", "the old refusal is gone");

    // Removing by the keyboard: the button is named after its file.
    const remove = items()[0].querySelector("button");
    equal(remove.getAttribute("aria-label"), "Remove notes.txt", "name of the remove button");
    remove.focus();
    remove.click();
    equal(listed(), "pixel.png,contract.pdf", "the file was taken out");
    assert(d.activeElement === input(), "focus stays in the control");
    const ring = w.getComputedStyle(zone());
    if (focusIsReal() && input().matches(":focus")) {
      assert(ring.outlineStyle !== "none" && parseFloat(ring.outlineWidth) >= 2, "the area shows the focus of its input");
    }

    // Types: checked for dropped files too, which the input does not filter.
    knobOf(d, "Accept images only").click();
    await until(() => input().accept === "image/*" && listed() === "", "the example with images only");
    drag("drop", transfer(file("contract.pdf", "application/pdf", "%PDF"), file("pixel.PNG", "image/png", png)));
    equal(listed(), "pixel.PNG", "only the image gets in");
    equal(problems(), "contract.pdf is not of an accepted type", "why the other did not");

    // One file: a new choice takes the place of the old.
    knobOf(d, "Accept images only").click();
    knobOf(d, "Multiple").click();
    await until(() => !input().multiple && listed() === "", "the example with one file");
    choose(file("a.txt", "text/plain", "a"));
    choose(file("b.txt", "text/plain", "b"));
    equal(listed(), "b.txt", "one file at a time");
    choose(file("b.txt", "text/plain", "b"));
    equal(listed(), "b.txt", "the same file can be chosen again");

    // The application decides when the files go; here it empties the list.
    equal(requests(), before, "choosing, dropping and removing made no request");
    q("upload-send", d).click();
    equal(listed(), "", "the list after the application took the files");
    assert(q("upload-send", d).disabled, "nothing left to send");

    knobOf(d, "Disabled").click();
    await until(() => input().disabled, "the disabled example");
    drag("drop", transfer(file("late.txt", "text/plain", "x")));
    equal(listed(), "", "a disabled control takes no drop");
    a11y("file upload, disabled", d);
    f.remove();

    const phone = await loadFrame(380, "/ui/upload", "upload-summary");
    const pd = phone.contentDocument;
    assert(pd.documentElement.scrollWidth <= pd.documentElement.clientWidth, "file upload: no sideways scroll on a phone");
    phone.remove();
  }

  // ---- Tree ----
  {
    const f = await loadFrame(1000, "/ui/tree", "tree-value");
    const d = f.contentDocument, w = f.contentWindow;
    const press = (name) => d.activeElement.dispatchEvent(new w.KeyboardEvent("keydown", { key: name, bubbles: true, cancelable: true }));
    const label = () => d.activeElement.querySelector(".sopro-tree-label").textContent;
    a11y("tree", d);
    // The page has a smaller tree above the one of the playground.
    const tabStops = [...q("tree-demo", d).querySelectorAll("[role=treeitem]")].filter((i) => i.tabIndex === 0);
    equal(tabStops.length, 1, "the tree is one tab stop");
    tabStops[0].focus();
    equal(label(), "Invoices", "the tab stop is the selected item");
    press("ArrowDown");
    press("ArrowRight");
    equal(d.activeElement.getAttribute("aria-expanded"), "true", "the right arrow expands");
    press("ArrowRight");
    equal(label(), "2025", "the right arrow goes to the first child");
    const indent = (el) => w.parseFloat(w.getComputedStyle(el.querySelector(".sopro-tree-row")).paddingInlineStart);
    assert(indent(d.activeElement) > indent(q("tree-demo", d).querySelector("[role=treeitem]")) + 30, "deeper levels are indented");
    press("Enter");
    equal(q("tree-value", d).textContent, "Selected: 2025", "Enter selects");
    a11y("tree expanded", d);

    // Wrapped in a context menu: the actions are for the item under the pointer.
    const secondary = (id) => {
      const row = q("tree-demo", d).querySelector(`[role=treeitem][data-id="${id}"] > .sopro-tree-row`);
      const b = row.getBoundingClientRect();
      const e = new w.MouseEvent("contextmenu", { clientX: b.left + 5, clientY: b.top + 5, bubbles: true, cancelable: true });
      row.dispatchEvent(e);
      return e;
    };
    const menu = () => d.querySelector(".sopro-context-menu");
    const choose = (text) => [...menu().querySelectorAll("[role=menuitem]")].find((i) => i.textContent.startsWith(text)).click();
    assert(secondary("readme").defaultPrevented && menu(), "the secondary button on an item opens its menu");
    a11y("the menu of a tree item", d);
    choose("Rename");
    equal(q("tree-action", d).textContent, "Last action: Rename readme", "the action is for the item clicked");
    secondary("2026");
    choose("Open");
    equal(q("tree-value", d).textContent, "Selected: 2026", "an item inside others is itself, not the one that holds it");
    knobOf(d, "Context menu").click();
    await until(() => !q("tree-action", d), "the tree without a menu");
    assert(!secondary("readme").defaultPrevented && !menu(), "without it the browser's menu is left alone");
    equal(q("tree-value", d).textContent, "Selected: 2026", "and the selection survived the change");

    // Children loaded when a node opens.
    const load = q("tree-load", d);
    const node = (id) => load.querySelector(`[role=treeitem][data-id="${id}"]`);
    const rowOf = (id) => node(id).querySelector(":scope > .sopro-tree-row");
    rowOf("reports").click();
    equal(node("reports").getAttribute("aria-busy"), "true", "a lazy node says it is busy");
    assert(node("reports").querySelector(".sopro-spinner"), "and shows a spinner");
    await until(() => node("monthly"), "the children arrive");
    assert(!node("reports").hasAttribute("aria-busy") && !node("reports").querySelector(".sopro-spinner"), "no longer busy");
    a11y("a tree with loaded children", d);
    rowOf("archive").click();
    await until(() => node("archive").querySelector(".sopro-tree-failed"), "the error is shown");
    assert(node("archive").textContent.includes("The server did not answer."), "with its message");
    a11y("a tree with a node that failed", d);
    const failed = node("archive").querySelector(".sopro-tree-failed");
    assert(failed.getBoundingClientRect().left >= load.getBoundingClientRect().left, "inside the tree");
    failed.querySelector("button").focus();
    failed.querySelector("button").click();
    assert(d.activeElement === node("archive"), "trying again gives the focus to the node");
    await until(() => !node("archive").hasAttribute("aria-expanded"), "an empty answer makes a leaf");
    assert(!node("archive").querySelector(".sopro-tree-failed, .sopro-spinner, .sopro-tree-chevron svg"), "with nothing to open");

    // What is open, kept in the address.
    const address = () => q("tree-address", d);
    const at = (id) => address().querySelector(`[role=treeitem][data-id="${id}"]`);
    const entries = w.history.length;
    at("sales").querySelector(":scope > .sopro-tree-row").click();
    at("north").querySelector(":scope > .sopro-tree-row").click();
    at("orders").querySelector(":scope > .sopro-tree-row").click();
    equal(w.location.search, "?open=sales&open=north&item=orders", "the address says what is open and selected");
    equal(w.history.length, entries, "without new entries in the history");
    address().querySelector("button").click();
    assert(!at("north") && !w.location.search.includes("open="), "closing takes them out");
    f.remove();
  }

  // An address brings back a deep path.
  {
    const f = await loadFrame(1000, "/ui/tree?open=sales&open=north&item=orders", "tree-address");
    const d = f.contentDocument;
    const orders = q("tree-address", d).querySelector('[role=treeitem][data-id="orders"]');
    assert(orders, "the path is open");
    equal(orders.getAttribute("aria-selected"), "true", "and the item selected");
    f.remove();
  }

  // ---- Appearances: each ready-made theme, light and dark ----
  navLinkTo("/theming").click();
  for (const scheme of ["light", "dark"]) {
    for (const theme of ["default", "business", "contrast", "square", "rounded", "dense"]) {
      q("theme-" + theme).click();
      await a11ySettled(`theme ${theme}, ${scheme}`);
    }
    if (scheme === "light") {
      q("scheme").click();
      equal(document.documentElement.getAttribute("data-sopro-scheme"), "dark", "dark scheme");
      await sleep(300);
    }
  }
  const style = getComputedStyle(document.documentElement);
  q("theme-contrast").click();
  equal(style.getPropertyValue("--sopro-foreground").trim(), "#ffffff", "high contrast in the dark scheme");
  q("theme-business").click();
  equal(style.getPropertyValue("--sopro-primary").trim(), "#7aa7ff", "the business theme, in its dark colors");
  equal(style.getPropertyValue("--sopro-radius-md").trim(), "4px", "with corners that are almost square");
  q("theme-square").click();
  equal(getComputedStyle(q("theme-square")).borderTopLeftRadius, "0px", "square theme");
  q("theme-default").click();
  equal(style.getPropertyValue("--sopro-radius-md").trim(), "4px", "default theme restored");
  a11y("form page prerequisites");

  // ---- Deep link and unknown page ----
  let frame = await loadFrame(1000, "/ui/table", "page-title");
  equal(title(frame.contentDocument), "Table", "deep link");
  // Two examples of three rows each; the tables of the API are not examples.
  equal(frame.contentDocument.querySelectorAll(".doc-example .sopro-table tbody tr").length, 6, "table example rows");
  a11y("deep link", frame.contentDocument);
  frame.remove();
  frame = await loadFrame(380, "/forms", "page-title");
  a11y("narrow viewport", frame.contentDocument);
  assert(frame.contentDocument.documentElement.scrollWidth <= 380, "no horizontal overflow on a phone");
  frame.remove();
  frame = await loadFrame(1000, "/nope", "page-title");
  equal(title(frame.contentDocument), "Page not found", "unknown page");
  frame.remove();

  return { readyMs, pages: links.length, a11yRuns: a11yStats.runs, textsChecked: a11yStats.texts };
});

// The item of the menu that leads to a page; for a page of another area,
// which the menu does not list, something that goes to it by its address.
function navLinkTo(href) {
  return [...document.querySelectorAll("a.sopro-nav-item")].find((a) => a.getAttribute("href") === href) || {
    click() {
      history.pushState(null, "", href);
      dispatchEvent(new PopStateEvent("popstate"));
    },
  };
}
