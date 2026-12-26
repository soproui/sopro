// The service worker of a Sopro application. `sopro build` writes it, with
// the files of one build and what they must be; it is not written by hand.
//
// A version is every file of a build, kept together in one cache and read
// from nowhere else: a page never receives files of two builds. A new
// version is whole, each file checked against what the build wrote, before
// it is offered; until then, and if anything fails, the one in use goes on.
"use strict";
const BASE = "{{base}}";
const VERSION = "{{version}}";
// What the page of this build says it is: every file but the page itself.
const BUILD = "{{build}}";
// Each file as [path under BASE, SHA-256 of its content].
const FILES = {{files}};
const PREFIX = "sopro:" + BASE + ":";
const CACHE = PREFIX + VERSION;
const NOTES = PREFIX + "notes";
const NOTE = BASE + "__sopro_notes";

// What outlives the worker, which the browser stops whenever it is idle:
// the cache in use, the caches of versions that were replaced, and the
// pages that started before a version and go on reading from an older
// cache, or from the network ("") when there was none.
let notes = null;
const readNotes = () => notes || (notes = (async () => {
  const kept = await (await caches.open(NOTES)).match(NOTE);
  return kept ? kept.json() : { active: "", old: [], pins: {} };
})());
const writeNotes = async (value) => {
  notes = Promise.resolve(value);
  await (await caches.open(NOTES)).put(NOTE, new Response(JSON.stringify(value)));
};
const pages = () => self.clients.matchAll({ includeUncontrolled: true, type: "window" });
const tell = async (message, only) => {
  for (const page of only ? [only] : await pages()) page.postMessage({ sopro: "pwa", version: VERSION, ...message });
};
const hex = (buffer) => [...new Uint8Array(buffer)].map((b) => b.toString(16).padStart(2, "0")).join("");

// Forgets the pages that are gone and the caches nobody reads any more.
const prune = async () => {
  const value = await readNotes();
  const open = new Set((await pages()).map((page) => page.id));
  let changed = false;
  for (const id of Object.keys(value.pins)) {
    if (!open.has(id)) { delete value.pins[id]; changed = true; }
  }
  const read = new Set(Object.values(value.pins));
  for (const name of value.old.slice()) {
    if (read.has(name)) continue;
    await caches.delete(name);
    value.old.splice(value.old.indexOf(name), 1);
    changed = true;
  }
  if (changed) await writeNotes(value);
};

self.addEventListener("install", (event) => {
  event.waitUntil((async () => {
    const total = FILES.length;
    let done = 0;
    try {
      const cache = await caches.open(CACHE);
      const queue = FILES.slice();
      const fetchAll = async () => {
        for (let file; (file = queue.shift());) {
          const url = BASE + file[0];
          // A file kept by an attempt that stopped half way was checked then.
          if (!(await cache.match(url))) {
            const response = await fetch(url, { cache: "no-store" });
            if (!response.ok) throw new Error(url + ": HTTP " + response.status);
            const body = await response.arrayBuffer();
            if (hex(await crypto.subtle.digest("SHA-256", body)) !== file[1]) throw new Error(url + " is not the file of this version");
            await cache.put(url, new Response(body, { headers: { "Content-Type": response.headers.get("Content-Type") || "application/octet-stream" } }));
          }
          await tell({ state: "preparing", done: ++done, total });
        }
      };
      await tell({ state: "preparing", done, total });
      await Promise.all([fetchAll(), fetchAll(), fetchAll(), fetchAll()]);
      // Another version may have cleaned up while this one was arriving.
      if ((await (await caches.open(CACHE)).keys()).length < total) throw new Error("the files of this version were removed");
    } catch (error) {
      await tell({ state: "failed", error: (error && error.name === "QuotaExceededError" ? "quota: " : "") + String((error && error.message) || error) });
      throw error;
    }
  })());
});

// Taking over: this version becomes the one in use, once. A page may speak
// to the worker before the browser says it is active, so whoever comes
// first starts it and both wait for it.
let takingOver = null;
const takeOver = () => takingOver || (takingOver = (async () => {
  const value = await readNotes();
  if (value.active !== CACHE) {
    // The pages that are open started before this version: they go on
    // with the one they have, until each says it is of this build.
    for (const page of await pages()) {
      if (!(page.id in value.pins)) value.pins[page.id] = value.active;
    }
    if (value.active && !value.old.includes(value.active)) value.old.push(value.active);
    value.active = CACHE;
    await writeNotes(value);
    // What is left of versions that never came to be used.
    for (const name of await caches.keys()) {
      if (name.startsWith(PREFIX) && name !== CACHE && name !== NOTES && !value.old.includes(name)) await caches.delete(name);
    }
  }
  await prune();
})());

self.addEventListener("activate", (event) => {
  event.waitUntil(takeOver().then(() => self.clients.claim()));
});

self.addEventListener("message", (event) => {
  const data = event.data || {};
  if (data.sopro === "apply") self.skipWaiting();
  if (data.sopro !== "hello" || !event.source) return;
  // A page says which build it is. One of this build reads from this
  // version, wherever it started; another goes on with what it has.
  event.waitUntil((async () => {
    await takeOver();
    const value = await readNotes();
    const mine = data.build === BUILD;
    if (mine && event.source.id in value.pins) {
      delete value.pins[event.source.id];
      await writeNotes(value);
    } else if (!mine && !(event.source.id in value.pins)) {
      value.pins[event.source.id] = "";
      await writeNotes(value);
    }
    await tell({ state: mine ? "ready" : "stale" }, event.source);
  })());
});

self.addEventListener("fetch", (event) => {
  const request = event.request;
  const url = new URL(request.url);
  // Only what the build wrote is answered here: nothing of another origin,
  // of another application of the same host, or that changes anything.
  if (request.method !== "GET" || url.origin !== self.location.origin || !url.pathname.startsWith(BASE)) return;
  event.respondWith((async () => {
    const entering = request.mode === "navigate";
    let name = CACHE;
    if (entering) {
      event.waitUntil(prune());
    } else if (event.clientId) {
      const pin = (await readNotes()).pins[event.clientId];
      if (pin !== undefined) name = pin;
    }
    if (name === "") return fetch(request);
    const cache = await caches.open(name);
    let hit = await cache.match(url.origin + url.pathname);
    // An address of the application is its page; a file has an extension.
    if (!hit && entering && !/\.[a-z0-9]+$/i.test(url.pathname)) hit = await cache.match(BASE + "index.html");
    return hit || fetch(request);
  })());
});
