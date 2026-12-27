// M5: the reference application against the secured example API
// (examples/api, mounted under /api/): sign-in, every screen, the three
// layouts, keyboard paths, failures, cancellation and leaks.
const title = (doc = document) => (doc.querySelector(".sopro-page-title") || {}).textContent;
const page = (text, doc = document) => until(() => title(doc) === text, `page "${text}" (showing "${title(doc)}")`);
const navLink = (href, doc = document) =>
  [...doc.querySelectorAll("a.sopro-nav-item")].find((a) => a.getAttribute("href") === href);
// A data grid has one <tbody> per row, a detail row under an expanded one,
// and may hold another table in it: only the rows of the table itself count.
const rowsOf = (cls, doc = document) => {
  const table = tableOf(cls, doc);
  return table ? [...table.querySelectorAll(":scope > tbody > tr")].filter((tr) =>
    !tr.querySelector(":scope > .sopro-table-empty") && !tr.classList.contains("sopro-datagrid-detail")) : [];
};
const tableOf = (cls, doc = document) => doc.querySelector(`.${cls} table`) || doc.querySelector(`table.${cls}`);
const idle = (cls, doc = document) => until(
  () => tableOf(cls, doc) && tableOf(cls, doc).getAttribute("aria-busy") !== "true" && !q("loading", doc),
  `the ${cls} to finish loading`);
const control = async (params) => (await fetch("/api/_test/config?" + params, { method: "POST" })).json();
const stats = async () => (await fetch("/api/_test/stats")).json();
const toast = (text) => until(
  () => [...document.querySelectorAll(".sopro-toast")].find((t) => t.textContent.includes(text)), `toast "${text}"`);
const diag = () => {
  q("diag").click();
  const [, callbacks, fetches, heap] = q("diag").textContent.match(/callbacks=(\d+) fetches=(\d+) heap=(\d+)/);
  return { callbacks: Number(callbacks), fetches: Number(fetches), heap: Number(heap) };
};
const fieldOf = (input) => input.closest(".sopro-field");
const errorOf = (input) => fieldOf(input).querySelector(".sopro-field-error").textContent;
const byText = (selector, text, root = document) =>
  [...root.querySelectorAll(selector)].find((el) => el.textContent.trim() === text);
const choose = (select, value) => {
  select.value = value;
  select.dispatchEvent(new Event("change", { bubbles: true }));
};
const bell = (doc = document) => doc.querySelector(".sopro-bell").getAttribute("aria-label");
const goTo = (url) => { // what the address bar or the back button does
  history.pushState(null, "", url);
  dispatchEvent(new PopStateEvent("popstate"));
};
const cents = (text) => Number(text.replace(/[^0-9-]/g, ""));
const rect = (el) => el.getBoundingClientRect();
const signIn = async (doc = document) => {
  type(q("login-email", doc), "ana@example.com");
  type(q("login-password", doc), "sopro-demo");
  q("login-form", doc).requestSubmit();
};
const noOverflow = (doc, label) => {
  const root = doc.documentElement;
  assert(root.scrollWidth <= root.clientWidth, `${label}: the page overflows (${root.scrollWidth} > ${root.clientWidth})`);
};

// A page that fits a window fits one with wider letters or with a
// scrollbar that takes room, as on Linux, only if nothing in it has a
// width of its own: the body is squeezed and whatever sticks out is named.
const fitsIn = (doc, width, label) => {
  const view = doc.defaultView;
  doc.body.style.width = width + "px";
  const out = [...doc.querySelectorAll("body *")].filter((el) => {
    const box = el.getBoundingClientRect();
    if (box.width <= 1 || box.right <= width + 0.5) return false;
    for (let up = el; up && up !== doc.body; up = up.parentElement) {
      if (view.getComputedStyle(up).position === "fixed") return false;
    }
    return true;
  }).map((el) => `${el.tagName.toLowerCase()}.${el.className} (${Math.round(el.getBoundingClientRect().right)})`);
  doc.body.style.width = "";
  assert(out.length === 0, `${label}: wider than ${width}px: ${out.slice(0, 8).join(", ")}`);
};

