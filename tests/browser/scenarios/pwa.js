// The tutor as an installed application: its service worker keeps a whole
// build, opens it without a network and replaces it with a newer one, on a
// host that the scenario tells what to send.
scenario(async () => {
  const host = (mode) => fetch("/__mode?set=" + mode).then((r) => r.text());
  const asked = () => fetch("/__mode").then((r) => r.text()).then(Number);
  const open = async (url) => {
    const frame = document.createElement("iframe");
    frame.style.cssText = "width:1000px;height:500px;border:0";
    frame.src = url;
    document.body.append(frame);
    await new Promise((resolve) => frame.addEventListener("load", resolve, { once: true }));
    watchPolicy(frame.contentDocument);
    const w = frame.contentWindow, d = frame.contentDocument;
    const said = [];
    if (w.navigator.serviceWorker) w.navigator.serviceWorker.addEventListener("message", (e) => said.push(e.data));
    await long(() => d.documentElement.dataset.soproBoot === "ready", "the application at " + url + " becomes ready");
    return { frame, w, d, said };
  };
  // A page that goes away while it registers its worker leaves Safari with a
  // queue that does not move: no update is answered after that.
  const leave = async (page) => { await sleep(1000); page.frame.remove(); };
  // What a worker does takes longer than a page: files arrive and are checked.
  const long = async (fn, msg) => {
    for (let i = 0; ; i++) {
      try { return await until(fn, msg); } catch (error) { if (i === 5) throw error; }
    }
  };
  const revision = (d) => d.querySelector("meta[name=sopro-revision]").content;
  const versions = async () => (await caches.keys()).filter((k) => k.startsWith("sopro:/app/:") && !k.endsWith(":notes"));
  const page = async (w) => (await (await w.fetch("/app/index.html")).text()).match(/sopro-revision" content="(\w+)"/)[1];

  assert(navigator.serviceWorker && window.caches, "this browser has service workers and caches here");
  for (const reg of await navigator.serviceWorker.getRegistrations()) await reg.unregister();
  for (const name of await caches.keys()) await caches.delete(name);
  localStorage.setItem("sopro-docs-language", "en");
  localStorage.removeItem("sopro-docs-install");

  // ---- The first visit: the page says where its manifest is, and the worker keeps the build ----
  await host("one");
  const a = await open("/app/");
  equal(revision(a.d), "one", "the first build");
  const link = a.d.querySelector("link[rel=manifest]");
  assert(link, "the page names its manifest");
  equal(new URL(link.href).pathname, "/app/manifest.webmanifest", "under the path it is served from");
  const manifest = await (await fetch(link.href)).json();
  equal([manifest.id, manifest.start_url, manifest.scope].join(), "/app/,/app/,/app/", "the installed application stays inside that path");
  equal(manifest.short_name + "|" + manifest.display, "Sopro Docs|standalone", "with the name and the window pwa.json asked for");
  assert(manifest.icons.length === 3 && manifest.icons.every((i) => i.src.startsWith("/app/static/")), "and its icons: " + JSON.stringify(manifest.icons));
  for (const icon of manifest.icons) assert((await fetch(icon.src)).ok, "the icon exists: " + icon.src);
  equal(a.d.querySelector("meta[name=theme-color]").content, manifest.theme_color, "the page has the color of the bars too");

  const reg = await a.w.navigator.serviceWorker.ready;
  equal(new URL(reg.scope).pathname, "/app/", "the worker answers for that path and no other");
  await long(() => a.w.navigator.serviceWorker.controller, "the page that brought the worker is its own without loading again");
  await long(() => a.said.some((m) => m.state === "ready"), "and is told that the build is kept: " + JSON.stringify(a.said.slice(-2)));
  const progress = a.said.filter((m) => m.state === "preparing");
  assert(progress.length > 3 && progress.at(-1).done === progress.at(-1).total, "the files were counted as they arrived: " + progress.length);
  let kept = await versions();
  equal(kept.length, 1, "one version is kept: " + kept);
  const files = (await (await caches.open(kept[0])).keys()).map((r) => new URL(r.url).pathname);
  assert(files.includes("/app/index.html") && files.some((f) => f.endsWith(".wasm")) && files.includes("/app/static/search/pt-BR.json") && files.includes("/app/static/i18n/es.json"),
    "with the page, the application, and the other languages and their search: " + files.length + " files");
  assert(!files.includes("/app/sw.js") && !files.some((f) => f.endsWith("404.html")), "and not the worker itself or the copy of the page for the host");
  assert(files.every((f) => f.startsWith("/app/")), "nothing outside the path of the application");

  // ---- The Pocket Guide: an invitation that does not get in the way, and a line that says when it is whole ----
  const line = (d) => q("pocket-offline", d);
  const said = (d) => (line(d).querySelector("[data-state]") || {}).textContent;
  await long(() => line(a.d).querySelector("[data-state=ready]"), "the guide says it is available offline once every file is kept");
  equal(said(a.d), "Guide available offline", "in these words");
  const invite = q("pocket-invite", a.d);
  assert(invite && /Install the Sopro Pocket Guide/.test(invite.textContent) && /even without a network/.test(invite.textContent), "the first visit invites to install");
  assert(invite.getBoundingClientRect().bottom <= a.d.querySelector("main").getBoundingClientRect().top,
    "the invitation occupies its own space above the page");
  assert(!a.d.querySelector("dialog[open]"), "and without stopping the page");
  a11y("the tutor with its invitation to install", a.d);
  const buttons = [...invite.querySelectorAll("button")];
  equal(buttons.map((b) => b.textContent).join("|"), "Install|Not now", "with the two answers");
  buttons[0].click();
  const how = await until(() => a.d.querySelector("dialog[open]"), "where the browser does not ask, Install says how it is done");
  assert(/Add to Home Screen/.test(how.textContent) && /address bar/.test(how.textContent), "for each browser");
  [...how.querySelectorAll("button")].at(-1).click();
  await until(() => !a.d.querySelector("dialog[open]"), "and closes");
  [...q("pocket-invite", a.d).querySelectorAll("button")][1].click();
  await until(() => !q("pocket-invite", a.d), "Not now takes the invitation away");
  equal(localStorage.getItem("sopro-docs-install"), "later", "for the next visits too");
  equal(q("pocket-install", a.d).getAttribute("aria-label"), "Install the Sopro Pocket Guide", "the action at the top stays");
  const wide = a.frame.style.width;
  a.frame.style.width = "380px";
  await until(() => a.w.getComputedStyle(q("pocket-install", a.d)).display === "none", "on a phone the bar has no room for it");
  assert(a.w.getComputedStyle(q("pocket-install-menu", a.d)).display !== "none", "and it is in the menu");
  assert(a.d.documentElement.scrollWidth <= a.d.documentElement.clientWidth, "no sideways scroll on a phone");
  a.frame.style.width = wide;

  // ---- Without a network: any address of the application opens, in any language ----
  await host("offline");
  localStorage.setItem("sopro-docs-language", "es");
  const b = await open("/app/ui/grid");
  equal(revision(b.d), "one", "a deep address opens without a network");
  await until(() => q("page-title", b.d) && /cuadrícula/i.test(b.d.body.textContent), "in the language chosen, whose texts were kept too");
  assert(!q("pocket-invite", b.d), "the invitation that was answered does not come back");
  await long(() => said(b.d) === "Guía disponible sin conexión", "the guide says it is whole, in that language: " + said(b.d));
  localStorage.setItem("sopro-docs-language", "en");
  equal(await asked(), 0, "and nothing was asked of the host");
  assert(!(await b.w.fetch("/app/missing.json").then((r) => r.ok, () => false)), "what the build did not write is not made up");
  equal((await fetch("/__mode")).status, 200, "what is outside the path of the application is not the worker's");

  // ---- A publication caught half way is not used ----
  await host("mixed");
  const failures = b.said.length;
  await reg.update().catch(() => {});
  await long(() => b.said.slice(failures).some((m) => m.state === "failed"), "a build whose files are not its own is refused");
  const failure = b.said.slice(failures).find((m) => m.state === "failed");
  assert(/is not the file of this version/.test(failure.error), "saying which file: " + failure.error);
  assert(!reg.waiting, "nothing waits to be used");
  await host("offline");
  const c = await open("/app/tutorial");
  equal(revision(c.d), "one", "and the build in use goes on working, without a network");
  await leave(c);

  // ---- A newer build arrives whole while the one in use goes on ----
  await host("held");
  await reg.update();
  await long(() => reg.installing, "the newer build is on its way");
  const early = await open("/app/");
  equal(revision(early.d), "one", "a page loaded again meanwhile is of the build in use");
  assert(reg.installing && !reg.waiting && !q("pocket-update", early.d), "with nothing to offer yet");
  await host("two");
  await long(() => reg.waiting, "the newer build waits, whole");
  await long(() => q("pocket-update", early.d), "and the page that found it on its way offers it");
  await leave(early);
  equal(await page(a.w), "one", "the pages that are open go on with theirs");
  equal((await versions()).length, 2, "both are kept meanwhile");
  await host("offline");
  const e = await open("/app/");
  equal(revision(e.d), "one", "a page opened meanwhile is still of the build in use");
  await leave(e);

  // ---- Using it: the reader is told, decides, and no page reads files of two builds ----
  const news = await long(() => q("pocket-update", b.d), "the page says a new version is available");
  assert(/Nueva versión|nueva versión/.test(news.textContent), "in its language: " + news.textContent);
  assert(q("pocket-update", a.d), "and so does every page that is open");
  [...q("pocket-update", a.d).querySelectorAll("button")][1].click();
  await until(() => !q("pocket-update", a.d), "Later puts it off");
  equal(await page(a.w), "one", "and nothing changes for who put it off");
  const again = new Promise((resolve) => b.frame.addEventListener("load", resolve, { once: true }));
  [...news.querySelectorAll("button")][0].click();
  await again;
  await long(() => b.frame.contentDocument.documentElement.dataset.soproBoot === "ready", "Update now loads the page again");
  b.d = b.frame.contentDocument;
  b.w = b.frame.contentWindow;
  equal(revision(b.d), "two", "with the new build, without a network");
  equal(new URL(b.w.location.href).pathname, "/app/ui/grid", "at the address it was");
  await long(() => a.said.some((m) => m.state === "stale"), "a page left open is told it is of the older build");
  const stale = await long(() => q("pocket-stale", a.d), "and says so to its reader, with the way to the new one");
  equal(stale.querySelectorAll("button").length, 1, "one button, that loads it again");
  equal(await page(a.w), "one", "and goes on reading the files of that build");
  equal(await page(b.w), "two", "while the one that updated reads the new ones");
  const f = await open("/app/ui/grid");
  equal(revision(f.d), "two", "a page opened now is of the new build, without a network");
  equal(await page(f.w), "two", "and reads its files");
  // What the page shows, and not the message: everything is kept, so the
  // answer of the worker may arrive before this scenario listens.
  await long(() => line(f.d).querySelector("[data-state=ready]"), "kept whole, as the page says").catch(async (error) => {
    const sw = f.w.navigator.serviceWorker, script = f.d.querySelector("script[data-sw]");
    const soon = (p) => Promise.race([p.then((v) => "yes " + v, (e) => "no: " + e), sleep(4000).then(() => "no answer")]);
    const registered = await soon(sw.register(script.dataset.sw, { updateViaCache: "none" }).then((r) => [r.active, r.waiting, r.installing].map((x) => x && x.state).join()));
    const before = f.said.length;
    sw.controller.postMessage({ sopro: "hello", build: script.dataset.build });
    await sleep(2000);
    throw new Error(`${error.message}; the messages: ${JSON.stringify(f.said)}; the worker: ${sw.controller.state}; registering: ${registered}; answers when asked by hand: ${f.said.length - before}`);
  });
  equal(await page(a.w), "one", "the two do not mix");

  // ---- The older build goes when no page reads it any more ----
  a.frame.remove();
  b.frame.remove();
  const g = await open("/app/");
  equal(revision(g.d), "two", "the new build");
  await long(async () => (await versions()).length === 1, "the older one is forgotten once its pages are gone");
  kept = await versions();
  assert((await (await caches.open(kept[0])).match("/app/index.html").then((r) => r.text())).includes('content="two"'), "and what is kept is the new one");
  await host("one");
});
