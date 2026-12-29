// The frame of an administrative application, and the rows, the log and the
// lists that depend on a pointer, a scroll and a width.
scenario(async () => {
  localStorage.removeItem("shell-menu");
  const readyMs = await ready("grid");
  const near = (a, b, by = 1) => Math.abs(a - b) <= by;
  const wide = await loadFrame(1100, "/", "grid");
  await frameOf(wide.contentWindow, near);
  await dataOf(wide.contentWindow, near);
  wide.remove();

  // ---- Remembered ----
  const again = await loadFrame(1100, "/", "grid");
  assert(!q("side", again.contentDocument).classList.contains("is-collapsed"), "the sidebar opens as it was left");
  again.remove();
  localStorage.removeItem("shell-menu");

  const phone = await loadFrame(360, "/", "grid");
  await phoneOf(phone.contentWindow, near);
  phone.remove();
  return { readyMs };
});

const rect = (el) => el.getBoundingClientRect();
const mouse = (w, el, type, init = {}) => el.dispatchEvent(new w.MouseEvent(type, { bubbles: true, cancelable: true, ...init }));

async function frameOf(w, near) {
  const d = w.document, css = (el, name) => w.getComputedStyle(el).getPropertyValue(name);
  a11y("the frame, wide", d);
  const side = q("side", d), main = d.querySelector("main");
  const label = (i) => side.querySelectorAll(".sopro-nav-label")[i];
  assert(side.classList.contains("is-collapsed"), "starts collapsed");
  equal(css(side, "background-color"), "rgb(11, 37, 69)", "in the color of the brand");
  assert(!visible(d.querySelector(".sopro-bottom-nav")), "no bottom bar on a wide window");

  // ---- Shown whole under the pointer, over the page ----
  const rail = rect(side).width, at = rect(main).left;
  const inside = (type) => side.dispatchEvent(new w.MouseEvent(type));
  inside("mouseenter");
  await until(() => rect(side).width > rail + 100 && visible(label(0)), "whole under the pointer");
  assert(near(rect(main).left, at), "the page does not move: " + at + " and " + rect(main).left);
  const on = d.elementFromPoint(rect(side).right - 6, rect(side).top + 200);
  assert(side.contains(on), "and it is over the page: " + describe(on));
  const long = [...side.querySelectorAll(".sopro-nav-label")].find((l) => /receivable/.test(l.textContent));
  assert(rect(long).height > 1.8 * parseFloat(css(long, "line-height")), "a long name takes two lines: " + rect(long).height);
  a11y("the sidebar whole under the pointer", d);
  inside("mouseleave");
  await until(() => near(rect(side).width, rail), "narrow again");
  side.querySelector("a").focus();
  await until(() => rect(side).width > rail + 100, "whole with the focus in it");
  side.querySelectorAll("a")[1].focus();
  await sleep(60);
  assert(side.classList.contains("is-peeking"), "the focus goes on in it");
  q("toggle", d).focus();
  await until(() => near(rect(side).width, rail), "narrow when the focus leaves");
  q("toggle", d).click();
  await until(() => rect(main).left > at + 100, "opened by its button, the page makes room");
  equal(w.localStorage.getItem("shell-menu") !== null, true, "and it is remembered");

  // ---- Waiting for the server ----
  const bar = q("bar", d), line = bar.querySelector(".sopro-appbar-busy");
  assert(!visible(line), "nothing to wait for");
  const tall = rect(bar).height;
  q("wait", d).click();
  equal(css(line, "opacity"), "0", "not at once");
  await until(() => css(line, "opacity") === "1", "a line when the wait is long");
  assert(near(rect(line).bottom, rect(bar).bottom, 2) && near(rect(line).width, rect(bar).width, 2), "along the edge of the bar");
  equal(rect(bar).height, tall, "which does not grow");
  q("wait", d).click();
  assert(!visible(line), "gone with it");

  // ---- A theme for each scheme ----
  const primary = () => css(d.documentElement, "--sopro-primary").trim();
  equal(primary(), "#0b5cad", "the theme of the light");

  // ---- The content is stacked ----
  const parts = [...main.children].slice(0, 6).map(rect); // the paragraphs after them have a margin
  for (let i = 1; i < parts.length; i++) assert(near(parts[i].top - parts[i - 1].bottom, 12), "12px between the parts: " + (parts[i].top - parts[i - 1].bottom));
}

