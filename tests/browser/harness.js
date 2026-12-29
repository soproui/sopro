// Engineering-only test harness. browser_test.go injects it, followed by one
// scenario from scenarios/, into the served index.html. It is never part of
// a built application.
"use strict";

// The tutor opens in the language the browser asks for, and the scenarios
// are written against its English. This runs before the application starts.
try {
  localStorage.setItem("sopro-docs-language", "en");
  // The invitation to install the tutor was answered: the scenarios are
  // about what is under it. Its own scenario asks for it again.
  localStorage.setItem("sopro-docs-install", "later");
} catch (e) { /* no storage: the default is English */ }

const post = (data) =>
  fetch("/__result", { method: "POST", body: JSON.stringify(data) });
// Safari's stack does not include the message, so both are sent.
// The last check that passed is reported too: a crash inside the
// application has no assertion to say where the scenario was.
let lastPassed = "none";
// A window that is covered is not painted: no frame, no animation and no
// change of width arrives, and what fails then says nothing about the code.
let covered = document.hidden;
document.addEventListener("visibilitychange", () => { covered = covered || document.hidden; });
const fail = (err) =>
  post({ ok: false, error: String(err) + ` (last check passed: ${lastPassed})` + (covered ? " (the window was covered or behind another, where the browser does not paint: run it again in sight)" : "") + (err && err.stack ? "\n" + err.stack : "") });
window.addEventListener("error", (e) => fail(e.error || e.message));
// Go waits 120 s for an answer. What waits for something that never comes,
// such as the load of a frame, says before that where it was.
setTimeout(() => fail(new Error("the scenario did not end within 110 s")), 110000);
window.addEventListener("unhandledrejection", (e) => fail(e.reason));

// The page's Content Security Policy: anything it refuses fails the
// scenario, except what policyHolds provokes to see it refused.
//
// Safari reports a refused style attribute whenever a <select> is created,
// by any script, for a style of its own inside the control; the control
// looks and works the same. That report is not the application's, and it
// comes on the select or, when the select is not in the page yet, on the
// document.
const safari = /AppleWebKit/.test(navigator.userAgent) && !/Chrome/.test(navigator.userAgent);
const ofSafari = (e) => safari && e.effectiveDirective === "style-src-attr" &&
  (e.target.nodeType === Node.DOCUMENT_NODE || e.target.tagName === "SELECT");
let refused = null;
const watchPolicy = (doc) =>
  doc.addEventListener("securitypolicyviolation", (e) => {
    if (ofSafari(e)) return;
    if (refused) refused.push(e.effectiveDirective);
    else fail(new Error(`the page's policy refused ${e.blockedURI || "something"} (${e.effectiveDirective}) at ${e.sourceFile}:${e.lineNumber}`));
  });
watchPolicy(document);

const q = (id, root = document) => root.querySelector(`[data-testid="${id}"]`);
const qa = (id, root = document) => [...root.querySelectorAll(`[data-testid="${id}"]`)];
const assert = (cond, msg) => {
  if (!cond) throw new Error("assertion failed: " + msg);
  lastPassed = msg;
};
const equal = (got, want, msg) =>
  assert(got === want, `${msg}: got ${JSON.stringify(got)}, want ${JSON.stringify(want)}`);

// Resolves with the time (ms since navigation start) at which the element
// with the given data-testid appeared in doc.
const ready = (id, doc = document) =>
  new Promise((resolve, reject) => {
    const check = () => {
      if (!q(id, doc)) return false;
      observer.disconnect();
      clearTimeout(timer);
      resolve(performance.now());
      return true;
    };
    const observer = new MutationObserver(check);
    const timer = setTimeout(() => {
      observer.disconnect();
      reject(new Error(`"${id}" did not appear within 20 s`));
    }, 20000);
    observer.observe(doc.documentElement, { childList: true, subtree: true });
    check();
  });

const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));

