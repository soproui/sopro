// The start of an application as its user sees it: the tutor with its
// splash screen, on a host that the scenario tells how to send it.
scenario(async () => {
  const host = (mode) => fetch("/__mode?set=" + mode).then((r) => r.text());
  const asked = () => fetch("/__mode").then((r) => r.text()).then(Number);
  // A frame whose start is watched from the first moment the page exists.
  const open = async (url) => {
    const frame = document.createElement("iframe");
    frame.style.cssText = "width:1000px;height:600px;border:0";
    frame.src = url;
    document.body.append(frame);
    frame.scrollIntoView();
    await new Promise((resolve) => frame.addEventListener("load", resolve, { once: true }));
    watchPolicy(frame.contentDocument);
    return frame;
  };
  // What the page said about its start, as it changed.
  const watch = (d) => {
    const seen = { states: [], percents: [], statuses: [], events: [] };
    const note = () => {
      const splash = d.querySelector("[data-sopro-splash]");
      const state = d.documentElement.dataset.soproBoot;
      if (state && seen.states.at(-1) !== state) seen.states.push(state);
      if (!splash) return;
      const p = splash.dataset.progress;
      if (p !== undefined && seen.percents.at(-1) !== +p) seen.percents.push(+p);
      const status = splash.querySelector("[data-sopro-status]").textContent;
      if (status && seen.statuses.at(-1) !== status) seen.statuses.push(status);
    };
    d.addEventListener("sopro:boot", (e) => { seen.events.push(e.detail); note(); });
    const timer = setInterval(note, 4);
    note();
    return { seen, stop: () => clearInterval(timer) };
  };
  const state = (d) => d.documentElement.dataset.soproBoot;

  // ---- Sent slowly: the progress is that of the bytes, and the splash leaves when the page is there ----
  localStorage.setItem("sopro-docs-language", "pt-BR");
  await host("slow");
  let f = await open("/app/");
  let d = f.contentDocument, w = f.contentWindow;
  let splash = d.querySelector("[data-sopro-splash]");
  assert(splash, "the splash is in the page before the application");
  equal(splash.getAttribute("role"), "status", "it is a status for who cannot see it");
  equal(w.getComputedStyle(splash).position, "fixed", "and covers the page");
  assert(splash.querySelector("img").complete && splash.querySelector("img").naturalWidth > 0, "with the logo of the application");
  let { seen, stop } = watch(d);
  await until(() => state(d) === "ready", "the application becomes ready");
  stop();
  assert(q("page-title", d), "ready means the page is there");
  equal(seen.states.join(), "loading,starting,ready", "the steps of the start, in order");
  assert(seen.percents.length >= 4, "the progress was seen arriving: " + seen.percents);
  assert(seen.percents.every((p, i) => p >= 0 && p <= 100 && (i === 0 || p > seen.percents[i - 1])), "it only grows, up to 100: " + seen.percents);
  const total = seen.events.at(-1).total;
  assert(total > 1000000 && seen.events.every((e) => e.total === total && e.loaded <= total), "the events say bytes, of a total the build wrote: " + total);
  assert(seen.events.some((e) => e.state === "loading" && e.loaded > 0 && e.loaded < total), "some of them on the way");
  equal(seen.statuses[0], "Carregando…", "the texts are in the language the reader chose, before any WebAssembly: " + seen.statuses);
  assert(seen.statuses.includes("Iniciando…"), "and follow the steps: " + seen.statuses);
  await until(() => !d.querySelector("[data-sopro-splash]"), "the splash is taken out of the page");
  equal(d.documentElement.style.getPropertyValue("--sopro-load-progress"), "1", "the page keeps how the start ended");
  f.remove();

  // ---- A percentage shown is one of the bar ----
  f = await open("/app/");
  d = f.contentDocument; w = f.contentWindow;
  splash = d.querySelector("[data-sopro-splash]");
  await until(() => !splash.isConnected || +splash.dataset.progress > 20, "some progress");
  if (splash.isConnected && splash.dataset.state === "loading") {
    const p = +splash.dataset.progress;
    const bar = splash.querySelector("[data-sopro-bar]"), fill = bar.firstElementChild;
    assert(Math.abs(+bar.getAttribute("aria-valuenow") - p) <= 8, "the bar says its value to who cannot see it");
    assert(/^\d+%$/.test(splash.querySelector("[data-sopro-percent]").textContent), "the number is shown");
    assert(bar.getAttribute("aria-label"), "the bar has a name");
    const part = fill.getBoundingClientRect().width / bar.getBoundingClientRect().width;
    assert(part > 0.1 && part <= 1, "and the bar is filled by it: " + part);
    a11y("the splash while the application loads", d);
  }
  await until(() => state(d) === "ready", "ready again");
  f.remove();
  localStorage.setItem("sopro-docs-language", "en");

  // ---- Refused by the host: the splash says so and waits for the reader ----
  await host("refuse");
  f = await open("/app/");
  d = f.contentDocument; w = f.contentWindow;
  await until(() => state(d) === "failed", "the start fails");
  splash = d.querySelector("[data-sopro-splash]");
  equal(splash.dataset.state, "failed", "the splash is told");
  const status = splash.querySelector("[data-sopro-status]"), retry = splash.querySelector("[data-sopro-retry]");
  equal(status.textContent, "The application could not be loaded.", "and says it in words");
  assert(status.getBoundingClientRect().width > 50, "which are on the screen");
  assert(!retry.hidden && retry.getBoundingClientRect().width > 20 && retry.textContent === "Try again", "with a way to try again");
  if (focusIsReal()) assert(d.activeElement === retry, "which has the focus");
  assert(w.getComputedStyle(splash.querySelector("[data-sopro-bar]")).display === "none", "the bar is gone: nothing is arriving");
  assert(!splash.dataset.progress && !d.documentElement.style.getPropertyValue("--sopro-load-progress"), "and no progress is claimed");
  a11y("the splash after a failure", d);
  // A browser may have asked twice already: once for the preload of the
  // page and once for the start, when it does not reuse a refusal.
  const first = await asked();
  await sleep(600);
  equal(await asked(), first, "the page does not try again by itself");
  retry.click();
  await until(() => state(d) === "failed" && d.querySelector("[data-sopro-retry]") && !d.querySelector("[data-sopro-retry]").hidden, "trying again while the host still refuses fails again");
  await sleep(300);
  equal(await asked(), first + 1, "one attempt for one click");

  // The host is back: the same page, without a reload, goes on.
  await host("ok");
  w.__marker = 1;
  retry.click();
  await until(() => state(d) === "ready" && q("page-title", d), "after the host is back, trying again starts the application");
  equal(w.__marker, 1, "in the same page");
  await until(() => !d.querySelector("[data-sopro-splash]"), "and the splash leaves");
  f.remove();

  // ---- Something that is not the application ----
  await host("garbage");
  f = await open("/app/");
  d = f.contentDocument;
  await until(() => state(d) === "failed", "what is not an application fails to start");
  equal(d.querySelector("[data-sopro-status]").textContent, "The application could not be loaded.", "and the reader is told");
  f.remove();

  // ---- A host that does not say what the file is: the slower way still works ----
  await host("plain");
  f = await open("/app/");
  d = f.contentDocument;
  await until(() => state(d) === "ready" && q("page-title", d), "an application sent without its type starts all the same");
  await until(() => !d.querySelector("[data-sopro-splash]"), "and its splash leaves");
  f.remove();
  await host("ok");
});
