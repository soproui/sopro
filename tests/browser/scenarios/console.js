// The five screens of examples/console, as their user goes through them.
const nav = (href, doc = document) => [...doc.querySelectorAll("a.sopro-nav-item")].find((a) => a.getAttribute("href") === href);
const title = (doc = document) => q("page-title", doc).textContent;
const texts = (els) => [...els].map((e) => e.textContent);
const press = (el, name) => el.dispatchEvent(new KeyboardEvent("keydown", { key: name, bubbles: true, cancelable: true }));
const button = (name, root = document) => [...root.querySelectorAll("button")].find((b) => b.textContent.trim() === name);
const fill = (input, value) => {
  input.value = value;
  input.dispatchEvent(new input.ownerDocument.defaultView.Event("input", { bubbles: true }));
};

// The field whose label says name.
const labelled = (name) => [...document.querySelectorAll("input")]
  .find((i) => i.labels[0] && i.labels[0].textContent.trim() === name);

scenario(async () => {
  const readyMs = await ready("page-title");

  // ---- Dashboard: cards and charts that move ----
  equal(title(), "Dashboard", "the first screen");
  equal(qa("status").length, 3, "status cards with a fixed value");
  const charts = () => [...document.querySelectorAll(".sopro-chart")];
  equal(charts().length, 3, "three live charts");
  const line = () => charts()[0].querySelector("path.sopro-chart-line").getAttribute("d");
  const before = line();
  await until(() => line() !== before, "a new reading to be drawn");
  a11y("console dashboard");

  // ---- Directory: tree, filters, grid and properties, kept in the address ----
  nav("/directory").click();
  equal(title(), "Directory", "the directory");
  const tree = q("folders");
  const node = (id) => tree.querySelector(`[role=treeitem][data-id="${id}"]`);
  const rowOf = (id) => node(id).querySelector(":scope > .sopro-tree-row");
  const rows = () => [...document.querySelectorAll(".sopro-datagrid-row [role=row]")];
  const all = rows().length;
  assert(all > 20, "every object of the domain: " + all);
  rowOf("departments").click();
  await until(() => node("sales"), "the departments to load");
  assert(location.search.includes("open=departments") && location.search.includes("folder=departments"), "the address keeps what is open: " + location.search);
  equal(rows().length, 4, "the objects of the departments");
  rowOf("users").click();
  const users = rows().length;
  const chip = (label) => [...document.querySelectorAll(".sopro-chip-face")].find((c) => c.textContent.startsWith(label));
  chip("Groups").click();
  equal(rows().length, 0, "no group among the users");
  chip("All").click();
  equal(rows().length, users, "all of them again");
  const search = labelled("Find in the directory");
  fill(search, "bruno");
  equal(rows().length, 1, "the search");

  const name = () => rows()[0].querySelector("[data-object]");
  name().click();
  const drawer = () => document.querySelector("dialog[open]");
  await until(() => drawer(), "the properties to open");
  assert(location.search.includes("object="), "the address names the object");
  assert(q("properties-head").textContent.includes("bruno.costa"), "the header says who it is");
  a11y("console properties drawer");
  button("Disable", drawer()).click();
  await until(() => q("properties-head").textContent.includes("Disabled"), "the object to be disabled");
  drawer().querySelector(".sopro-dialog-head button, button[aria-label=Close]").click();
  await until(() => !drawer(), "the drawer to close");
  assert(!location.search.includes("object="), "and the address forgets it");

  // The secondary button anywhere on the row.
  const cell = rows()[0].querySelectorAll("td")[3];
  const at = cell.getBoundingClientRect();
  cell.dispatchEvent(new MouseEvent("contextmenu", { clientX: at.left + 4, clientY: at.top + 4, bubbles: true, cancelable: true }));
  const menu = () => document.querySelector(".sopro-context-menu");
  assert(menu() && menu().textContent.includes("Enable"), "the menu of the object of the row");
  press(document.activeElement, "Escape");
  assert(!menu(), "Escape closes it");
  fill(search, "");
  a11y("console directory");

  // ---- Files: chips, filter and pages ----
  nav("/files").click();
  equal(title(), "Files and permissions", "the files");
  const files = () => [...document.querySelectorAll(".sopro-datagrid-row [role=row]")];
  equal(files().length, 10, "a page of files");
  assert(document.body.textContent.includes("1 - 10 of 27 items"), "which page and of how many");
  a11y("console files");

  // ---- Shares: cards, and the way to their files ----
  nav("/shares").click();
  equal(qa("share").length, 5, "the shares");
  a11y("console shares");
  document.querySelector('button[aria-label="Files of Projects"]').click();
  equal(location.pathname + location.search, "/files?share=Projects", "the files of a share");
  assert(files().length > 0 && files().every((r) => r.textContent.includes("Projects")), "only its own");

  // ---- Server: states, a confirmation and the log ----
  nav("/server").click();
  equal(title(), "Server", "the server");
  const log = () => document.querySelector(".sopro-log-lines");
  const lines = () => [...log().querySelectorAll(".sopro-log-line")];
  const last = () => lines().at(-1).textContent;
  const atEnd = () => log().scrollHeight - log().scrollTop - log().clientHeight <= 2;
  await until(() => atEnd() && log().scrollTop > 0, "the log to be at its end");
  assert(lines().length < 60, "only the lines in view exist: " + lines().length);
  const seen = last();
  await until(() => last() !== seen && atEnd(), "new lines to be followed");
  log().scrollTop = 200;
  await until(() => document.querySelector(".sopro-log-end"), "the button back to the end");
  q("check").click();
  await until(() => /\d+ new lines/.test(document.querySelector(".sopro-log-end").textContent), "the new lines to be counted");
  equal(log().scrollTop, 200, "and the reader is left where they were");
  document.querySelector(".sopro-log-end").click();
  await until(() => atEnd() && !document.querySelector(".sopro-log-end"), "the end again");
  const find = labelled("Search the log");
  fill(find, "BACKUP");
  await until(() => lines().length > 0 && lines().every((l) => l.textContent.includes("backup")), "the search of the log");
  assert(log().querySelector("mark"), "what was found is marked");
  fill(find, "");
  chip("Errors").click();
  await until(() => lines().length > 0 && lines().every((l) => l.querySelector(".sopro-log-level").textContent === "Error"), "only errors");
  chip("Errors").click();
  a11y("console server");
  q("restart").click();
  assert(drawer() && drawer().textContent.includes("Restart the server now?"), "a destructive action asks first");
  button("Cancel", drawer()).click();
  await until(() => !drawer(), "the question to close");

  // ---- The palette: its command asks before restarting, from any screen ----
  nav("/").click();
  q("search").click();
  await until(() => drawer(), "the palette");
  fill(document.activeElement, "restart");
  press(document.activeElement, "Enter");
  await until(() => drawer() && drawer().textContent.includes("Restart the server now?"), "the command asks first");
  equal(title(), "Server", "on the screen of the server");
  button("Cancel", drawer()).click();
  await until(() => !drawer(), "the question to close again");

  // ---- A narrow window: no screen is wider than it ----
  for (const path of ["/", "/directory", "/files", "/shares", "/server"]) {
    const f = await loadFrame(360, path, "page-title");
    const root = f.contentDocument.documentElement;
    assert(root.scrollWidth <= root.clientWidth, `${path} fits 360px: ${root.scrollWidth} > ${root.clientWidth}`);
    f.remove();
  }

  // ---- A group has no password to reset ----
  const group = await loadFrame(1000, "/directory?object=15", "page-title");
  await until(() => group.contentDocument.querySelector('[data-testid="properties-head"]'), "the properties of the group");
  const sheet = group.contentDocument.querySelector("dialog[open]");
  assert(sheet.textContent.includes("Domain Admins") && !sheet.textContent.includes("Reset password"), "nothing about a password");
  assert(group.contentDocument.querySelector('button[aria-label="Actions for Domain Admins"]'), "the actions of a row have a name");
  group.remove();

  // ---- A link brings the view back ----
  const f = await loadFrame(1000, "/directory?open=domain&open=departments&folder=sales&object=24", "page-title");
  const d = f.contentDocument;
  await until(() => d.querySelector('[role=treeitem][data-id="sales"][aria-selected="true"]'), "the folder of the link");
  await until(() => d.querySelector("dialog[open]"), "and the object of the link");
  f.remove();

  return { readyMs };
});