// Dispatches a keydown on el, as the keyboard would.
const key = (el, name, init = {}) =>
  el.dispatchEvent(new KeyboardEvent("keydown", { key: name, bubbles: true, cancelable: true, ...init }));

// Loads the application in an iframe of the given width and returns it once
// the element with data-testid readyId is mounted. Media queries inside an
// iframe follow its width, so this tests real breakpoints.
const loadAt = (width, readyId) => loadFrame(width, "/plain", readyId);

// Like loadAt, at a given URL: a deep link, as after a reload. Any path
// without extension serves the application, without the harness.
const loadFrame = async (width, url, readyId) => {
  const frame = document.createElement("iframe");
  frame.style.cssText = `width:${width}px;height:700px;border:0`;
  frame.src = url;
  document.body.append(frame);
  // In view: Safari does not run the animations of a frame that is not.
  frame.scrollIntoView();
  await new Promise((resolve) => frame.addEventListener("load", resolve, { once: true }));
  sendFocusEvents(frame.contentWindow);
  watchPolicy(frame.contentDocument);
  await ready(readyId, frame.contentDocument);
  return frame;
};

// Checks that the page has the policy `sopro build` writes and that the
// browser enforces it: an inline script, eval, a style attribute and a call
// to another origin are each tried, and each must be refused.
const policyHolds = async () => {
  const meta = document.querySelector('meta[http-equiv="Content-Security-Policy"]');
  assert(meta && meta.content.includes("script-src 'self' 'wasm-unsafe-eval'"), "the page carries Sopro's policy");
  assert(!/unsafe-inline|'unsafe-eval'/.test(meta.content), "the policy allows no inline code and no eval");
  refused = [];
  const script = document.createElement("script");
  script.textContent = "window.soproInlineRan = true";
  document.head.append(script);
  script.remove();
  let evaluated = false;
  try { evaluated = (0, eval)("true"); } catch { /* refused */ }
  const styled = document.createElement("p");
  document.body.append(styled);
  styled.setAttribute("style", "color: rgb(1, 2, 3)");
  const color = getComputedStyle(styled).color;
  styled.remove();
  const called = await fetch("https://sopro.invalid/").then(() => true, () => false);
  const start = performance.now();
  // Safari refuses the style attribute and does not say so.
  const seen = (name) => refused.some((d) => d.startsWith(name));
  const all = () => seen("script-src") && seen("connect-src") && (safari || seen("style-src"));
  while (!all() && performance.now() - start < 5000) await sleep(20);
  const got = refused.join(", "), reported = all();
  refused = null;
  assert(!window.soproInlineRan, "an inline script does not run");
  assert(!evaluated, "eval does not run");
  assert(color !== "rgb(1, 2, 3)", "a style attribute is not applied");
  assert(!called, "another origin is not called");
  assert(reported, `the browser reports what it refused: ${got}`);
};

// Resolves with the first truthy value of fn, polling; rejects after 5 s.
// A fn that throws is one that is not true yet: what it looks at may be off
// the page for a moment, as while a screen loads again.
const until = async (fn, msg) => {
  const start = performance.now();
  for (;;) {
    let v, failure = "";
    try { v = await fn(); } catch (e) { failure = " (" + e.message + ")"; }
    if (v) return v;
    if (performance.now() - start > 5000) throw new Error("timed out waiting for: " + msg + failure);
    await sleep(20);
  }
};

// Opens every group of a navigation menu that is closed, so that every item
// is on the page to be found.
const openMenu = (doc = document) => {
  for (const group of doc.querySelectorAll('button.sopro-nav-group[aria-expanded="false"]')) group.click();
};

// Runs checks that are true once the page has settled (a transition ended,
// an answer arrived), trying again until they pass; after 5 s, fails with
// the check that did not. To be used in place of a wait of a fixed time,
// which a busy machine does not respect.
const eventually = async (checks) => {
  const start = performance.now();
  for (;;) {
    try { return await checks(); } catch (e) {
      if (performance.now() - start > 5000) throw e;
    }
    await sleep(20);
  }
};

