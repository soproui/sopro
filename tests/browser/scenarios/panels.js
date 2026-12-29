// What stays in reach, what does not move and what is not covered: forms in
// dialogs, lists over their buttons, a drawer beside the page, cards.
scenario(async () => {
  const readyMs = await ready("grid");
  const wide = await loadFrame(1200, "/", "grid");
  await wideOf(wide.contentWindow);
  wide.remove();
  const phone = await loadFrame(420, "/", "grid");
  await narrowOf(phone.contentWindow);
  phone.remove();
  return { readyMs };
});

const rect = (el) => el.getBoundingClientRect();
const near = (a, b, by = 1) => Math.abs(a - b) <= by;
const press = (w, el, key) => el.dispatchEvent(new w.KeyboardEvent("keydown", { key, bubbles: true, cancelable: true }));
const apart = (a, b) => a.bottom <= b.top || b.bottom <= a.top || a.right <= b.left || b.right <= a.left;
const inputOf = (el) => (el.matches("input") ? el : el.querySelector("input"));

function write(w, el, text) {
  el.value = text;
  el.dispatchEvent(new w.Event("input", { bubbles: true }));
}

async function wideOf(w) {
  const d = w.document, css = (el, name) => w.getComputedStyle(el).getPropertyValue(name).trim();
  a11y("the panels", d);

  // ---- A button of each variant ----
  // Each has its own look, none that of a button without a variant; the
  // audit above read their texts over them.
  for (const where of ["light", "dark"]) {
    const looks = [...q("variants-" + where, d).querySelectorAll("button")].map((b) => {
      const s = w.getComputedStyle(b);
      return [s.backgroundColor, s.color, s.borderTopColor].join(" ");
    });
    equal(new Set(looks).size, 11, `eleven looks, ${where}: ${looks.join(" | ")}`);
    equal(new Set(looks.filter((_, i) => i % 2 === 1).map((l) => l.split(") ")[0])).size, 5, `five fills, ${where}`);
  }

  // ---- Themes ----
  equal(css(q("dark", d), "--sopro-primary"), "#5aa9f5", "a part that is dark has the dark theme");
  equal(css(d.documentElement, "--sopro-primary"), "#0b5cad", "the page has the light one");
  equal(css(d.documentElement, "--sopro-warning-subtle"), "#fff8c5", "a color the page already had moves no shade");

  // ---- A filter in a column ----
  const box = q("filter", d).closest(".sopro-filter-box");
  assert(rect(box).height < 60, "as tall as its text: " + rect(box).height);

  // ---- The rows stay under the pointer ----
  const grid = q("grid", d), line = (i) => grid.querySelectorAll("tbody.sopro-datagrid-row")[i];
  const top = rect(line(1)).top;
  assert(/0 selected/.test(w.getComputedStyle(grid.querySelector(".sopro-selection-bar"), "::before").content), "says that none is selected");
  line(1).querySelector("input").click();
  await until(() => /1 selected/.test(grid.textContent), "one selected");
  equal(rect(line(1)).top, top, "the row did not move");
  line(1).querySelector("input").click();
  line(1).querySelectorAll("td")[2].click();
  equal(q("said", d).textContent, "", "a row that is not a folder");
  assert(!line(1).querySelector("tr").hasAttribute("tabindex"), "is not a stop of Tab");
  line(0).querySelectorAll("td")[2].click();
  equal(q("said", d).textContent, "in Sales", "a folder is");

  // ---- A form in a dialog ----
  q("new", d).click();
  const dialog = await until(() => d.querySelector("dialog.sopro-dialog--form[open]"), "the form");
  const name = inputOf(q("name", d)), owner = inputOf(q("owner", d)), code = inputOf(q("code", d));
  equal(d.activeElement, name, "the field that asked for the focus, and not the first");
  assert(near(rect(code).width, 96) && rect(owner).width > 200 && near(rect(owner).top, rect(code).top), "side by side: " + rect(owner).width + " and " + rect(code).width);
  await a11ySettled("the form", d);
  const at = rect(dialog).top;
  dialog.querySelector("[type=submit]").click();
  await until(() => /Say the name/.test(dialog.textContent), "the messages");
  equal(rect(dialog).top, at, "the dialog hangs from the same place");
  const below = rect(owner).top, tall = rect(dialog).height;
  write(w, name, "Ana");
  await until(() => !/Say the name/.test(dialog.textContent), "corrected");
  equal(rect(owner).top, below, "what is below did not move");
  equal(rect(dialog).height, tall, "nor did the buttons");
  press(w, name, "Escape");
  dialog.querySelector(".sopro-dialog-foot .sopro-btn").click();
  await until(() => !dialog.open, "given up");

  // ---- A list over the buttons of a dialog ----
  q("open-groups", d).click();
  const picker = await until(() => [...d.querySelectorAll("dialog[open]")].find((e) => /Add to groups/.test(e.textContent)), "the groups");
  const groups = inputOf(q("groups", d)), list = d.getElementById(groups.getAttribute("aria-controls"));
  groups.click();
  await until(() => list.querySelectorAll("[role=option]").length === 30, "options that came later");
  const apply = picker.querySelector("[type=submit]");
  const free = () => { const r = rect(apply); return d.elementFromPoint(r.left + r.width / 2, r.top + r.height / 2); };
  assert(apply.contains(free()), "the button is in reach: " + describe(free()) + " list " + JSON.stringify(rect(list)));
  assert(rect(list).height >= 118 && list.scrollHeight > list.clientHeight, "and the list scrolls: " + rect(list).height);
  list.querySelector("[role=option]").click();
  equal(groups.getAttribute("aria-expanded"), "true", "stays for another");
  assert(apply.contains(free()), "still in reach");
  groups.click();
  equal(groups.getAttribute("aria-expanded"), "false", "a second press puts it away");
  apply.click();
  await until(() => q("said", d).textContent === "groups 1", "applied");

  // ---- A drawer that stays in view, and a message beside it ----
  q("details", d).click();
  const drawer = await until(() => d.querySelector("dialog.sopro-drawer--docked[open]"), "beside the page");
  w.scrollTo(0, 700);
  await until(() => near(rect(drawer).top, 24), "in view while the page scrolls: " + rect(drawer).top);
  assert(rect(drawer).bottom <= w.innerHeight, "no taller than the window: " + rect(drawer).bottom + " of " + w.innerHeight);
  const body = drawer.querySelector(".sopro-dialog-body");
  assert(body.scrollHeight > body.clientHeight, "its content scrolls");
  q("tell", d).click();
  const message = await until(() => d.querySelector(".sopro-toast"), "a message");
  assert(apart(rect(message), rect(q("save", d))), "not over the button: " + JSON.stringify(rect(message)) + JSON.stringify(rect(q("save", d))));
  await a11ySettled("the drawer and the message", d);
}

