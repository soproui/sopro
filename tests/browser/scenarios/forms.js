// The dialogs and the fields whose behavior is the browser's.
scenario(async () => {
  const readyMs = await ready("create");
  const say = (name) => document.documentElement.dispatchEvent(new Event(name));
  const shown = () => document.querySelector("dialog[open]");
  const button = (text, root = document) => [...root.querySelectorAll("button")].find((b) => b.textContent === text);
  const active = () => document.activeElement;
  // What Escape does: the browser asks, and closes when nobody objects.
  const escape = (dialog) => {
    if (dialog.dispatchEvent(new Event("cancel", { cancelable: true }))) dialog.close();
  };
  const press = (el, name) => el.dispatchEvent(new KeyboardEvent("keydown", { key: name, bubbles: true, cancelable: true }));
  a11y("the page");

  // ---- A form in a dialog ----
  q("create").focus();
  q("create").click();
  let dialog = shown();
  const name = dialog.querySelector("input");
  assert(dialog.matches(":modal"), "it is modal");
  assert(active() === name, "the focus is on the first field, not on the close button: " + describe(active()));
  await a11ySettled("a form in a dialog");
  button("Save", dialog).click();
  equal(dialog.querySelector(".sopro-field-error").textContent, "Enter a name", "the button outside the form submits it");
  type(name, "Ana");
  button("Save", dialog).click();
  const save = button("Save", dialog);
  assert(save.disabled && save.getAttribute("aria-busy") === "true" && visible(save.querySelector(".sopro-spinner").parentElement), "busy");
  assert(getComputedStyle(save.querySelector(".sopro-spinner")).display !== "none", "with its spinner in view");
  escape(dialog);
  dialog.click();
  assert(shown() === dialog, "nothing closes it while it is sent");
  say("answer-error");
  await until(() => dialog.querySelector(".sopro-form-error").textContent === "Refused", "the message is in the dialog");
  assert(!save.disabled && getComputedStyle(save.querySelector(".sopro-spinner")).display === "none", "and it can be sent again");
  await a11ySettled("a refused form in a dialog");

  // ---- A message over it ----
  say("say");
  const region = document.querySelector(".sopro-toasts");
  await until(() => region.matches(":popover-open"), "the message is over the dialog");
  assert(visible(region.querySelector(".sopro-toast")), "and in view");
  equal(getComputedStyle(region).backgroundColor, "rgba(0, 0, 0, 0)", "with nothing drawn around it");

  dialog.querySelector("form").requestSubmit(); // Enter in the field
  say("answer-ok");
  await until(() => !shown(), "it closes");
  assert(active() === q("create"), "the focus goes back: " + describe(active()));
  q("create").click();
  equal(shown().querySelector("input").value, "", "it opens clean");
  equal(shown().querySelector(".sopro-form-error").hidden, true, "without the message");
  escape(shown());
  await until(() => !shown(), "Escape gives up");

  // ---- Typing the name ----
  q("delete").click();
  dialog = shown();
  assert(active() === dialog.querySelector("input"), "the name is asked for: " + describe(active()));
  assert(button("Delete it", dialog).disabled, "and nothing is deleted before");
  await a11ySettled("a name to type");
  type(active(), "example.com");
  active().form.requestSubmit();
  assert(button("Delete it", dialog).disabled && shown() === dialog, "it waits");
  say("answer-error");
  equal(dialog.querySelector("[role=alert]").textContent, "Refused", "the refusal");
  button("Delete it", dialog).click();
  say("answer-ok");
  await until(() => !shown(), "it closes");

  // ---- One that stays ----
  q("wait").click();
  dialog = shown();
  equal(Math.round(dialog.getBoundingClientRect().width), Math.min(400, innerWidth - 32), "its width");
  assert(!dialog.querySelector("button"), "no button closes it");
  escape(dialog);
  dialog.click();
  assert(shown() === dialog, "nor Escape, nor the backdrop");
  dialog.close(); // a browser that insists
  await until(() => shown() && shown().matches(":modal"), "it comes back");
  await a11ySettled("a dialog that stays");
  say("let-go");
  await until(() => !shown(), "the application closes it");

  // ---- Fields ----
  const password = q("password");
  type(password, "secret");
  password.focus();
  password.setSelectionRange(3, 3);
  const eye = password.parentElement.querySelector("button");
  const down = new MouseEvent("mousedown", { bubbles: true, cancelable: true });
  eye.dispatchEvent(down);
  eye.click();
  assert(down.defaultPrevented && active() === password, "the focus stays in the password");
  equal([password.type, password.value, password.selectionStart].join(), "text,secret,3", "it is shown, with the caret where it was");
  equal(eye.getAttribute("aria-pressed"), "true", "and the button says so");
  await a11ySettled("a password in view");
  eye.click();
  equal(password.type, "password", "hidden again");

  equal(q("limit").value, "", "a value that is shown empty");
  type(q("limit"), "12");
  equal(q("limit-value").textContent, "12", "a number");
  type(q("limit"), "");
  q("limit").focus();
  q("limit").blur();
  equal(q("limit").value + "|" + q("limit-value").textContent, "|0", "empty again");

  q("folders").focus();
  type(q("folders"), "/var");
  assert(!press(q("folders"), "Enter"), "Enter is not of the form");
  type(q("folders"), "/tmp");
  q("folders").blur();
  equal([...document.querySelectorAll(".sopro-combo .sopro-chip")].map((c) => c.textContent).join(), "/var,/tmp", "what was typed");

  q("dns").focus();
  type(q("dns"), "10.0.0.1");
  q("dns").blur();
  equal(q("dns-value").textContent, "10.0.0.1", "an address of the user's");
  assert(!document.querySelector(".sopro-combo-list.is-open"), "with no list left open");

  equal(q("city").value, "", "the options have not arrived");
  q("cities").click();
  equal(q("city").value, "sp", "the field kept its value");

  // ---- A tree that changes ----
  const items = () => [...q("tree").querySelectorAll("[role=treeitem]")].filter(visible);
  items()[0].focus();
  press(items()[0], "ArrowRight");
  await until(() => items().length === 2, "it opens");
  equal(active().dataset.id, "docs", "with the focus on it");
  say("more-nodes");
  await until(() => items().length === 3, "one more, and what was open is open: " + items().length);
  equal(active().dataset.id, "docs", "the focus stays on its item: " + describe(active()));

  // ---- Beside the page ----
  const wide = innerWidth >= 640;
  q("order").focus();
  q("order").click();
  dialog = shown();
  equal(dialog.matches(":modal"), !wide, "over the page only when it is narrow");
  if (wide) {
    assert(active() === q("order"), "the focus stays");
    const box = dialog.getBoundingClientRect(), page = q("order").getBoundingClientRect();
    assert(box.left > page.right && Math.round(box.width) === 200, "it is a column: " + JSON.stringify(box));
    assert(getComputedStyle(document.documentElement).overflow !== "hidden", "and the page scrolls");
  }
  await a11ySettled("a drawer beside the page");
  dialog.querySelector("button").click();
  assert(!shown(), "its button closes it");
  assert(active() === q("order"), "and the focus is where it was: " + describe(active()));
  return { readyMs };
});