// A headless Firefox never has an active window: focus() and blur() change
// document.activeElement, but no focus event is sent and :focus matches
// nothing. sendFocusEvents makes the two methods send the events the
// browser withholds, so that what the application does on focus and blur
// is still exercised; focusIsReal guards the few checks of what :focus
// looks like, which cannot be made there.
const focusIsReal = () => document.hasFocus();
const sendFocusEvents = (win) => {
  if (win.document.hasFocus() || win.__focusEvents) return;
  win.__focusEvents = true;
  const proto = win.HTMLElement.prototype, focus = proto.focus, blur = proto.blur;
  const send = (el, type, bubbles, relatedTarget) => el.dispatchEvent(new win.FocusEvent(type, { bubbles, relatedTarget }));
  const leave = (el, to) => { send(el, "blur", false, to); send(el, "focusout", true, to); };
  proto.focus = function (...args) {
    const doc = win.document, from = doc.activeElement;
    focus.apply(this, args);
    if (doc.activeElement !== this || from === this) return;
    if (from && from !== doc.body) leave(from, this);
    send(this, "focus", false, from);
    send(this, "focusin", true, from);
  };
  proto.blur = function () {
    const had = win.document.activeElement === this;
    blur.call(this);
    if (had) leave(this, null);
  };
};
sendFocusEvents(window);

// Types into an input as a user would: sets the value and fires "input".
const type = (el, value) => {
  const proto = Object.getPrototypeOf(el);
  Object.getOwnPropertyDescriptor(proto, "value").set.call(el, value);
  el.dispatchEvent(new Event("input", { bubbles: true }));
};

// Runs fn while recording every DOM mutation under root.
const mutationsDuring = (root, fn) => {
  const records = [];
  const observer = new MutationObserver((r) => records.push(...r));
  observer.observe(root, {
    childList: true, subtree: true, characterData: true, attributes: true,
  });
  fn();
  records.push(...observer.takeRecords());
  observer.disconnect();
  return records;
};

// Mean time of fn in microseconds. Only the mean is meaningful: browser
// timers (100 µs in Chrome, 1 ms in Safari) cannot time a single call.
const meanMicros = (n, fn) => {
  const start = performance.now();
  for (let i = 0; i < n; i++) fn(i);
  return ((performance.now() - start) / n) * 1000;
};

// scenario runs an async test body and reports its metrics, or its failure.
//
// A browser may load the page more than once (Firefox on Linux was seen to
// do it, with both copies running at the same time against one server), so
// the server says which load runs the scenario: the first to ask.
const scenario = (body) =>
  fetch("/__start", { method: "POST" })
    .then((r) => r.text(), () => "")
    .then((answer) => answer === "skip" ? null : body()
      .then((metrics) => post({ ok: true, userAgent: navigator.userAgent, metrics })))
    .catch(fail);

// ---- Accessibility audit ----
// Structural checks that can be decided from the DOM and computed styles.
// They do not replace testing with a screen reader; see
// docs/accessibility.md for what is and is not covered.