async function narrowOf(w) {
  const d = w.document, grid = q("grid", d);
  // ---- Cards ----
  const cells = (i) => [...grid.querySelectorAll("tbody.sopro-datagrid-row")[i].querySelectorAll("td")].filter(visible);
  const text = (i) => cells(i).sort((a, b) => rect(a).top - rect(b).top).map((c) => c.textContent);
  equal(text(0).join("|"), "|Sales|", "the box, the title and the mark: no login");
  equal(text(1).join("|"), "|Ana Lima|ana|", "the login where there is one");
  const title = grid.querySelector("td.sopro-cell--card-title");
  assert(parseInt(w.getComputedStyle(title).fontWeight) >= 600 && !title.dataset.label, "in bold, without its name");

  // ---- A button of a toolbar ----
  const tell = q("tell", d), icon = tell.querySelector("svg");
  assert(near(rect(tell).width, rect(tell).height, 1.5) && rect(icon).width > 14, "only the icon: " + rect(tell).width + "x" + rect(tell).height);
  assert(/Tell/.test(tell.textContent), "the text is still read");
  a11y("the panels of a phone", d);

  // ---- A message over an open drawer ----
  q("details", d).click();
  const drawer = await until(() => d.querySelector("dialog.sopro-drawer[open]"), "over the page");
  assert(!drawer.classList.contains("sopro-drawer--docked"), "not beside it");
  tell.click();
  const message = await until(() => d.querySelector(".sopro-toast"), "a message");
  await sleep(250);
  assert(apart(rect(message), rect(q("save", d))), "not over the button");
  assert(rect(message).left >= 0 && rect(message).right <= w.innerWidth, "inside the window");
}