scenario(async () => {
  for (const key of Object.keys(localStorage)) localStorage.removeItem(key);

  // ---- Signed out: every address leads to the login form ----
  const readyMs = await ready("login-form");
  await policyHolds();
  window.__marker = 1; // survives only if the page is never reloaded
  equal(location.pathname + location.search, "/login?next=%2F", "URL when signed out");
  assert(!document.querySelector(".sopro-sidebar, .sopro-appbar"), "no shell before signing in");
  a11y("login");
  let email = q("login-email"), password = q("login-password");
  equal(password.type, "password", "password input type");
  equal(password.autocomplete, "current-password", "password autocomplete");

  let before = (await stats()).requests;
  q("login-form").requestSubmit();
  equal(errorOf(email), "Enter your e-mail address", "required e-mail");
  assert(document.activeElement === email, "focus on the first invalid field");
  equal((await stats()).requests, before, "an invalid form sends nothing");

  type(email, "ana@example.com");
  type(password, "wrong");
  q("login-form").requestSubmit();
  const formError = await until(() => {
    const el = document.querySelector(".sopro-form-error");
    return el && !el.hidden && el;
  }, "the sign-in error");
  equal(formError.textContent, "Wrong e-mail or password", "sign-in error");
  equal(password.value, "", "the password is cleared after a failed attempt");
  equal((await stats()).sessions, 0, "sessions after a failed attempt");
  a11y("login with an error");

  // ---- Sign in: the shell and the dashboard ----
  await signIn();
  await page("Dashboard");
  equal(location.pathname + location.search, "/", "URL after signing in");
  assert(q("layout-1"), "the default layout is the sidebar one");
  await until(() => qa("stat").length === 4, "the four figures");
  const figures = qa("stat").map((s) => s.querySelector(".ref-stat-value").textContent);
  equal(figures.slice(0, 3).join(), "57,140,12", "customers, orders and open orders");
  assert(/^\$[\d,]+\.\d\d$/.test(figures[3]), `revenue is formatted as money (${figures[3]})`);
  equal(rowsOf("recent-orders").length, 5, "latest orders");
  equal(q("signed-in-as").textContent, "Signed in as ana@example.com", "footer");
  await until(() => bell() === "Notifications, 3 unread", "the unread count on the bell");
  a11y("dashboard");

  // The session is an HttpOnly cookie: no script can read it, and nothing
  // about it is kept in web storage.
  assert(!document.cookie.includes("sopro_session"), "the session cookie is not readable by scripts");
  equal(Object.keys(sessionStorage).length, 0, "sessionStorage is empty");
  assert(Object.keys(localStorage).every((k) => k.startsWith("sopro.reference.")), "localStorage holds preferences only");

  // ---- Skip link ----
  const skip = document.querySelector(".sopro-skip-link");
  skip.focus();
  skip.click();
  assert(document.activeElement === document.querySelector("main"), "the skip link focuses the main region");
  equal(location.hash, "", "the skip link leaves the URL alone");

  // ---- Customers: filters run on the server and live in the URL ----
  navLink("/customers").click();
  await page("Customers");
  await idle("customers-table");
  equal(q("total").textContent, "57 customers", "all customers");
  choose(q("plan-filter"), "pro");
  await until(() => q("total").textContent === "19 customers", "customers of the Pro plan");
  equal(location.search, "?plan=pro", "filter in the URL");
  choose(q("active-filter"), "true");
  await until(() => q("total").textContent === "14 customers", "active customers of the Pro plan");
  equal(location.search, "?plan=pro&active=true", "both filters in the URL");
  await idle("customers-table");
  assert(rowsOf("customers-table").every((tr) => tr.cells[4].textContent === "pro" && tr.cells[5].textContent === "active"),
    "every row matches the filters");
  type(q("search"), "zzzz");
  const empty = await until(() => document.querySelector(".sopro-table-empty"), "the empty state");
  assert(empty.textContent.includes("No customers found"), "empty state text");
  a11y("customers, nothing found");
  q("clear-filters").click();
  await until(() => q("total").textContent === "57 customers", "the full list again");
  equal(location.search, "", "URL after clearing the filters");
  await idle("customers-table");
  a11y("customers");

  // ---- Customers: the grid pins, expands, selects and hides columns ----
  {
    const grid = () => tableOf("customers-table");
    const heads = () => [...grid().querySelectorAll(":scope > thead th")].map((th) => th.textContent.trim()).join("|");
    equal(heads(), "|Show the latest orders|Name|E-mail|Plan|Status|Actions", "columns of the grid");
    const first = rowsOf("customers-table")[0];
    equal(getComputedStyle(first.cells[2]).position, "sticky", "the name is pinned");
    equal(getComputedStyle(first.cells[6]).position, "sticky", "the actions are pinned");

    // A row expands into the customer's latest orders, loaded on demand.
    const expected = (await (await fetch("/api/customers/1/orders?page=1&page_size=3")).json()).items.map((o) => o.number);
    before = (await stats()).requests;
    const expand = first.querySelector(".sopro-datagrid-expand");
    expand.click();
    equal(expand.getAttribute("aria-expanded"), "true", "the row is expanded");
    const peek = await until(() => {
      const t = grid().querySelector(".sopro-datagrid-detail table");
      return t && t.getAttribute("aria-busy") !== "true" && t.querySelector("tbody a") && t;
    }, "the latest orders of the customer");
    equal([...peek.querySelectorAll("tbody a")].map((a) => a.textContent).join(), expected.join(), "the detail lists that customer's orders");
    const after = await stats();
    equal(after.requests - before, 1, `expanding a row sends one request (the last ones: ${after.recent.join(", ")})`);
    equal(rowsOf("customers-table").length, 10, "the detail is not counted as a row");
    a11y("customers, a row expanded");
    expand.click();
    assert(!grid().querySelector(".sopro-datagrid-detail"), "the detail is removed when the row is collapsed");

    // Hidden columns are a preference: they survive leaving the page.
    const chooser = byText("button", "Columns");
    chooser.click();
    const options = await until(() => {
      const all = [...document.querySelectorAll(".sopro-column-chooser input")];
      return all.length && all;
    }, "the column chooser");
    equal(options.length, 4, "name and actions cannot be hidden");
    a11y("customers, column chooser");
    options[3].click(); // Contact by, hidden by default
    options[0].click(); // E-mail
    equal(heads(), "|Show the latest orders|Name|Plan|Status|Contact by|Actions", "columns after choosing");
    equal(localStorage.getItem("sopro.reference.customers.columns"), "email", "hidden columns are remembered");
    key(document.activeElement, "Escape");
    navLink("/orders").click();
    await page("Orders");
    navLink("/customers").click();
    await page("Customers");
    await idle("customers-table");
    equal(heads(), "|Show the latest orders|Name|Plan|Status|Contact by|Actions", "the choice survives navigation");
    localStorage.removeItem("sopro.reference.customers.columns");
    goTo("/");
    await page("Dashboard");
    goTo("/customers");
    await page("Customers");
    await idle("customers-table");
    equal(heads(), "|Show the latest orders|Name|E-mail|Plan|Status|Actions", "the default columns again");
  }

  // ---- Customer: two tabs, driven by keyboard, with the tab in the URL ----
  rowsOf("customers-table")[0].querySelector("a").click();
  await page("Ana Lima");
  equal(location.pathname, "/customers/1", "URL of the customer");
  equal(navLink("/customers").getAttribute("aria-current"), "true", "nav item of the section");
  const tabs = [...document.querySelectorAll("[role=tab]")];
  const panel = document.querySelector("[role=tabpanel]");
  equal(tabs.map((t) => t.getAttribute("aria-selected")).join(), "true,false", "selected tab");
  equal(tabs.map((t) => t.tabIndex).join(), "0,-1", "only the selected tab is in the tab order");
  equal(panel.getAttribute("aria-labelledby"), tabs[0].id, "panel is labelled by its tab");
  assert(q("customer-form"), "the details tab holds the form");
  equal(q("name").value, "Ana Lima", "the form is filled with the record");
  a11y("customer, details tab");
  tabs[0].focus();
  key(tabs[0], "ArrowRight");
  assert(document.activeElement === tabs[1], "ArrowRight moves focus to the next tab");
  equal(tabs[1].getAttribute("aria-selected"), "true", "ArrowRight selects it");
  equal(location.search, "?tab=orders", "tab in the URL");
  assert(!q("customer-form"), "the form is unmounted with its tab");
  await idle("customer-orders");
  assert(rowsOf("customer-orders").length >= 2, "the customer has orders");
  assert(rowsOf("customer-orders").every((tr) => tr.cells[1].textContent === "Ana Lima"), "only this customer's orders");
  a11y("customer, orders tab");
  key(tabs[1], "Home");
  equal(tabs[0].getAttribute("aria-selected"), "true", "Home selects the first tab");
  equal(location.search, "", "URL without the tab");

  // Server-side validation lands on the field; the form stays.
  type(q("email"), "bruno.costa2@example.com");
  q("customer-form").requestSubmit();
  await until(() => errorOf(q("email")) !== "", "the server error");
  equal(errorOf(q("email")), "This e-mail is already in use", "server message on the field");
  assert(document.activeElement === q("email"), "focus on the rejected field");
  a11y("customer form rejected by the server");
  q("cancel").click();
  await page("Customers");

  // ---- Data with markup is text, never HTML ----
  const hostile = '<img src=x onerror="window.__xss=1">';
  q("new").click();
  await page("New customer");
  type(q("name"), hostile);
  type(q("email"), "hostile@example.com");
  choose(q("plan"), "free");
  type(q("notes"), "<script>window.__xss=2</script>");
  q("customer-form").requestSubmit();
  await toast("was saved");
  await page("Customers");
  type(q("search"), "<img");
  await until(() => q("total").textContent === "1 customer", "the hostile customer");
  await idle("customers-table");
  assert(rowsOf("customers-table")[0].cells[2].textContent.includes(hostile), "the markup is shown as text");
  assert(!document.querySelector("img[src=x]") && window.__xss === undefined, "the markup was not interpreted");

  // ---- Deletion needs confirmation; Cancel changes nothing ----
  const remove = () => document.querySelector('button[aria-label^="Delete <img"]');
  remove().click();
  let dialog = await until(() => document.querySelector("dialog[open]"), "the confirmation dialog");
  assert(dialog.contains(document.activeElement), "focus moves into the dialog");
  assert(dialog.textContent.includes(hostile), "the dialog names the customer, as text");
  a11y("delete confirmation");
  byText("button", "Cancel", dialog).click();
  await until(() => !document.querySelector("dialog[open]"), "the dialog to close");
  equal((await stats()).customers, 58, "nothing deleted by Cancel");
  remove().click();
  dialog = await until(() => document.querySelector("dialog[open]"), "the confirmation dialog again");
  byText("button", "Delete", dialog).click();
  await toast("was deleted");
  equal((await stats()).customers, 57, "customer deleted");
  type(q("search"), "");

  // ---- Bulk deletion: a selection across pages, one confirmation ----
  for (const n of [1, 2, 3]) {
    const made = await fetch("/api/customers", {
      method: "POST", headers: { "X-Requested-With": "test", "Content-Type": "application/json" },
      body: JSON.stringify({ name: "Bulk " + n, email: `bulk${n}@example.com`, plan: "free", active: true, channel: "email" }),
    });
    equal(made.status, 201, "customer created for the bulk deletion");
  }
  type(q("search"), "Bulk");
  await until(() => q("total").textContent === "3 customers", "the three customers to delete");
  await idle("customers-table");
  {
    const boxes = () => [...tableOf("customers-table").querySelectorAll("input[type=checkbox]")];
    assert(!document.querySelector(".sopro-selection-bar") || document.querySelector(".sopro-selection-bar").hidden
      || !document.querySelector(".sopro-selection-bar").textContent.includes("selected"), "no bulk bar without a selection");
    boxes()[1].click();
    assert(boxes()[0].indeterminate, "one of three: the header checkbox is indeterminate");
    equal(boxes()[1].getAttribute("aria-label"), "Select Bulk 1", "each checkbox names its row");
    boxes()[0].click();
    const bar = await until(() => {
      const el = document.querySelector(".sopro-selection-bar");
      return el && el.textContent.includes("3 customers selected") && el;
    }, "the bulk bar");
    a11y("customers, three selected");
    before = (await stats()).requests;
    q("delete-selected").click();
    dialog = await until(() => document.querySelector("dialog[open]"), "the bulk confirmation");
    assert(dialog.textContent.includes("3 customers"), "the dialog says how many");
    equal((await stats()).requests, before, "nothing is sent before confirming");
    a11y("bulk delete confirmation");
    byText("button", "Cancel", dialog).click();
    await until(() => !document.querySelector("dialog[open]"), "the dialog to close");
    equal((await stats()).customers, 60, "nothing deleted by Cancel");
    assert(bar.textContent.includes("3 customers selected"), "Cancel keeps the selection");
    q("delete-selected").click();
    dialog = await until(() => document.querySelector("dialog[open]"), "the bulk confirmation again");
    byText("button", "Delete", dialog).click();
    await toast("3 customers were deleted");
    equal((await stats()).customers, 57, "the three customers are gone");
    await until(() => document.querySelector(".sopro-table-empty"), "the list without them");
    assert(!q("delete-selected") || !document.querySelector(".sopro-selection-bar").textContent.includes("selected"),
      "the selection is cleared");
  }
  type(q("search"), "");

  // ---- Orders: list, filter, detail and a guarded change of status ----
  navLink("/orders").click();
  await page("Orders");
  await idle("orders-table");
  equal(q("total").textContent, "140 orders", "all orders");
  equal(rowsOf("orders-table")[0].cells[0].textContent, "SO-1140", "newest first");
  choose(q("status"), "open");
  await until(() => q("total").textContent === "12 orders", "open orders");
  equal(location.search, "?status=open", "status in the URL");
  await idle("orders-table");
  a11y("orders");

  // The customer filter is an autocomplete over the server's search, and
  // the dates are pickers; all of it lives in the URL.
  {
    const press = (el, name) => el.dispatchEvent(new KeyboardEvent("keydown", { key: name, bubbles: true, cancelable: true }));
    const total = async (params) => (await (await fetch("/api/orders?page=1&page_size=1&" + params)).json()).total;
    const says = (n) => (n === 1 ? "1 order" : n + " orders");
    choose(q("status"), "");
    await until(() => q("total").textContent === "140 orders", "every order again");
    const combo = document.querySelector("input[role=combobox]");
    combo.focus();
    type(combo, "ana l");
    const list = document.getElementById(combo.getAttribute("aria-controls"));
    const option = await until(() => byText("[role=option]", "Ana Lima", list), "the customers found on the server");
    a11y("orders, customer autocomplete open");
    equal(combo.getAttribute("aria-activedescendant"), option.id, "the first match is active");
    press(combo, "Enter");
    equal(combo.value, "Ana Lima", "the customer is picked");
    const ofAna = await total("customer=1");
    assert(ofAna > 0 && ofAna < 140, `Ana has some of the orders (${ofAna})`);
    await until(() => q("total").textContent === says(ofAna), "the orders of the customer");
    equal(location.search, "?customer=1", "customer in the URL");
    await idle("orders-table");
    assert(rowsOf("orders-table").every((tr) => tr.cells[1].textContent === "Ana Lima"), "only that customer's orders");

    const dates = [...document.querySelectorAll(".sopro-date-input")];
    equal(dates.length, 2, "two date filters");
    dates[0].focus();
    type(dates[0], "2027-01-01");
    dates[0].blur();
    const since = await total("customer=1&from=2027-01-01");
    await until(() => q("total").textContent === says(since), "the customer's orders since January");
    equal(location.search, "?customer=1&from=2027-01-01", "the date in the URL");

    // A link with filters restores them, including the customer's name.
    goTo("/");
    await page("Dashboard");
    goTo("/orders?customer=2&from=2027-01-01&to=2027-01-31");
    await page("Orders");
    // Until the customer is loaded the control shows the id, so wait for the name.
    const second = (await (await fetch("/api/customers/2")).json()).name;
    await until(() => {
      const el = document.querySelector("input[role=combobox]");
      return el && el.value === second;
    }, "the autocomplete shows the customer of the link");
    equal([...document.querySelectorAll(".sopro-date-input")].map((i) => i.value).join(), "2027-01-01,2027-01-31", "the dates of the link");
    await until(async () => q("total").textContent === says(await total("customer=2&from=2027-01-01&to=2027-01-31")), "the orders of the link");
    a11y("orders, filtered by customer and dates");
    goTo("/");
    await page("Dashboard");
    goTo("/orders?status=open");
    await page("Orders");
    await until(() => q("total").textContent === "12 orders", "open orders again");
    await idle("orders-table");
  }
  rowsOf("orders-table")[0].querySelector("a").click();
  await page("Order SO-1140");
  equal(location.pathname, "/orders/140", "URL of the order");
  const lineRows = rowsOf("lines-table");
  const sum = lineRows.reduce((n, tr) => n + cents(tr.cells[3].textContent), 0);
  const facts = () => q("order-facts").textContent;
  assert(lineRows.length >= 1 && facts().includes("$") && sum > 0, "the order has lines");
  equal(cents([...q("order-facts").querySelectorAll("dd")].at(-1).textContent), sum, "the lines add up to the total");
  a11y("order");

  before = (await stats()).requests;
  q("pay").click();
  dialog = await until(() => document.querySelector("dialog[open]"), "the confirmation of the change");
  equal((await stats()).requests, before, "nothing is sent before confirming");
  byText("button", "Confirm", dialog).click();
  await toast("SO-1140 is now paid");
  await until(() => q("ship"), "the next action");
  assert(!q("pay") && !q("cancel-order"), "actions follow the status");

  // Someone else ships the order; our stale button gets a 409, says so and
  // shows the order as it is now.
  const other = await fetch("/api/orders/140/status", {
    method: "POST", headers: { "X-Requested-With": "test" }, body: '{"status":"shipped"}',
  });
  equal(other.status, 200, "the concurrent change");
  q("ship").click();
  dialog = await until(() => document.querySelector("dialog[open]"), "the confirmation");
  byText("button", "Confirm", dialog).click();
  await toast("Could not update the order");
  await until(() => facts().includes("shipped") && !q("ship"), "the order reloaded after the conflict");

  // ---- An address that does not exist, of a record and of a page ----
  goTo("/orders/99999");
  await page("Page not found");
  goTo("/nowhere");
  await page("Page not found");
  // A record is a number: anything else in its place is not a page.
  goTo("/customers/abc");
  await page("Page not found");
  goTo("/orders/7x");
  await page("Page not found");
  goTo("/customers/0");
  await page("Page not found");
  a11y("not found");

  // ---- Report ----
  navLink("/reports").click();
  await page("Reports");
  await idle("report-table");
  equal(rowsOf("report-table").length, 10, "months in the report");
  choose(q("group"), "status");
  await until(() => rowsOf("report-table").length === 4, "the report by status");
  await idle("report-table");
  const amounts = rowsOf("report-table").reduce((n, tr) => n + cents(tr.cells[2].textContent), 0);
  const [orders, amount] = q("report-total").textContent.split(" · ");
  equal(orders, "140 orders", "report total of orders");
  equal(cents(amount), amounts, "the rows add up to the total");
  a11y("report");

  // ---- Files: sent with progress, given up, timed out, and downloaded ----
  const quiet = async () => {
    await until(() => !document.querySelector(".sopro-toast"), "the toasts to expire").catch(() => sleep(3000));
    await until(() => !document.querySelector(".sopro-toast"), "the toasts to expire");
  };
  navLink("/files").click();
  await page("Files");
  await idle("files-table");
  await quiet();
  await eventually(() => equal(rowsOf("files-table").length, 1, "files at the start"));
  const leakBase = diag(); // the page as it opens, to compare with the same after it was used
  assert(q("file-send").disabled && q("file-cancel").disabled, "nothing to send or to cancel yet");
  const bytesOf = (n) => Uint8Array.from({ length: n }, (_, i) => (i * 7 + (i >> 8)) & 255); // every byte value: not text
  const pickFile = (name, bytes) => {
    const chosen = new DataTransfer();
    chosen.items.add(new File([bytes], name, { type: "application/octet-stream" }));
    fileInput().files = chosen.files;
    fileInput().dispatchEvent(new Event("change", { bubbles: true }));
  };
  const fileInput = () => document.querySelector(".ref-upload .sopro-upload-input");
  const chosenFile = () => [...document.querySelectorAll(".ref-upload .sopro-upload-item")].map((li) =>
    li.querySelector(".sopro-upload-name").textContent + " · " + li.querySelector(".sopro-upload-size").textContent).join();
  const same = (a, b) => a.length === b.length && a.every((v, i) => v === b[i]);
  const data = bytesOf(300 * 1024);
  pickFile("dados çã.bin", data);
  equal(chosenFile(), "dados çã.bin · 300 KB", "the chosen file");
  await sleep(100);
  equal(rowsOf("files-table").length, 1, "choosing a file sends nothing");
  a11y("files");

  await control("delay_ms=500");
  before = (await stats()).requests;
  q("file-send").click();
  await until(() => q("file-progress") && q("file-progress").textContent !== "0%", "the progress to move");
  assert(fileInput().disabled && q("file-send").disabled && !q("file-cancel").disabled, "while sending: only Cancel is offered");
  assert(document.querySelector(".ref-upload .sopro-upload-remove").disabled, "while sending: the file stays in the list");
  equal(document.querySelector(".sopro-progress").getAttribute("aria-label"), "Sending the file", "the bar has a name");
  await until(() => rowsOf("files-table").length === 2, "the file sent to show in the list");
  await toast("dados çã.bin was sent");
  equal((await stats()).requests - before, 1, "requests for sending a file");
  assert(!q("file-progress") && chosenFile() === "" && q("file-send").disabled, "the card is ready for another");
  equal(rowsOf("files-table")[1].cells[0].textContent + " " + rowsOf("files-table")[1].cells[1].textContent,
    "dados çã.bin 300 KB", "the row of the file");
  await control("delay_ms=0");
  const stored = new Uint8Array(await (await fetch("/api/files/2")).arrayBuffer());
  assert(same(stored, data), `the server has the file byte for byte (${stored.length} of ${data.length} bytes)`);

  // Downloading goes through the client: the test takes the file at the
  // point where the browser would save it.
  // The page's policy does not let a script fetch a blob: URL, so the
  // test keeps the blob each URL was made for.
  const saved = [], blobs = new Map();
  const realClick = HTMLAnchorElement.prototype.click, realURL = URL.createObjectURL;
  URL.createObjectURL = (blob) => {
    const made = realURL.call(URL, blob);
    blobs.set(made, blob);
    return made;
  };
  HTMLAnchorElement.prototype.click = function () {
    if (!this.download) return realClick.call(this);
    saved.push(blobs.get(this.href).arrayBuffer().then((b) => ({ name: this.download, bytes: new Uint8Array(b) })));
  };
  rowsOf("files-table")[1].querySelector('[data-testid="download"]').click();
  await until(() => saved.length === 1, "the download to reach the browser");
  const got = await saved[0];
  equal(got.name, "dados çã.bin", "name of the downloaded file");
  assert(same(got.bytes, data), `the download is the file byte for byte (${got.bytes.length} bytes)`);
  await fetch("/api/files/2", { method: "DELETE", headers: { "X-Requested-With": "test" } });
  rowsOf("files-table")[1].querySelector('[data-testid="download"]').click();
  await toast("Could not download dados çã.bin: File not found");
  equal(saved.length, 1, "an answer that is not the file is not saved");
  HTMLAnchorElement.prototype.click = realClick;
  URL.createObjectURL = realURL;

  // The server says no: its message, next to the file.
  pickFile("big.bin", bytesOf(2 * 1024 * 1024 + 1));
  q("file-send").click();
  await until(() => q("file-error"), "the refusal");
  equal(q("file-error").textContent, "Could not send big.bin: Files can have up to 2 MB", "message for a file too large");
  assert(!q("file-send").disabled && chosenFile().startsWith("big.bin"), "the file is still chosen");

  // Giving up: the request is aborted and nothing comes of it.
  await control("delay_ms=3000");
  before = (await stats()).canceled;
  await fetch("/api/files"); // so that the last request is not the upload before this one
  pickFile("slow.bin", data);
  equal(chosenFile(), "slow.bin · 300 KB", "a new choice takes the place of the old");
  assert(!q("file-error"), "choosing again clears the message");
  q("file-send").click();
  await until(() => q("file-progress"), "the progress of the second file");
  // The form leaves when the click has been handled: wait for the server to have it.
  for (const start = performance.now(); (await stats()).recent.at(-1) !== "POST /api/files" && performance.now() - start < 5000;) await sleep(20);
  q("file-cancel").click();
  assert(!q("file-progress") && !q("file-send").disabled && q("file-cancel").disabled, "after Cancel: ready to send again");
  for (const start = performance.now(); (await stats()).canceled === before && performance.now() - start < 5000;) await sleep(50);
  equal((await stats()).canceled - before, 1, "the server saw the upload being given up");
  assert(!q("file-error"), "a canceled upload is not an error");

  // No answer in the time the client gives (20 s in this application,
  // shortened here by answering its timer early).
  const realTimeout = window.setTimeout;
  window.setTimeout = (fn, ms, ...rest) => realTimeout(fn, ms === 20000 ? 300 : ms, ...rest);
  q("file-send").click();
  await until(() => q("file-error"), "the timeout");
  window.setTimeout = realTimeout;
  equal(q("file-error").textContent, "Could not send slow.bin: no answer after 20000 ms", "message of a timeout");
  for (const start = performance.now(); (await stats()).canceled - before < 2 && performance.now() - start < 5000;) await sleep(50);
  equal((await stats()).canceled - before, 2, "a request that timed out is aborted");
  await control("delay_ms=0");
  equal((await stats()).files, 1, "files on the server at the end");

  navLink("/reports").click();
  await page("Reports");
  navLink("/files").click();
  await page("Files");
  await idle("files-table");
  await quiet();
  equal(rowsOf("files-table").length, 1, "files in the list at the end");
  equal(diag().fetches, 0, "requests in flight after the files");
  equal(diag().callbacks, leakBase.callbacks, "live listeners after sending, canceling and downloading files");

  // ---- Notifications: one request per action, and the bell follows ----
  document.querySelector(".sopro-bell").click();
  await page("Notifications");
  await until(() => qa("notification").length === 5, "the notifications");
  a11y("notifications");
  before = (await stats()).requests;
  qa("notification")[0].querySelector("button").click();
  await until(() => bell() === "Notifications, 2 unread", "the bell after reading one");
  equal((await stats()).requests - before, 1, "requests for marking one as read");
  assert(!qa("notification")[0].querySelector("button"), "a read notification has no action");
  equal(qa("notification").length, 5, "the list keeps its entries");
  q("read-all").click();
  await until(() => bell() === "Notifications", "the bell with nothing unread");
  assert(q("read-all").disabled, "nothing left to mark");

  // ---- Profile: saving updates what the shell shows ----
  navLink("/profile").click();
  await page("Profile");
  {
    // The pages of the account share a layout, which is not built again
    // from one to the other.
    const nav = q("account-nav");
    const link = (text) => [...nav.querySelectorAll("a")].find((a) => a.textContent === text);
    nav.kept = true;
    equal(link("Profile").getAttribute("aria-current"), "page", "the link of the page shown");
    assert(!link("Preferences").hasAttribute("aria-current"), "and only that one");
    link("Preferences").click();
    await page("Preferences");
    assert(q("account-nav") === nav && nav.kept, "the layout stayed from one page of the account to the other");
    equal(link("Preferences").getAttribute("aria-current"), "page", "its links follow");
    a11y("a page inside a layout");
    link("Profile").click();
    await page("Profile");
    assert(q("account-nav") === nav, "and back");
    navLink("/reports").click();
    await page("Reports");
    assert(!q("account-nav"), "outside the account the layout is gone");
    navLink("/profile").click();
    await page("Profile");
  }
  await ready("profile-form");
  assert(q("profile-reset").disabled, "nothing to discard yet");
  type(q("profile-name"), "Ana Souza");
  assert(!q("profile-reset").disabled, "changes can be discarded");
  q("profile-reset").click();
  equal(q("profile-name").value, "Ana Lima", "discarding restores the saved value");
  type(q("profile-phone"), "call me");
  q("profile-form").requestSubmit();
  await until(() => errorOf(q("profile-phone")) !== "", "the server error on the phone");
  a11y("profile rejected by the server");
  type(q("profile-phone"), "+55 81 5550-0199");
  type(q("profile-name"), "Ana Souza");
  q("profile-form").requestSubmit();
  await toast("Your profile was saved");
  equal(document.querySelector(".sopro-user-name").textContent, "Ana Souza", "the user menu follows the profile");

  // ---- A failed load can be retried ----
  await control("fail_next=1");
  navLink("/").click();
  const alert = await ready("load-error").then(() => q("load-error"));
  equal(alert.getAttribute("role"), "alert", "error role");
  a11y("failed load");
  q("retry").click();
  await until(() => qa("stat").length === 4, "the dashboard after retrying");
  equal(qa("stat")[2].querySelector(".ref-stat-value").textContent, "11", "open orders after one was paid");

  // ---- Leaving a page cancels what it was loading ----
  await control("delay_ms=4000"); // held until the page is left, however slow the browser
  before = (await stats()).canceled;
  navLink("/customers").click();
  await page("Customers");
  // The list asks when the screen has been built: wait for the server to have the request.
  for (const start = performance.now(); !String((await stats()).recent.at(-1)).startsWith("GET /api/customers") && performance.now() - start < 5000;) await sleep(20);
  navLink("/reports").click();
  await page("Reports");
  // The server notices a little after the browser gives up: wait for it,
  // and then a moment more, so that a second cancellation would show.
  let canceled = 0;
  for (const start = performance.now(); canceled < 1 && performance.now() - start < 5000;) {
    await sleep(50);
    canceled = (await stats()).canceled - before;
  }
  await sleep(100);
  equal((await stats()).canceled - before, 1, "requests the server saw being canceled");
  await control("delay_ms=0");
  await idle("report-table");
  equal(diag().fetches, 0, "requests in flight");

  // ---- Preferences: three layouts, themes and schemes, remembered ----
  const html = document.documentElement;
  const prefs = () => q("preferences");
  const pick = (value) => prefs().querySelector(`input[type=radio][value="${value}"]`).click();
  navLink("/preferences").click();
  await page("Preferences");
  a11y("layout 1, preferences");
  let aside = document.querySelector("aside.sopro-sidebar");
  assert(rect(aside).right <= rect(document.querySelector("main")).left + 1, "layout 1: sidebar left of the content");
  assert(aside.contains(document.querySelector(".sopro-user-menu")), "layout 1: user menu in the sidebar");
  assert(document.querySelector("header").contains(document.querySelector(".sopro-bell")), "layout 1: bell in the bar");

  pick("2");
  await ready("layout-2");
  await page("Preferences");
  aside = document.querySelector("aside.sopro-sidebar");
  await until(() => rect(aside).width < 80, "layout 2: compact sidebar");
  assert(document.querySelector("header").contains(document.querySelector(".sopro-user-menu")), "layout 2: user menu in the bar");
  equal(navLink("/customers").title, "Customers", "layout 2: compact items keep a tooltip");
  equal(localStorage.getItem("sopro.reference.layout"), "2", "layout remembered");
  a11y("layout 2");

  pick("3");
  await ready("layout-3");
  await page("Preferences");
  const top = document.querySelector("header nav.sopro-nav--horizontal");
  assert(top && rect(top).height > 0, "layout 3: navigation in the bar");
  const links = [...top.querySelectorAll("a")].map(rect);
  assert(links.every((r) => Math.abs(r.top - links[0].top) < 2) && links[1].left > links[0].right - 1, "layout 3: links in a row");
  equal(getComputedStyle(document.querySelector("aside.sopro-sidebar")).display, "none", "layout 3: no sidebar on a wide viewport");
  equal(getComputedStyle(q("menu-button").parentElement).display, "none", "layout 3: no menu button on a wide viewport");
  a11y("layout 3");

  pick("dark");
  equal(html.getAttribute("data-sopro-scheme"), "dark", "dark scheme");
  await a11ySettled("layout 3, dark");
  choose(q("theme"), "contrast");
  await a11ySettled("layout 3, dark, high contrast");
  pick("light");
  await a11ySettled("layout 3, light, high contrast");
  choose(q("theme"), "dense");
  await a11ySettled("layout 3, dense");
  equal(localStorage.getItem("sopro.reference.theme"), "dense", "theme remembered");
  equal(localStorage.getItem("sopro.reference.scheme"), "light", "scheme remembered");
  choose(q("theme"), "default");
  pick("system");
  pick("1");
  await ready("layout-1");

  // ---- Nothing accumulates under repeated navigation and layout changes ----
  await until(() => !document.querySelector(".sopro-toast"), "the toasts to expire").catch(() => sleep(3000));
  await until(() => !document.querySelector(".sopro-toast"), "the toasts to expire");
  await page("Preferences");
  const baseline = diag();
  equal(baseline.fetches, 0, "requests in flight before the cycles");
  const waits = { "/": "Dashboard", "/customers": "Customers", "/orders": "Orders", "/reports": "Reports",
    "/notifications": "Notifications", "/profile": "Profile", "/preferences": "Preferences" };
  const nodes = () => document.getElementsByTagName("*").length;
  const cycles = 6, heaps = []; // with what came before, under the 100 changes of address in 30 s that Safari allows
  let nodesBefore = 0;
  for (let cycle = 0; cycle < cycles; cycle++) {
    if (cycle === 1) nodesBefore = nodes(); // after the first, which fills what is kept on purpose
    for (const [href, name] of Object.entries(waits)) {
      navLink(href).click();
      await page(name);
    }
    for (const n of ["2", "3", "1"]) {
      pick(n);
      await ready("layout-" + n);
      await page("Preferences");
    }
    heaps.push(diag().heap);
  }
  await until(() => diag().fetches === 0, "the last requests to finish");
  equal(diag().callbacks, baseline.callbacks, `live listeners after ${cycles} cycles of 7 pages and 3 layouts`);
  equal(nodes(), nodesBefore, "elements in the page after the cycles");
  // What is held after a collection does not grow with use. It was the same
  // to the byte in every browser when this was written; a request aborted
  // in Safari used to leave 0.4 KB behind, 5 KB in each of these cycles.
  const kb = (bytes) => Math.round(bytes / 1024);
  assert(heaps.at(-1) - heaps[1] < 8 * 1024,
    `the heap does not grow with use: ${kb(heaps[1])} KB after the second cycle, ${kb(heaps.at(-1))} KB after the last (${heaps.map(kb).join(" ")})`);

  // A browser may refuse to change the address (Safari does after a hundred
  // changes in thirty seconds). The application goes on.
  equal(location.pathname, "/preferences", "the address before the browser refuses");
  history.pushState = () => { throw new DOMException("refused", "SecurityError"); };
  navLink("/customers").click();
  await page("Customers");
  equal(location.pathname, "/preferences", "the address the browser refused to change");
  delete history.pushState;
  navLink("/reports").click();
  await page("Reports");
  equal(location.pathname, "/reports", "the address follows again");
  navLink("/preferences").click();
  await page("Preferences");
  assert(window.__marker === 1, "the page was never reloaded");

  // ---- The session ends on the server: back to the login, then back here ----
  await control("expire_sessions=1");
  navLink("/customers").click();
  await ready("login-form");
  await toast("Your session ended");
  equal(location.pathname + location.search, "/login?next=%2Fcustomers", "URL after the session ended");
  assert(!document.querySelector(".sopro-sidebar, .sopro-appbar"), "no shell after the session ended");
  await signIn();
  await page("Customers");
  equal(location.pathname, "/customers", "back where the user was");

  // ---- Six frames: each layout on a phone and on a desktop, by deep link ----
  for (const n of ["1", "2", "3"]) {
    localStorage.setItem("sopro.reference.layout", n);
    const wide = await loadFrame(1280, "/orders/140", "layout-" + n);
    let doc = wide.contentDocument;
    await page("Order SO-1140", doc);
    noOverflow(doc, `layout ${n} at 1280px`);
    a11y(`layout ${n} at 1280px, deep link`, doc);
    wide.remove();

    const narrow = await loadFrame(380, "/customers", "layout-" + n);
    doc = narrow.contentDocument;
    await page("Customers", doc);
    await idle("customers-table", doc);
    noOverflow(doc, `layout ${n} at 380px`);
    fitsIn(doc, 320, `layout ${n} at 380px, squeezed`);
    a11y(`layout ${n} at 380px`, doc);
    if (n !== "2") { // layouts 1 and 3 turn the navigation into a drawer
      const win = narrow.contentWindow;
      const drawer = doc.querySelector("aside.sopro-sidebar");
      const button = q("menu-button", doc);
      equal(win.getComputedStyle(drawer).visibility, "hidden", `layout ${n}: the drawer starts closed`);
      if (n === "3") {
        equal(win.getComputedStyle(doc.querySelector(".sopro-nav--horizontal").parentElement).display, "none",
          "layout 3: the row of links is hidden on a phone");
      }
      button.focus();
      button.click();
      await until(() => win.getComputedStyle(drawer).visibility === "visible", `layout ${n}: the drawer to open`);
      assert(drawer.contains(doc.activeElement), `layout ${n}: focus moves into the drawer`);
      a11y(`layout ${n} at 380px, drawer open`, doc);
      doc.activeElement.dispatchEvent(new win.KeyboardEvent("keydown", { key: "Escape", bubbles: true }));
      await until(() => !drawer.classList.contains("is-open"), `layout ${n}: Escape closes the drawer`);
      assert(doc.activeElement === button, `layout ${n}: focus returns to the menu button`);
      button.click();
      await until(() => drawer.classList.contains("is-open"), `layout ${n}: the drawer to open again`);
      [...drawer.querySelectorAll("a.sopro-nav-item")].find((a) => a.getAttribute("href") === "/orders").click();
      await page("Orders", doc);
      assert(!drawer.classList.contains("is-open"), `layout ${n}: navigating closes the drawer`);
    }
    narrow.remove();
  }
  localStorage.setItem("sopro.reference.layout", "1");

  // ---- Sign out from the user menu, by keyboard ----
  const trigger = document.querySelector(".sopro-user-menu .sopro-dropdown-trigger");
  trigger.focus();
  trigger.click();
  const menu = await until(() => document.querySelector(".sopro-menu"), "the user menu");
  equal(document.activeElement.textContent, "Profile", "focus on the first item");
  key(menu, "ArrowDown");
  key(menu, "ArrowDown");
  equal(document.activeElement.textContent, "Sign out", "arrow keys reach the last item");
  document.activeElement.click();
  await ready("login-form");
  equal(location.pathname + location.search, "/login", "URL after signing out");
  equal((await stats()).sessions, 0, "sessions on the server after signing out");
  history.back();
  await sleep(150);
  await eventually(() => assert(q("login-form") && location.pathname === "/login", "the back button does not bring a page back"));

  // A deep link while signed out keeps the destination for after sign-in.
  const guest = await loadFrame(900, "/orders/140", "login-form");
  equal(guest.contentWindow.location.search, "?next=%2Forders%2F140", "the destination is kept in the URL");
  await signIn(guest.contentDocument);
  await page("Order SO-1140", guest.contentDocument);
  guest.remove();

  a11ySelfTest();
  return { readyMs, a11yRuns: a11yStats.runs, a11yTexts: a11yStats.texts, listeners: baseline.callbacks, heapKB: Math.round(heaps.at(-1) / 1024) };
});