const parseColor = (text) => {
  let m = text.match(/^rgba?\(([^)]+)\)$/);
  if (m) {
    const p = m[1].split(/[\s,\/]+/).filter(Boolean).map(Number);
    return { r: p[0], g: p[1], b: p[2], a: p.length > 3 ? p[3] : 1 };
  }
  m = text.match(/^color\(srgb ([^)]+)\)$/);
  if (m) {
    const p = m[1].split(/[\s\/]+/).filter(Boolean).map(Number);
    return { r: p[0] * 255, g: p[1] * 255, b: p[2] * 255, a: p.length > 3 ? p[3] : 1 };
  }
  // Chrome reports colors that are being interpolated (a transition between
  // color-mix values) in Oklab.
  m = text.match(/^oklab\(([^)]+)\)$/);
  if (m) {
    const [L, A, B, alpha = 1] = m[1].split(/[\s\/]+/).filter(Boolean).map(Number);
    const l = (L + 0.3963377774 * A + 0.2158037573 * B) ** 3;
    const mm = (L - 0.1055613458 * A - 0.0638541728 * B) ** 3;
    const sv = (L - 0.0894841775 * A - 1.291485548 * B) ** 3;
    const gamma = (c) => 255 * Math.min(1, Math.max(0, c <= 0.0031308 ? 12.92 * c : 1.055 * c ** (1 / 2.4) - 0.055));
    return {
      r: gamma(4.0767416621 * l - 3.3077115913 * mm + 0.2309699292 * sv),
      g: gamma(-1.2684380046 * l + 2.6097574011 * mm - 0.3413193965 * sv),
      b: gamma(-0.0041960863 * l - 0.7034186147 * mm + 1.707614701 * sv),
      a: alpha,
    };
  }
  return null;
};
const over = (top, bottom) => ({
  r: top.r * top.a + bottom.r * (1 - top.a),
  g: top.g * top.a + bottom.g * (1 - top.a),
  b: top.b * top.a + bottom.b * (1 - top.a),
  a: 1,
});
const luminance = ({ r, g, b }) => {
  const f = (c) => ((c /= 255) <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4);
  return 0.2126 * f(r) + 0.7152 * f(g) + 0.0722 * f(b);
};
const contrast = (a, b) => {
  const [hi, lo] = [luminance(a), luminance(b)].sort((x, y) => y - x);
  return (hi + 0.05) / (lo + 0.05);
};
// The color actually painted behind el: its own background over those of
// its ancestors, or {unknown} when an image or an unparsed color is in the way.
const backdrop = (el) => {
  const layers = [];
  for (let n = el; n && n.nodeType === 1; n = n.parentElement) {
    const cs = getComputedStyle(n);
    if (cs.backgroundImage !== "none") return { unknown: cs.backgroundImage };
    const c = parseColor(cs.backgroundColor);
    if (!c) return { unknown: cs.backgroundColor };
    if (c.a > 0) layers.push(c);
    if (c.a === 1) break;
  }
  let color = { r: 255, g: 255, b: 255, a: 1 };
  for (const layer of layers.reverse()) color = over(layer, color);
  return color;
};
const visible = (el) => {
  if (!el.isConnected || el.closest("[hidden], [aria-hidden=true]")) return false;
  const cs = getComputedStyle(el);
  const r = el.getBoundingClientRect();
  return cs.visibility !== "hidden" && cs.display !== "none" && r.width > 0 && r.height > 0;
};
const describe = (el) => {
  const id = el.id ? "#" + el.id : "";
  const cls = typeof el.className === "string" && el.className ? "." + el.className.trim().split(/\s+/).join(".") : "";
  return `<${el.localName}${id}${cls}> "${(el.textContent || "").trim().slice(0, 40)}"`;
};
// Roles whose name may come from their content. Containers such as menu,
// dialog or radiogroup need a name given by the author.
const nameFromContent = /^(button|link|menuitem|tab|switch|checkbox|radio|option|heading|cell|columnheader|rowheader|tooltip)$/;
const accessibleName = (el, doc) => {
  const byIds = (attr) => (el.getAttribute(attr) || "").split(/\s+/).filter(Boolean)
    .map((id) => (doc.getElementById(id) || {}).textContent || "").join(" ").trim();
  return byIds("aria-labelledby") || (el.getAttribute("aria-label") || "").trim() ||
    (el.id && [...doc.querySelectorAll("label")].filter((l) => l.htmlFor === el.id).map((l) => l.textContent).join(" ").trim()) ||
    (el.closest("label") ? el.closest("label").textContent.trim() : "") ||
    (/^(button|a|summary)$/.test(el.localName) || nameFromContent.test(el.getAttribute("role") || "") ? el.textContent.trim() : "") ||
    [...el.querySelectorAll("img[alt]")].map((i) => i.alt).join(" ").trim() ||
    (el.getAttribute("title") || "").trim() || (el.getAttribute("placeholder") || "").trim();
};

