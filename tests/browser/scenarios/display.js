// Cards, lists and small parts: their measures, their keys and where they
// go on a narrow window.
scenario(async () => {
  const readyMs = await ready("card");
  await walk(window, "wide");
  for (const width of [900, 360]) {
    const frame = await loadFrame(width, "/", "card");
    await walk(frame.contentWindow, width + "px");
    frame.remove();
  }
  return { readyMs };
});

async function walk(w, size) {
  const document = w.document, innerWidth = w.innerWidth, location = w.location;
  const q = (id) => document.querySelector(`[data-testid="${id}"]`);
  const box = (el) => el.getBoundingClientRect();
  const near = (a, b) => Math.abs(a - b) <= 1;
  const press = (el, name) => el.dispatchEvent(new w.KeyboardEvent("keydown", { key: name, bubbles: true, cancelable: true }));
  a11y("the page, " + size, document);
  const card = q("card"), head = card.querySelector(".sopro-card-head"), foot = card.querySelector(".sopro-card-foot");
  const toggle = card.querySelector(".sopro-card-toggle"), values = card.querySelector(".sopro-kv");
  const narrow = innerWidth < 768;

  // ---- A card with its bands ----
  equal(visible(toggle), narrow, "the button is there only when narrow");
  if (narrow) {
    assert(!visible(values) && !visible(foot), "it starts closed");
    assert(near(box(card).bottom, box(head).bottom + 1), "as tall as its header");
    const at = document.elementFromPoint(box(head).left + 60, box(head).top + 6);
    assert(at === toggle, "the whole header answers: " + describe(at));
    toggle.click();
  }
  assert(visible(values) && visible(foot), "open");
  assert(near(box(head).left, box(card).left + 1) && near(box(head).right, box(card).right - 1), "the header reaches the edges");
  assert(near(box(foot).bottom, box(card).bottom - 1) && near(box(head).top, box(card).top + 1), "and so does the footer, below");
  assert(near(box(values).left, box(head.querySelector(".sopro-card-icon")).left), "the content lines up with the header");
  q("edit").click();
  equal(q("pressed").textContent, "1", "the action of a header is pressed on its own");
  assert(visible(values), "and does not close the card");

  // ---- A list from edge to edge ----
  const faces = [...q("list").querySelectorAll(".sopro-list-face")];
  assert(near(box(faces[2]).left, box(q("flush")).left + 1) && near(box(faces[2]).right, box(q("flush")).right - 1), "the lines reach the edges");
  assert(faces.every((f) => box(f).height >= 44), "tall enough for a finger");
  faces[0].click();
  equal(q("pressed").textContent, "2", "an item is pressed");
  faces[1].click();
  equal(q("went").textContent, "/bia", "a link goes through the application");
  q("link").click();
  equal(q("went").textContent, "/orders", "and so does a card");
  equal(location.pathname, "/", "without loading the page");
  const lines = [...q("link").children].map(box);
  assert(near(lines[1].top - lines[0].bottom, 4), "Gap stacks what is in a card: " + (lines[1].top - lines[0].bottom));
  q("press").focus();
  press(q("press"), "Enter");
  press(q("press"), " ");
  equal(q("pressed").textContent, "4", "a card pressed with the keyboard");

  // ---- One of a few ----
  const radios = [...q("period").querySelectorAll("input")], options = radios.map((r) => r.parentElement);
  assert(near(box(options[0]).right, box(options[1]).left + 1), "joined");
  assert(document.elementFromPoint(box(options[1]).left + 8, box(options[1]).top + 8) === radios[1], "the option answers");
  radios[1].click();
  equal(q("chosen").textContent, "week", "chosen");
  await until(() => getComputedStyle(options[1]).backgroundColor !== getComputedStyle(options[0]).backgroundColor, "and drawn so");

  // ---- The rest ----
  const bar = document.querySelector(".sopro-progress");
  assert(bar.classList.contains("sopro-progress--danger"), "over the limit");
  const mark = q("alert").querySelector(".sopro-alert-mark"), title = q("alert").querySelector(".sopro-alert-title");
  assert(box(mark).right < box(title).left && box(mark).top < box(title).bottom, "the icon is beside the title");
  const find = q("find"), clear = find.parentElement.querySelector("button");
  assert(near(box(find.parentElement).width, 200), "the width asked for: " + box(find.parentElement).width);
  assert(box(clear).top >= box(find).top && box(clear).bottom <= box(find).bottom, "the button is inside the box");
  clear.click();
  assert(find.value === "" && !visible(clear) && document.activeElement === find, "emptied");
  assert(near(box(q("block")).width, box(card).width), "a button of the whole width");
  assert(parseFloat(getComputedStyle(q("small")).fontSize) <= 14, "a small heading");
  assert(document.documentElement.scrollWidth <= document.documentElement.clientWidth, "nothing is wider than the page");
  document.documentElement.dataset.soproScheme = "dark";
  await a11ySettled("in the dark, " + size, document);
}
