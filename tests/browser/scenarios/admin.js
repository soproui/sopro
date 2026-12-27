// Helpers that work on the top document or on an iframe's document.
const navLink = (href, doc = document) =>
  [...doc.querySelectorAll("a.sopro-nav-item")].find((a) => a.getAttribute("href") === href);
const title = (doc = document) => q("page-title", doc).textContent;
const rect = (el) => el.getBoundingClientRect();
const style = (el) => el.ownerDocument.defaultView.getComputedStyle(el);
const close = (a, b, tolerance = 1) => Math.abs(a - b) <= tolerance;
const callbacks = () => {
  q("diag").click();
  return Number(q("diag").textContent.replace("callbacks=", ""));
};

scenario(async () => {
  const readyMs = await ready("page-title");
  a11y("layout 1, light scheme");
  window.__marker = 1; // survives only if the page is never reloaded
  const html = document.documentElement;
  const one = (selector) => {
    const all = document.querySelectorAll(selector);
    equal(all.length, 1, `number of "${selector}"`);
    return all[0];
  };

  // ---- Layout 1: sidebar left, user menu at its bottom, bell in the bar ----
  let aside = one("aside.sopro-sidebar"), main = one("main"), header = one("header.sopro-appbar");
  one('nav[aria-label="Main"]');
  assert(rect(aside).right <= rect(main).left, "layout 1: sidebar is left of the content");
  assert(aside.contains(one(".sopro-user-menu")), "layout 1: user menu is in the sidebar");
  assert(header.contains(one(".sopro-bell")), "layout 1: bell is in the app bar");
  assert(close(rect(aside).width, 210), "sidebar is 210px wide");
  assert(close(rect(aside).height, innerHeight), "sidebar fills the viewport height");

  // ---- Navigation: local, no request, no reload ----
  const requests = performance.getEntriesByType("resource").length;
  navLink("/customers").click();
  equal(title(), "Customers", "page after navigating");
  equal(navLink("/customers").getAttribute("aria-current"), "page", "aria-current on the active item");
  assert(!navLink("/").hasAttribute("aria-current"), "aria-current removed from the previous item");
  equal(location.pathname, "/", "URL is untouched (no router yet)");
  equal(performance.getEntriesByType("resource").length, requests, "requests after navigating");
  const crumbs = one("nav.sopro-breadcrumb");
  equal(crumbs.textContent, "DashboardCustomers", "breadcrumb trail");
  equal(crumbs.querySelector("[aria-current]").textContent, "Customers", "breadcrumb current page");
  crumbs.querySelector("a").click();
  equal(title(), "Dashboard", "page after the breadcrumb link");

  // ---- Collapse to icons; labels stay in the accessibility tree ----
  q("menu-button").click();
  await until(() => rect(aside).width < 80, "the sidebar to collapse to icons"); // however long the transition takes
  const label = navLink("/customers").querySelector(".sopro-nav-label");
  assert(rect(label).width <= 1 && label.textContent === "Customers", "label is visually hidden, not removed");
  equal(navLink("/customers").title, "Customers", "collapsed item has a tooltip");
  q("menu-button").click();
  await eventually(() => assert(close(rect(aside).width, 210), "sidebar expanded again"));

  // ---- User menu: keyboard and focus ----
  const trigger = one(".sopro-user-menu .sopro-dropdown-trigger");
  trigger.focus();
  trigger.click();
  let menu = one('[role="menu"]');
  equal(trigger.getAttribute("aria-expanded"), "true", "aria-expanded while open");
  assert(document.activeElement === q("menu-profile"), "focus moved to the first menu item");
  assert(rect(menu).bottom <= rect(trigger).top && rect(menu).top >= 0, "menu opens upwards, inside the viewport");
  key(document.activeElement, "ArrowDown");
  assert(document.activeElement === q("menu-signout"), "ArrowDown moves to the next item");
  key(document.activeElement, "Escape");
  assert(!document.querySelector('[role="menu"]'), "Escape closes the menu");
  assert(document.activeElement === trigger, "focus returned to the trigger");
  trigger.click();
  q("menu-profile").click();
  equal(title(), "Profile", "menu item action ran");
  assert(!document.querySelector('[role="menu"]'), "menu closed after selecting");
  trigger.click();
  main.click();
  assert(!document.querySelector('[role="menu"]'), "outside click closes the menu");
  navLink("/").click();

  // ---- Notification bell ----
  const bell = one(".sopro-bell");
  equal(bell.getAttribute("aria-label"), "Notifications, 3 unread", "bell label");
  q("notify").click();
  equal(bell.querySelector(".sopro-bell-count").textContent, "4", "badge follows the count");
  bell.click();
  assert(!bell.querySelector(".sopro-bell-count"), "badge hidden at zero");
  equal(bell.getAttribute("aria-label"), "Notifications", "bell label at zero");

  // ---- Theme at runtime: only CSS custom properties change ----
  const primaryButton = q("open-dialog"), card = q("appearance");
  equal(style(html).backgroundColor, "rgb(246, 248, 250)", "light background");
  q("scheme-dark").click();
  equal(style(html).backgroundColor, "rgb(13, 17, 23)", "dark background");
  equal(style(card).backgroundColor, "rgb(22, 27, 34)", "dark surface");
  await a11ySettled("layout 1, dark scheme");
  q("scheme-system").click();
  equal(style(html).backgroundColor,
    matchMedia("(prefers-color-scheme: dark)").matches ? "rgb(13, 17, 23)" : "rgb(246, 248, 250)",
    "system scheme follows the OS");
  q("scheme-light").click();
  // Colors have a transition: they are checked when it has ended.
  await eventually(() => equal(style(primaryButton).backgroundColor, "rgb(0, 114, 110)", "default primary"));
  q("primary-indigo").click();
  await eventually(() => {
    equal(style(primaryButton).backgroundColor, "rgb(79, 70, 229)", "primary changed");
    equal(getComputedStyle(navLink("/"), "::before").backgroundColor, "rgb(79, 70, 229)", "the mark of the active nav item follows the primary");
    assert(style(navLink("/")).color !== "rgb(0, 106, 102)", "and so does its text, in the shade that is read");
  });
  await a11ySettled("indigo primary");
  q("primary-default").click();
  await eventually(() => {
    equal(style(primaryButton).backgroundColor, "rgb(0, 114, 110)", "primary restored");
    equal(style(navLink("/")).backgroundColor, "rgb(223, 245, 242)", "and the tint of the active nav item with it, when its transition ends");
  });
  q("radius-0").click();
  equal(style(card).borderTopLeftRadius, "0px", "square corners");
  q("radius-16").click();
  equal(style(card).borderTopLeftRadius, "24px", "round corners (large radius derives from the token)");
  q("radius-default").click();
  equal(style(card).borderTopLeftRadius, "6px", "default corners");
  q("density-compact").click();
  assert(close(rect(primaryButton).height, 32, 0.1), "compact control height");
  q("density-comfortable").click();
  assert(close(rect(primaryButton).height, 44, 0.1), "comfortable control height");
  q("density-standard").click();
  assert(close(rect(primaryButton).height, 36, 0.1), "standard control height");
  // Back to the density of the device, from each of the three: the same
  // theme is changed and applied again, and nothing of the density it had
  // stays in the document. The other tokens of the theme stay.
  const fromDevice = matchMedia("(pointer: coarse)").matches ? 44 : 36;
  const rootStyle = () => document.documentElement.getAttribute("style") || "";
  q("primary-indigo").click();
  for (const [name, height] of [["compact", 32], ["standard", 36], ["comfortable", 44]]) {
    q("density-" + name).click();
    assert(close(rect(primaryButton).height, height, 0.1), `${name} control height, before going back`);
    assert(/--sopro-density/.test(rootStyle()), `${name} is written on the document`);
    q("density-auto").click();
    assert(close(rect(primaryButton).height, fromDevice, 0.1), `after ${name}, the automatic density is the one of the device: ${rect(primaryButton).height}`);
    assert(!/--sopro-density|--sopro-control-base/.test(rootStyle()), `after ${name}, no density is left on the document: ${rootStyle()}`);
    assert(/--sopro-primary:\s*#4f46e5/.test(rootStyle()), `and the color of the theme stays: ${rootStyle()}`);
  }
  q("primary-default").click();
  await eventually(() => equal(style(primaryButton).backgroundColor, "rgb(0, 114, 110)", "primary restored after the densities"));
  assert(!/--sopro-(density|control-base|primary|radius)/.test(rootStyle()), "a theme with nothing left writes nothing: " + rootStyle());
  equal(window.__marker, 1, "page was never reloaded");

  // ---- Dialog: modal, labelled, focus in and back ----
  const dialog = one("dialog.sopro-dialog");
  primaryButton.focus();
  primaryButton.click();
  assert(dialog.open && dialog.matches(":modal"), "dialog is open as a modal");
  assert(dialog.contains(document.activeElement), "focus moved into the dialog");
  equal(document.getElementById(dialog.getAttribute("aria-labelledby")).textContent, "Confirm action",
    "dialog is labelled by its title");
  equal(style(html).overflow, "hidden", "page scroll is locked");
  a11y("dialog open");
  q("dialog-cancel").click();
  assert(!dialog.open && !q("dialog-cancel"), "dialog closed and its content unmounted");
  assert(document.activeElement === primaryButton, "focus returned to the opener");
  primaryButton.click();
  dialog.close(); // what the browser does on Escape
  await sleep(50);
  primaryButton.click();
  assert(dialog.open && q("dialog-confirm"), "state stayed in sync after a native close");
  q("dialog-confirm").click();
  assert(!dialog.open, "dialog closed by its action");

  // ---- Layout 2: compact sidebar, user menu and bell in the bar ----
  q("layout-2").click();
  aside = one("aside.sopro-sidebar"), main = one("main"), header = one("header.sopro-appbar");
  assert(rect(aside).width < 80, "layout 2: sidebar is compact");
  assert(header.contains(one(".sopro-user-menu")) && header.contains(one(".sopro-bell")),
    "layout 2: user menu and bell are in the app bar");
  equal(title(), "Dashboard", "content survived the layout change");
  one(".sopro-user-menu .sopro-dropdown-trigger").click();
  menu = one('[role="menu"]');
  assert(rect(menu).right <= innerWidth && rect(menu).top >= rect(one(".sopro-user-menu .sopro-dropdown-trigger")).bottom - 1,
    "layout 2: menu opens below its button in the bar, inside the viewport");
  key(document.activeElement, "Escape");

  // ---- Layout 3: sidebar on the right ----
  q("layout-3").click();
  aside = one("aside.sopro-sidebar"), main = one("main"), header = one("header.sopro-appbar");
  assert(rect(aside).left >= rect(main).right, "layout 3: sidebar is right of the content");
  assert(header.contains(q("menu-button")), "layout 3: menu button is in the app bar");
  assert(html.scrollWidth <= innerWidth, "no horizontal overflow on desktop");

  // ---- No leaks across layout and route changes ----
  const before = callbacks(), nodesBefore = document.querySelectorAll("*").length;
  const cycles = 30;
  const start = performance.now();
  for (let i = 0; i < cycles; i++) {
    for (const n of [1, 2, 3]) {
      q(`layout-${n}`).click();
      navLink("/customers").click();
      navLink("/revenue").click();
      navLink("/").click();
    }
  }
  const cycleMs = (performance.now() - start) / cycles;
  equal(callbacks(), before, "live callbacks after layout and route cycles");
  equal(document.querySelectorAll("*").length, nodesBefore, "DOM size after layout and route cycles");

  // ---- Mobile: the sidebar becomes a drawer ----
  const width = 400;
  const frame = await loadAt(width, "page-title");
  const doc = frame.contentDocument;
  const drawerChecks = async (side) => {
    const drawer = doc.querySelector("aside.sopro-sidebar");
    const backdrop = doc.querySelector(".sopro-backdrop");
    const button = q("menu-button", doc);
    // The layout viewport excludes the vertical scrollbar, which comes and
    // goes as the open drawer locks page scroll.
    const vw = () => doc.documentElement.clientWidth;
    const hidden = () => style(drawer).visibility === "hidden" &&
      (rect(drawer).right <= 0 || rect(drawer).left >= vw());
    assert(hidden(), `${side}: drawer starts off-canvas and hidden (visibility ${style(drawer).visibility}, left ${rect(drawer).left}, right ${rect(drawer).right})`);
    assert(doc.documentElement.scrollWidth <= vw(), `${side}: no horizontal overflow on mobile`);

    // The drawer slides in and out: each step waits for the slide to end,
    // however long it takes, and not for a time that it usually takes.
    const shown = () => rect(drawer).left >= 0 && rect(drawer).right <= vw() &&
      (side === "left" ? close(rect(drawer).left, 0) : close(rect(drawer).right, vw()));
    button.focus();
    button.click();
    await until(shown, `${side}: open drawer is on screen`);
    equal(style(backdrop).display, "block", `${side}: backdrop`);
    assert(drawer.contains(doc.activeElement), `${side}: focus moved into the drawer`);
    if (side === "left") assert(close(rect(drawer).left, 0), "left drawer is at the left edge");
    else assert(close(rect(drawer).right, vw()), "right drawer is at the right edge");

    key(doc.activeElement, "Escape");
    await until(hidden, `${side}: Escape closes the drawer`);
    assert(doc.activeElement === button, `${side}: focus returned to the menu button`);

    button.click();
    await until(shown, `${side}: the drawer opens again`);
    navLink("/customers", doc).click();
    await until(() => title(doc) === "Customers", `${side}: navigated from the drawer`);
    await until(hidden, `${side}: navigating closes the drawer`);

    button.click();
    await until(shown, `${side}: the drawer opens a third time`);
    backdrop.click();
    await until(hidden, `${side}: the backdrop closes the drawer`); // however long the slide takes

    button.click();
    await until(shown, `${side}: the drawer opens before going home`);
    navLink("/", doc).click();
    await until(() => title(doc) === "Dashboard" && hidden(), `${side}: back at the dashboard with the drawer closed`);
  };
  await drawerChecks("left");
  q("layout-3", doc).click();
  await drawerChecks("right");
  frame.remove();

  return { readyMs, cycles, cycleMs };
});