const a11yStats = { runs: 0, texts: 0 };

// Returns a list of problems found in doc; empty when it passes.
const a11yProblems = (doc = document) => {
  const problems = [];
  const bad = (rule, el) => problems.push(`${rule}: ${el ? describe(el) : ""}`);
  const all = (selector) => [...doc.querySelectorAll(selector)];
  const shown = (selector) => all(selector).filter(visible);

  if (!doc.documentElement.lang) bad("the document has no lang");
  if (!doc.title.trim()) bad("the document has no title");

  const ids = new Map();
  for (const el of all("[id]")) ids.set(el.id, (ids.get(el.id) || 0) + 1);
  for (const [id, n] of ids) if (n > 1) bad(`id "${id}" is used ${n} times`);

  for (const attr of ["aria-labelledby", "aria-describedby", "aria-controls", "aria-owns"]) {
    for (const el of all(`[${attr}]`)) {
      for (const id of el.getAttribute(attr).split(/\s+/).filter(Boolean)) {
        if (!doc.getElementById(id)) bad(`${attr} points to missing id "${id}"`, el);
      }
    }
  }
  for (const el of all("label[for]")) if (!doc.getElementById(el.htmlFor)) bad("label for a missing control", el);

  const interactive = 'button, a[href], input:not([type=hidden]), select, textarea, summary, ' +
    '[role=button], [role=link], [role=switch], [role=checkbox], [role=menuitem], [role=tab]';
  for (const el of shown(interactive)) {
    if (!accessibleName(el, doc)) bad("control without an accessible name", el);
  }
  for (const el of all("[role=button], [role=link], [role=menuitem], [role=switch], [role=tab]")) {
    if (!/^(button|a|input|summary)$/.test(el.localName) && el.tabIndex < 0) bad("custom control not reachable by keyboard", el);
  }
  for (const el of all("[tabindex]")) if (el.tabIndex > 0) bad("positive tabindex changes the tab order", el);
  for (const el of all("img")) if (!el.hasAttribute("alt")) bad("image without alt", el);
  for (const el of shown("svg")) {
    const hidden = el.closest("[aria-hidden=true]");
    if (!hidden && !(el.getAttribute("role") === "img" && accessibleName(el, doc))) bad("svg neither hidden nor named", el);
  }
  for (const el of shown("dialog, [role=dialog], [role=alertdialog], [role=radiogroup], [role=menu], nav, table")) {
    if (el.localName === "nav" && all("nav").length < 2) continue;
    if (el.localName === "table" && el.querySelector("caption")) continue;
    if (el.localName === "fieldset" && el.querySelector("legend")) continue;
    if (!accessibleName(el, doc) && !(el.localName === "fieldset")) bad("region without an accessible name", el);
  }
  for (const el of shown("fieldset")) if (!el.querySelector("legend") && !accessibleName(el, doc)) bad("fieldset without a legend", el);
  for (const el of shown("th")) if (!el.hasAttribute("scope")) bad("table header without scope", el);
  for (const el of shown("[aria-invalid=true]")) {
    const described = (el.getAttribute("aria-describedby") || "").split(/\s+/).filter(Boolean)
      .some((id) => ((doc.getElementById(id) || {}).textContent || "").trim() !== "");
    if (!described) bad("invalid control without a described error", el);
  }

  // Landmarks and headings describe the page as a whole; a document that
  // only hosts a widget (no <main>) is not held to them.
  const mains = shown("main");
  if (mains.length > 1) bad(`${mains.length} main landmarks`);
  const headings = shown("h1, h2, h3, h4, h5, h6").filter((h) => !h.closest("dialog"));
  if (mains.length === 1) {
    const h1 = headings.filter((h) => h.localName === "h1");
    if (h1.length !== 1) bad(`${h1.length} h1 headings in a page`);
    let last = 0;
    for (const h of headings) {
      const level = Number(h.localName[1]);
      if (last && level > last + 1) bad(`heading level jumps from h${last} to h${level}`, h);
      last = level;
    }
  }

  // Contrast of every piece of visible text against what is painted behind
  // it: 4.5:1, or 3:1 for large text (WCAG 2.2 AA, 1.4.3).
  const walker = doc.createTreeWalker(doc.body, NodeFilter.SHOW_TEXT);
  const seen = new Set();
  for (let node = walker.nextNode(); node; node = walker.nextNode()) {
    const el = node.parentElement;
    if (!node.nodeValue.trim() || seen.has(el) || !visible(el)) continue;
    seen.add(el);
    if (el.closest("[disabled], [aria-disabled=true], option")) continue; // exempt by WCAG
    const cs = getComputedStyle(el);
    if (Number(cs.opacity) < 1 || el.closest('[aria-busy="true"]')) continue; // transient states
    const bg = backdrop(el), fg = parseColor(cs.color);
    a11yStats.texts++;
    if (bg.unknown || !fg) { // never skip silently: an unreadable color is a hole in the audit
      bad(`contrast could not be computed (color ${cs.color}, background ${bg.unknown})`, el);
      continue;
    }
    const size = parseFloat(cs.fontSize), bold = Number(cs.fontWeight) >= 700;
    const need = size >= 24 || (bold && size >= 18.66) ? 3 : 4.5;
    const ratio = contrast(over(fg, bg), bg);
    if (ratio + 0.01 < need) bad(`contrast ${ratio.toFixed(2)}:1 is below ${need}:1 (${cs.color} on ${JSON.stringify(bg)})`, el);
  }
  return problems;
};

