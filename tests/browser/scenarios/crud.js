// M3: routes, data loading, forms and feedback against the real example API
// (examples/api), which the test server mounts under /api/.
const title = (doc = document) => q("page-title", doc).textContent;
const navLink = (href, doc = document) =>
  [...doc.querySelectorAll("a.sopro-nav-item")].find((a) => a.getAttribute("href") === href);
const rows = (doc = document) => [...doc.querySelectorAll(".customers-table tbody tr")]
  .filter((tr) => !tr.querySelector(".sopro-table-empty"));
const names = (doc = document) => rows(doc).map((tr) => tr.cells[0].textContent);
const table = (doc = document) => doc.querySelector(".customers-table table");
const idle = (doc = document) => until(
  () => table(doc) && table(doc).getAttribute("aria-busy") === "false", "the list to finish loading");
const status = (doc = document) => doc.querySelector(".sopro-pagination-status").textContent;
const pager = (i) => document.querySelectorAll(".sopro-pagination button")[i];
const control = async (params) => (await fetch("/api/_test/config?" + params, { method: "POST" })).json();
const stats = async () => (await fetch("/api/_test/stats")).json();
const toast = (text) => until(
  () => [...document.querySelectorAll(".sopro-toast")].find((t) => t.textContent.includes(text)), `toast "${text}"`);
const diag = () => {
  q("diag").click();
  const [, callbacks, fetches] = q("diag").textContent.match(/callbacks=(\d+) fetches=(\d+)/);
  return { callbacks: Number(callbacks), fetches: Number(fetches) };
};
const fieldOf = (input) => input.closest(".sopro-field");
const errorOf = (input) => fieldOf(input).querySelector(".sopro-field-error").textContent;
const button = (label) => document.querySelector(`button[aria-label="${label}"]`);