async function dataOf(w, near) {
  const d = w.document, said = () => q("said", d).textContent;
  const grid = q("grid", d), rows = () => [...grid.querySelectorAll("tbody.sopro-datagrid-row")];
  const line = (i) => rows()[i].querySelector("tr");

  // ---- Rows ----
  const bar = grid.querySelector(".sopro-selection-bar, [class*=selection]");
  const before = rect(grid).height;
  line(1).querySelectorAll("td")[1].click();
  equal(said(), "opened Brisa", "a row is pressed");
  equal(line(1).getAttribute("aria-current"), "true", "and is the current one");
  equal(rows().filter((r) => r.classList.contains("is-current")).length, 1, "the only one");
  line(2).querySelector("button").click();
  equal(said(), "paid Cais", "a button of the row is not the row");
  equal(line(1).getAttribute("aria-current"), "true", "which stays");
  assert(rows()[2].classList.contains("is-late"), "a class of its own");
  line(0).focus();
  line(0).dispatchEvent(new w.KeyboardEvent("keydown", { key: "Enter", bubbles: true, cancelable: true }));
  equal(said(), "opened Aurora", "with the keyboard");
  line(2).querySelector("input").click();
  equal(said(), "opened Aurora", "a checkbox is not the row either");
  await until(() => /1 selected/.test(grid.textContent), "the line of the selection");
  equal(rect(grid).height, before, "which was there: the rows do not move");
  line(2).querySelector("input").click();
  await until(() => !/1 selected/.test(grid.textContent), "none again");

  // A selection of text ends with a click that is not one.
  const word = line(1).querySelectorAll("td")[1], range = d.createRange();
  range.selectNodeContents(word);
  w.getSelection().removeAllRanges();
  w.getSelection().addRange(range);
  word.click();
  equal(said(), "opened Aurora", "a click that ends a selection of text");
  w.getSelection().removeAllRanges();

  // ---- The menu of a row ----
  const b = rect(line(2));
  mouse(w, line(2).querySelectorAll("td")[1], "contextmenu", { clientX: b.left + 90, clientY: b.top + 10 });
  const item = await until(() => [...d.querySelectorAll("[role=menuitem]")].find((m) => visible(m) && /Copy/.test(m.textContent)), "a menu at the row");
  a11y("the menu of a row", d);
  item.click();
  equal(said(), "copied Cais", "about that row");

  // ---- A log that is read whole ----
  const box = [...q("log", d).querySelectorAll("*")].find((e) => e.scrollHeight > e.clientHeight + 200 && /auto|scroll/.test(w.getComputedStyle(e).overflowY));
  assert(box, "the log scrolls");
  box.scrollTop = 300;
  await until(() => /line 15/.test(box.textContent), "in the middle");
  await sleep(60);
  const top = box.scrollTop, tall = box.scrollHeight;
  q("replace", d).click();
  await until(() => box.scrollHeight > tall, "one more line at the end");
  equal(box.scrollTop, top, "who reads the middle stays there");

  // ---- A list from the server, page by page ----
  const field = q("account", d).matches("input") ? q("account", d) : q("account", d).querySelector("input");
  field.focus();
  field.click();
  const list = await until(() => d.getElementById(field.getAttribute("aria-controls")), "the list");
  const count = () => list.querySelectorAll("[role=option]").length;
  await until(() => count() === 20, "the first page");
  await sleep(100);
  equal(q("asked", d).textContent, "1", "and only that one is asked for");
  list.scrollTop = list.scrollHeight;
  await until(() => count() === 40, "the second at the end");
  assert(list.scrollTop > 0, "the list stays where it was");
  list.scrollTop = list.scrollHeight;
  await until(() => count() === 60, "the last");
  list.scrollTop = list.scrollHeight;
  await sleep(100);
  equal(q("asked", d).textContent, "3", "and no more after it");
  field.dispatchEvent(new w.KeyboardEvent("keydown", { key: "Escape", bubbles: true, cancelable: true }));

  // ---- A chart with room ----
  const drawn = q("chart", d).querySelector("svg"), path = [...drawn.querySelectorAll("path, polyline")].find((p) => w.getComputedStyle(p).stroke === "rgb(200, 0, 0)");
  assert(path, "a line in its own color");
  assert(rect(path).width < rect(drawn).width / 4, "three points of thirty: " + rect(path).width + " of " + rect(drawn).width);
  assert(rect(path).top > rect(drawn).top + rect(drawn).height / 3, "far from the top, which is ten");

  // ---- The palette ----
  q("search", d).click();
  const palette = await until(() => d.querySelector("dialog.sopro-palette[open]"), "the palette");
  equal(palette.querySelector("input").placeholder, "A customer or an order", "the hint");
  equal([...palette.querySelectorAll(".sopro-palette-group-title")].map((t) => t.textContent).join(), "Customers,Orders", "each group once");
  const foot = palette.querySelector(".sopro-palette-foot");
  assert(near(rect(foot).bottom, rect(palette).bottom, 2) && rect(foot).height > 24, "the footer at the bottom");
  await a11ySettled("the palette", d);
  palette.querySelector("input").dispatchEvent(new w.KeyboardEvent("keydown", { key: "Escape", bubbles: true, cancelable: true }));
}

async function phoneOf(w, near) {
  const d = w.document, nav = d.querySelector(".sopro-bottom-nav"), side = q("side", d);
  a11y("the frame of a phone", d);
  assert(visible(nav), "the bar of a phone");
  assert(near(rect(nav).bottom, w.innerHeight) && near(rect(nav).width, d.documentElement.clientWidth), "at the bottom, of the whole width");
  const items = [...nav.querySelectorAll(".sopro-nav-item")];
  equal(items.length, 3, "three items");
  assert(items.every((i) => rect(i).height >= 44 && rect(i).width >= 44), "tall enough for a finger");
  assert(items.every((i) => { const l = i.querySelector(".sopro-nav-label"), c = i.querySelector(".sopro-icon"); return rect(c).bottom <= rect(l).top + 1; }), "the icon over the name");
  equal(items[0].getAttribute("aria-current"), "page", "where the user is");
  items[1].click();
  equal(q("path", d).textContent, "/cash", "goes there");
  equal(items[1].getAttribute("aria-current"), "page", "and says so");
  w.scrollTo(0, d.documentElement.scrollHeight);
  await until(() => rect(q("asked", d)).bottom <= rect(nav).top + 1, "the end of the page is not under the bar");
  assert(!visible(side), "the drawer is closed");
  items[2].click();
  await until(() => visible(side) && rect(side).left >= 0, "and opens from the bar");
  await sleep(350);
  const over = d.elementFromPoint(rect(side).left + 40, w.innerHeight - 20);
  assert(side.contains(over), "over the bar: " + describe(over));
  assert(d.documentElement.scrollWidth <= d.documentElement.clientWidth, "nothing is wider than the page");
}