// Fails the scenario when doc has accessibility problems. label says where
// in the scenario the check ran.
const a11y = (label, doc = document) => {
  a11yStats.runs++;
  const problems = a11yProblems(doc);
  assert(problems.length === 0, `accessibility at "${label}":\n  ` + problems.join("\n  "));
};

// The same after a change of colors: transitions are given up to three
// seconds to end. A fixed wait is not enough in Safari, which pauses
// transitions of a window that is not being painted while timers go on.
const a11ySettled = async (label, doc = document) => {
  for (const start = performance.now(); performance.now() - start < 3000 && a11yProblems(doc).length > 0;) await sleep(50);
  a11y(label, doc);
};

// Proves the audit can fail: a fragment with one violation of each kind
// must be reported. Without this, a broken rule would pass silently.
const a11ySelfTest = () => {
  const box = document.createElement("div");
  box.innerHTML = `
    <button></button>
    <img src="data:,">
    <input aria-describedby="sopro-no-such-id">
    <span id="sopro-dup"></span><span id="sopro-dup"></span>
    <span role="button">fake</span>
    <p tabindex="3">order</p>
    <p data-style="color: rgb(170, 170, 170); background: rgb(255, 255, 255)">faint</p>
    <p data-style="color: color-mix(in srgb, rgb(255, 255, 255) 80%, rgb(0, 0, 0)); background: #fff">mixed</p>
    <input aria-invalid="true" aria-label="x">
    <table><tr><th>h</th></tr></table>
    <svg width="10" height="10"></svg>`;
  // The page's policy forbids style attributes in markup; set from a script
  // they are allowed.
  for (const el of box.querySelectorAll("[data-style]")) el.style.cssText = el.dataset.style;
  document.body.append(box);
  const found = a11yProblems().join("\n");
  box.remove();
  for (const expected of [
    "control without an accessible name: <button>", "image without alt", 'missing id "sopro-no-such-id"',
    'id "sopro-dup" is used 2 times', "custom control not reachable by keyboard", "positive tabindex",
    'below 4.5:1 (rgb(170, 170, 170)', '"mixed"', "invalid control without a described error",
    "table header without scope", "region without an accessible name: <table>", "svg neither hidden nor named",
  ]) {
    assert(found.includes(expected), `the audit must report "${expected}"; it reported:\n${found}`);
  }
};