scenario(async () => {
  const readyMs = await ready("page-title");
  window.__marker = 1; // survives only if the page is never reloaded
  equal(title(), "Dashboard", "first page");
  a11y("dashboard");
  const baseline = diag();
  equal(baseline.fetches, 0, "requests in flight on the dashboard");

  // ---- Route change: URL, page, nav and breadcrumb move together ----
  navLink("/customers").click();
  equal(location.pathname, "/customers", "URL after navigating");
  equal(title(), "Customers", "page after navigating");
  equal(navLink("/customers").getAttribute("aria-current"), "page", "nav item of the current page");
  equal(document.querySelector("nav.sopro-breadcrumb").textContent, "DashboardCustomers", "breadcrumb");
  equal(table().getAttribute("aria-busy"), "true", "the table is busy while the first page loads");
  await idle();
  equal(rows().length, 10, "rows on the first page");
  a11y("customer list");
  equal(q("total").textContent, "57 customers", "total");
  equal(status(), "Page 1 of 6", "pagination status");
  assert(pager(0).disabled && !pager(1).disabled, "previous is disabled on the first page");
  equal(table().getAttribute("aria-label"), "Customers", "table name");
  equal(document.querySelectorAll(".customers-table th[scope=col]").length, 5, "column headers");

  // ---- Paging keeps the rows that stay and updates the URL ----
  const firstPage = names();
  pager(1).click();
  await until(() => status() === "Page 2 of 6", "page 2");
  await idle();
  equal(location.search, "?page=2", "page in the URL");
  assert(names()[0] !== firstPage[0] && rows().length === 10, "page 2 shows other rows");

  // ---- Sorting restarts at page 1 ----
  const nameHeader = document.querySelector(".customers-table th button");
  nameHeader.click();
  await until(() => status() === "Page 1 of 6" && location.search === "?sort=name", "sorted list at page 1");
  await idle();
  equal(nameHeader.closest("th").getAttribute("aria-sort"), "ascending", "aria-sort");
  assert(names()[0].endsWith("Ana Costa"), `first row sorted by name (${names()[0]})`);
  nameHeader.click();
  await until(() => location.search === "?sort=name&order=desc", "descending order in the URL");
  await idle();
  equal(nameHeader.closest("th").getAttribute("aria-sort"), "descending", "aria-sort after second click");
  assert(names()[0].includes("Luis"), `first row in descending order (${names()[0]})`);

  // ---- Search: labeled, debounced into a single request ----
  const search = q("search");
  equal(document.querySelector(`label[for="${search.id}"]`).textContent, "Search", "search label");
  let before = (await stats()).requests;
  // Typed in one go: a pause between the letters, on a busy machine, may be
  // longer than the wait of the search, and each letter would then ask.
  for (const text of ["c", "ca", "car", "carl", "carla"]) type(search, text);
  await until(() => q("total").textContent === "5 customers", "search results");
  await idle();
  equal((await stats()).requests - before, 1, "requests for five keystrokes");
  equal(location.search, "?q=carla&sort=name&order=desc", "search in the URL");
  assert(names().every((n) => n.includes("Carla")), "every row matches the search");

  // ---- Empty state ----
  type(search, "zzzz");
  const empty = await until(() => document.querySelector(".sopro-table-empty"), "the empty state");
  assert(empty.textContent.includes("No customers found"), "empty state text");
  a11y("empty list");
  equal(rows().length, 0, "rows when nothing matches");
  equal(status(), "Page 1 of 1", "pagination of an empty list");
  q("clear-search").click();
  await until(() => q("total").textContent === "57 customers", "the full list again");
  equal(search.value, "", "search box after clearing");
  nameHeader.click(); // back to ascending
  await until(() => location.search === "?sort=name", "ascending order");
  await idle();

  // ---- Loading state ----
  await control("delay_ms=300");
  pager(1).click();
  await until(() => table().getAttribute("aria-busy") === "true", "busy table");
  assert(document.querySelector('.sopro-spinner[aria-label="Loading customers"]'), "spinner while loading");
  equal(rows().length, 10, "the previous rows stay visible while loading");
  await idle();
  assert(!document.querySelector('.sopro-spinner[aria-label="Loading customers"]'), "spinner gone after loading");
  equal(status(), "Page 2 of 6", "page after the slow load");
  await control("delay_ms=0");

  // ---- A superseded request is canceled and cannot overwrite a newer one ----
  await control("delays_ms=700,50");
  before = await stats();
  pager(1).click(); // page 3, slow
  pager(1).click(); // page 4, fast
  await until(() => status() === "Page 4 of 6", "page 4");
  await idle();
  const pageFour = names();
  await sleep(900); // the slow answer would have arrived by now
  equal(status(), "Page 4 of 6", "page after the slow request was due");
  equal(names().join(), pageFour.join(), "rows after the slow request was due");
  // Chrome and Safari send the first request and close it; Firefox does not
  // send a request that is aborted in the task that made it.
  const after = await stats();
  assert((after.requests - before.requests) - (after.canceled - before.canceled) === 1,
    `the superseded request was canceled or never sent (${after.canceled - before.canceled} canceled, ${after.requests - before.requests} requests)`);
  equal(diag().fetches, 0, "requests in flight after cancellation");

  // ---- Error with retry; the previous data stays ----
  await control("fail_next=1");
  pager(0).click();
  const alert = await ready("load-error").then(() => q("load-error"));
  equal(alert.getAttribute("role"), "alert", "error role");
  assert(alert.textContent.includes("The server failed on purpose"), `error text (${alert.textContent})`);
  a11y("failed load");
  equal(names().join(), pageFour.join(), "rows after a failed load");
  q("retry").click();
  await until(() => !q("load-error"), "the error to go away");
  await idle();
  equal(status(), "Page 3 of 6", "page after retrying");

  // ---- Form: labels, descriptions, validation and focus ----
  q("new").click();
  equal(location.pathname, "/customers/new", "URL of the form");
  equal(title(), "New customer", "form page");
  equal(navLink("/customers").getAttribute("aria-current"), "true", "nav item of the section");
  const form = q("customer-form");
  for (const el of form.querySelectorAll("input:not([type=radio]), select, textarea")) {
    const label = form.querySelector(`label[for="${el.id}"]`) || el.closest("label");
    assert(label && label.textContent.trim() !== "", `control ${el.id} has a label`);
    for (const id of el.getAttribute("aria-describedby").split(" ")) {
      assert(document.getElementById(id), `description ${id} exists`);
    }
  }
  const group = form.querySelector("fieldset[role=radiogroup]");
  equal(group.querySelector("legend").textContent, "Preferred contact", "radio group legend");
  let name = q("name"), email = q("email"), plan = q("plan");
  equal(name.getAttribute("aria-required"), "true", "aria-required");
  equal(errorOf(name), "", "no error before interacting");

  before = (await stats()).requests;
  form.requestSubmit();
  equal(errorOf(name), "Enter the customer's name", "required message");
  equal(name.getAttribute("aria-invalid"), "true", "aria-invalid");
  equal(errorOf(plan), "Choose a plan", "select message");
  assert(document.activeElement === name, "focus moves to the first invalid field");
  a11y("form with validation errors");
  equal((await stats()).requests, before, "an invalid form sends nothing");

  type(name, "Zed Test");
  equal(errorOf(name), "", "message cleared when the value becomes valid");
  equal(name.getAttribute("aria-invalid"), "false", "aria-invalid cleared");
  type(email, "not-an-email");
  equal(errorOf(email), "This does not look like an e-mail address", "e-mail message");
  type(email, "ana.lima1@example.com"); // valid here, taken on the server
  plan.value = "pro";
  plan.dispatchEvent(new Event("change", { bubbles: true }));
  form.querySelector("input[type=radio][value=phone]").click();
  type(q("notes"), 'Line "one"\nLine two — ção');

  // ---- Server-side validation errors land on their fields ----
  await control("delay_ms=250");
  form.requestSubmit();
  assert(q("save").disabled, "save is disabled while submitting");
  form.requestSubmit(); // ignored
  await until(() => errorOf(email) !== "", "the server error");
  await control("delay_ms=0");
  equal(errorOf(email), "This e-mail is already in use", "server message on the field");
  assert(!q("save").disabled, "save is enabled again");
  assert(document.activeElement === email, "focus moves to the field the server rejected");
  equal(location.pathname, "/customers/new", "still on the form");
  equal(name.value, "Zed Test", "values are kept after a rejected submission");
  equal((await stats()).customers, 57, "nothing was created");

  type(email, "zed@example.com");
  equal(errorOf(email), "", "server message cleared by editing");
  q("save").click(); // a real click on the submit button submits the form
  await toast("Zed Test was saved");
  equal(location.pathname, "/customers", "back on the list after saving");
  equal((await stats()).customers, 58, "customer created");

  // ---- Edit: the record is loaded into the form ----
  await idle();
  type(q("search"), "zed");
  await until(() => q("total").textContent === "1 customer", "the new customer in the list");
  button("Edit Zed Test").click();
  equal(location.pathname, "/customers/58", "URL of the edit form");
  await ready("customer-form");
  name = q("name");
  equal(name.value, "Zed Test", "loaded name");
  equal(q("email").value, "zed@example.com", "loaded e-mail");
  equal(q("plan").value, "pro", "loaded plan");
  equal(q("notes").value, 'Line "one"\nLine two — ção', "loaded notes (JSON escapes round trip)");
  assert(q("customer-form").querySelector("input[type=radio][value=phone]").checked, "loaded radio");
  const active = q("customer-form").querySelector("input[role=switch]");
  assert(active.checked, "loaded switch");
  type(name, "Zed Edited");
  active.click();
  q("customer-form").requestSubmit();
  await toast("Zed Edited was saved");
  await idle();
  type(q("search"), "zed"); // a fresh visit to the list starts unfiltered
  await until(() => rows().length === 1 && names()[0].includes("Zed Edited"), "the edited row");
  assert(rows()[0].textContent.includes("inactive"), "edited status");

  // ---- Delete with confirmation ----
  const opener = button("Delete Zed Edited");
  opener.focus();
  opener.click();
  const dialog = document.querySelector("dialog.sopro-dialog");
  assert(dialog.open, "confirmation opens");
  assert(dialog.textContent.includes("Zed Edited will be removed permanently"), "confirmation names the record");
  a11y("confirmation dialog");
  await eventually(() => equal(document.activeElement.textContent, "Cancel", "focus starts on the safe choice"));
  document.activeElement.click();
  assert(!dialog.open, "cancel closes the dialog");
  assert(document.activeElement === opener, "focus returns to the button that opened it");
  equal((await stats()).customers, 58, "cancel deletes nothing");
  opener.click();
  [...dialog.querySelectorAll("button")].find((b) => b.textContent === "Delete").click();
  const deleted = await toast("Zed Edited was deleted");
  a11y("toasts showing");
  equal(deleted.getAttribute("role"), "status", "success toast role");
  await until(() => document.querySelector(".sopro-table-empty"), "the empty list after deleting");
  equal((await stats()).customers, 57, "customer deleted");

  // ---- History: back and forward without reloading; a stale link is a 404 page ----
  history.back();
  await until(() => location.pathname === "/customers/58" && title() === "Page not found", "404 for the deleted record");
  history.back();
  await until(() => location.pathname === "/customers" && title() === "Customers", "the list after going back");
  await idle();
  equal(window.__marker, 1, "the page was never reloaded");

  // ---- Leaving a page cancels its request and releases everything ----
  // The answer is held for longer than this check takes on a slow browser:
  // the request is given up on leaving, so the wait is never paid.
  await control("delay_ms=4000");
  before = (await stats()).canceled;
  const asked = (await stats()).requests;
  q("clear-search").click();
  // Past the wait of the search, and with the server holding the request:
  // one given up before it arrives is not one the server sees canceled.
  await until(async () => diag().fetches === 1 && (await stats()).requests > asked, "request in flight before leaving");
  navLink("/").click();
  equal(title(), "Dashboard", "dashboard");
  equal(diag().fetches, 0, "requests in flight after leaving the page");
  await until(async () => (await stats()).canceled - before === 1, "the server saw the cancellation");
  await sleep(100);
  equal((await stats()).canceled - before, 1, "and only one");
  await control("delay_ms=0");
  for (const t of document.querySelectorAll(".sopro-toast button")) t.click();
  equal(document.querySelectorAll(".sopro-toast").length, 0, "toasts after dismissing");
  equal(diag().callbacks, baseline.callbacks, "live callbacks back on the dashboard");

  // ---- Deep links: the URL alone rebuilds the page, as after a reload ----
  let frame = await loadFrame(1000, "/customers?page=2&sort=name&order=desc", "page-title");
  let doc = frame.contentDocument;
  await idle(doc);
  equal(status(doc), "Page 2 of 6", "deep link: page");
  equal(doc.querySelector(".customers-table th").getAttribute("aria-sort"), "descending", "deep link: order");
  equal(navLink("/customers", doc).getAttribute("aria-current"), "page", "deep link: nav");
  frame.remove();

  frame = await loadFrame(1000, "/customers/3", "customer-form");
  doc = frame.contentDocument;
  await until(() => q("name", doc).value === "Carla Dias", "deep link: record loaded into the form");
  equal(title(doc), "Edit customer", "deep link: edit page");
  frame.remove();

  frame = await loadFrame(1000, "/customers/999", "page-title");
  await until(() => title(frame.contentDocument) === "Page not found", "deep link: missing record");
  frame.remove();

  frame = await loadFrame(1000, "/nope/deeper?x=1", "page-title");
  equal(title(frame.contentDocument), "Page not found", "deep link: unknown route");
  frame.remove();

  frame = await loadFrame(1000, "/home", "page-title");
  equal(frame.contentWindow.location.pathname, "/", "redirect rewrites the URL");
  equal(title(frame.contentDocument), "Dashboard", "redirect target");
  frame.remove();

  return { readyMs };
});
