// Sopro bridge: starts the WebAssembly application. Vanilla JS, no dependencies.
// Expects the compiler's wasm_exec.js (which defines the global `Go`) to be
// loaded first, and the application URL in this script's data-wasm attribute.
(() => {
  "use strict";
  const script = document.currentScript;
  const url = script.dataset.wasm;
  // @when soproStore
  // Preferences. localStorage throws when storage is blocked or full, and an
  // exception crossing into WebAssembly would stop the application, so the
  // failures are turned into values here.
  globalThis.soproStore = {
    get: (key) => { try { return localStorage.getItem(key); } catch { return null; } },
    set: (key, value) => { try { localStorage.setItem(key, value); return true; } catch { return false; } },
  };
  // @when soproBox
  // The two stores of texts of the browser: localStorage and, with session,
  // sessionStorage. Both throw when storage is blocked or full; "set"
  // answers 0 when kept, 1 when there is no room and 2 when refused.
  globalThis.soproBox = (session, op, key, value) => {
    try {
      const box = session ? sessionStorage : localStorage;
      if (op === "get") return box.getItem(key);
      if (op === "set") { box.setItem(key, value); return 0; }
      if (op === "delete") { box.removeItem(key); return 0; }
      const keys = [];
      for (let i = 0; i < box.length; i++) {
        if (box.key(i).startsWith(key)) keys.push(box.key(i));
      }
      return keys;
    } catch (error) {
      if (op === "set") return /quota/i.test(error.name) ? 1 : 2;
      return op === "keys" ? [] : null;
    }
  };
  // @when soproDatabase
  // IndexedDB as a store of texts under keys. Both functions answer
  // done(result, null) or done(null, "ErrorName: message"), once.
  const named = (error) => (error ? error.name + ": " + error.message : "AbortError: the transaction was aborted");
  globalThis.soproDatabase = (name, done) => {
    try {
      const request = indexedDB.open(name, 1);
      request.onupgradeneeded = () => request.result.createObjectStore("kv");
      request.onsuccess = () => done(request.result, null);
      request.onerror = (event) => { event.preventDefault(); done(null, named(request.error)); };
    } catch (error) {
      done(null, named(error));
    }
  };
  globalThis.soproDatabaseAsk = (db, op, key, put, done) => {
    try {
      const reads = op === "get" || op === "keys";
      const tx = db.transaction("kv", reads ? "readonly" : "readwrite");
      const store = tx.objectStore("kv");
      let result = [];
      if (op === "get") {
        store.get(key).onsuccess = (event) => {
          if (event.target.result !== undefined) result = [event.target.result];
        };
      } else if (op === "keys") {
        store.getAllKeys(IDBKeyRange.bound(key, key + "\uffff")).onsuccess = (event) => { result = event.target.result; };
      } else if (op === "put") {
        for (let i = 0; i < put.length; i += 2) store.put(put[i + 1], put[i]);
      } else if (op === "delete") {
        store.delete(key);
      } else {
        store.clear();
      }
      tx.oncomplete = () => done(result, null);
      tx.onabort = () => done(null, named(tx.error));
    } catch (error) {
      done(null, named(error));
    }
  };
  // @when soproHistory
  // The address. Browsers refuse a change of it now and then: Safari after
  // a hundred in thirty seconds, any of them for a URL of another origin. The
  // application goes on with the address the browser kept.
  globalThis.soproHistory = (method, url) => {
    try { history[method](null, "", url); return true; } catch { return false; }
  };
  // @when soproFetch soproSave
  // Requests answer done(status, body, null) or done(0, "", message), once,
  // and never after the function they return is called, which aborts them.
  const once = (done) => {
    let live = true;
    const end = (...answer) => {
      if (live) {
        live = false;
        done(...answer);
      }
    };
    return [end, () => { live = false; }];
  };
  const failed = (error) => String((error && error.message) || error);
  // @when soproFetch
  globalThis.soproFetch = (url, options, done) => {
    const controller = new AbortController();
    const [end, drop] = once(done);
    fetch(url, { ...options, signal: controller.signal })
      .then((response) => response.text().then((body) => end(response.status, body, null, response.headers)))
      .catch((error) => end(0, "", failed(error)));
    return () => { drop(); controller.abort(); };
  };
  // @when soproEvents
  // Server-sent events, read from a request so that it takes the headers
  // any other does. tell("open"), tell("event", name, data, id),
  // tell("retry", ms) and, once, tell("end", status, body, message).
  globalThis.soproEvents = (url, options, tell) => {
    const controller = new AbortController();
    let live = true;
    const say = (kind, a = "", b = "", c = "") => { if (live) tell(kind, String(a), String(b), String(c)); };
    (async () => {
      let status = 0, body = "", problem = "";
      try {
        const response = await fetch(url, { ...options, signal: controller.signal });
        status = response.status;
        const stream = (response.headers.get("Content-Type") || "").startsWith("text/event-stream");
        if (!response.ok || !stream || !response.body) {
          body = await response.text();
          if (response.ok && status !== 204) problem = "not an event stream";
        } else {
          say("open");
          const reader = response.body.getReader(), decoder = new TextDecoder();
          let rest = "", name = "", data = [], id = "";
          const line = (text) => {
            if (text === "") {
              if (data.length) say("event", name || "message", data.join("\n"), id);
              name = ""; data = [];
              return;
            }
            const colon = text.indexOf(":");
            if (colon === 0) return;
            const field = colon < 0 ? text : text.slice(0, colon);
            const value = colon < 0 ? "" : text.slice(colon + 1).replace(/^ /, "");
            if (field === "event") name = value;
            else if (field === "data") data.push(value);
            else if (field === "id") id = value;
            else if (field === "retry" && /^\d+$/.test(value)) say("retry", value);
          };
          for (;;) {
            const { done, value } = await reader.read();
            if (done) break;
            rest += decoder.decode(value, { stream: true });
            // A return at the end may be the first half of a line end.
            const held = rest.endsWith("\r") ? "\r" : "";
            const lines = rest.slice(0, rest.length - held.length).split(/\r\n|\n|\r/);
            rest = lines.pop() + held;
            for (const text of lines) line(text);
          }
        }
      } catch (error) { problem = String((error && error.message) || error); }
      const answer = live;
      if (answer) say("end", status, body, problem);
      live = false;
    })();
    return () => { live = false; controller.abort(); };
  };
  // @when soproRead
  // The content of a file: its text in an encoding, or its bytes when there
  // is none. A text that is not of the encoding is an error.
  globalThis.soproRead = (file, encoding, done) => {
    file.arrayBuffer().then((buffer) => {
      if (!encoding) return done(new Uint8Array(buffer), null);
      let decoder, text;
      try { decoder = new TextDecoder(encoding, { fatal: true }); } catch (error) { return done(null, "unknown encoding " + encoding); }
      try { text = decoder.decode(buffer); } catch (error) { return done(null, "encoding"); }
      done(text, null);
    }, (error) => done(null, String((error && error.message) || error)));
  };
  // @when soproCopy
  // Copies in a page the browser does not call secure, such as one served
  // over plain HTTP in a local network. The text is selected inside the
  // open dialog, when there is one: nothing outside it can be.
  globalThis.soproCopy = (text) => {
    const back = document.activeElement;
    const area = document.createElement("textarea");
    area.value = text;
    area.readOnly = true;
    area.setAttribute("aria-hidden", "true");
    area.style.cssText = "position:fixed;top:0;left:0;opacity:0;pointer-events:none";
    ((back && back.closest("dialog[open]")) || document.body).append(area);
    let ok = false;
    try { area.focus({ preventScroll: true }); area.select(); ok = document.execCommand("copy"); } catch {}
    area.remove();
    if (back && back.focus) back.focus({ preventScroll: true });
    return ok;
  };
  // @when soproSave
  // A request whose answer goes to the user as a file. An answer outside 2xx
  // is given back as text, which is how an API says what went wrong.
  globalThis.soproSave = (url, options, name, done) => {
    const controller = new AbortController();
    const [end, drop] = once(done);
    fetch(url, { ...options, signal: controller.signal })
      .then((response) => {
        if (!response.ok) return response.text().then((body) => end(response.status, body, null));
        return response.blob().then((blob) => {
          const link = document.createElement("a");
          link.href = URL.createObjectURL(blob);
          link.download = name;
          document.body.append(link);
          link.click();
          link.remove();
          // The browser reads the content after the click.
          setTimeout(() => URL.revokeObjectURL(link.href), 30000);
          end(response.status, "", null);
        });
      })
      .catch((error) => end(0, "", failed(error)));
    return () => { drop(); controller.abort(); };
  };
  // @when soproUpload
  // A file sent as a form, which is the one request that tells how much of
  // it has gone. Same answers as the others.
  globalThis.soproUpload = (method, url, headers, fields, name, file, progress, done) => {
    const request = new XMLHttpRequest();
    let live = true;
    const end = (status, body, error) => {
      if (live) {
        live = false;
        done(status, body, error);
      }
    };
    request.open(method, url);
    for (const [key, value] of Object.entries(headers)) request.setRequestHeader(key, value);
    request.upload.onprogress = (event) => {
      if (live && event.lengthComputable) progress(event.loaded, event.total);
    };
    request.onload = () => end(request.status, request.responseText, null);
    request.onerror = () => end(0, "", "the request did not complete");
    const form = new FormData();
    for (const [key, value] of Object.entries(fields)) form.append(key, value);
    form.append(name, file);
    request.send(form);
    return () => { live = false; request.abort(); };
  };
  // @when soproRaise
  // Shows a popover over everything, a modal dialog included: what is shown
  // last is on top.
  globalThis.soproRaise = (n) => {
    try { n.hidePopover(); } catch {}
    try { n.showPopover(); } catch {}
  };
  // @when soproAnchor
  // Shows floating next to anchor and keeps it there while the page
  // scrolls or resizes. placement is a side (top, bottom, start or end),
  // alone to center floating on that side of the anchor, or followed by
  // "-start" or "-end" to line it up with one of the anchor's edges, as a
  // menu under its button ("bottom-start") or beside its item
  // ("end-start"). The other side, and the other edge, are used when the
  // preferred ones have no room, and the result is kept inside the
  // viewport. Without an anchor, the point (px, py) of the viewport is
  // one. Returns the function that hides floating.
  globalThis.soproAnchor = (anchor, floating, placement, px, py) => {
    const edge = 8;
    const [prefer, align] = placement.split("-");
    // Of a list: the box of a dialog that may scroll once to make room, and
    // the side it opened on, kept while what it shows grows and shrinks.
    let scroller = null, opened = "";
    const place = (e) => {
      if (e && e.target === floating) return; // its own scroll moves nothing
      const read = floating.scrollTop;
      const gap = floating.dataset.gap === undefined ? 6 : Number(floating.dataset.gap);
      let a = anchor ? anchor.getBoundingClientRect()
        : { left: px, right: px, top: py, bottom: py, width: 0, height: 0 };
      // data-fit makes a list as wide as the control it belongs to.
      const fit = floating.dataset.fit !== undefined;
      if (fit) {
        floating.style.width = a.width + "px";
        floating.style.maxHeight = "";
      }
      const w = floating.offsetWidth;
      let h = floating.offsetHeight;
      const vw = document.documentElement.clientWidth, vh = document.documentElement.clientHeight;
      const rtl = getComputedStyle(anchor || floating).direction === "rtl";
      let side = prefer;
      if (side === "start") side = rtl ? "right" : "left";
      if (side === "end") side = rtl ? "left" : "right";
      const vertical = side === "top" || side === "bottom";
      // Such a list leaves the buttons of its dialog in reach.
      const dialog = fit && anchor && anchor.closest("dialog");
      const foot = dialog && dialog.querySelector(".sopro-dialog-foot");
      const floor = foot ? Math.min(vh, foot.getBoundingClientRect().top) : vh;
      // A list goes under its control, shorter when there is less room, so
      // that it is not over the control above and taken for its own. With
      // room for less than three options the dialog scrolls to make some,
      // and only then the list goes up: over the label, which stays in
      // sight and says whose it is.
      let top = a.top;
      if (fit) {
        const least = Math.min(h, 120) + gap + edge;
        if (scroller && floor - a.bottom < least) {
          const by = Math.min(least - floor + a.bottom, a.top - scroller.getBoundingClientRect().top - 40);
          if (by > 0) scroller.scrollTop += by;
          a = anchor.getBoundingClientRect();
        }
        scroller = null;
        top = a.top;
        const field = anchor.closest(".sopro-field"), label = field && field.querySelector(".sopro-label");
        const l = label && label.getBoundingClientRect();
        if (l && l.height > 4 && l.bottom <= a.top + 1) top = l.top;
        if (e === "resize" && opened) side = opened;
        else if (floor - a.bottom < least && top > floor - a.bottom) side = "top";
        opened = side;
      }
      const room = { top, bottom: floor - a.bottom, left: a.left, right: vw - a.right };
      const need = vertical ? h + gap : w + gap;
      const opposite = { top: "bottom", bottom: "top", left: "right", right: "left" }[side];
      if (!fit && room[side] < need && room[opposite] > room[side]) side = opposite;
      if (fit && h > room[side] - gap - edge) {
        floating.style.maxHeight = Math.max(120, room[side] - gap - edge) + "px";
        h = floating.offsetHeight;
      }
      if (floating.scrollTop !== read) floating.scrollTop = read;
      // Along the side: centered, or from one edge of the anchor, and
      // from the other edge when that one leaves the viewport.
      // data-shift moves it past that edge, as the padding of a menu
      // does to put its first item in line with the item that opens it.
      const shift = Number(floating.dataset.shift || 0);
      const along = (from, to, size, limit, edgeOf) => {
        let at = from + (to - from - size) / 2;
        if (edgeOf === "start") at = from + size > limit - edge && to - size >= edge ? to - size - shift : from + shift;
        if (edgeOf === "end") at = to - size < edge && from + size <= limit - edge ? from + shift : to - size - shift;
        return Math.max(edge, Math.min(at, limit - size - edge));
      };
      let x, y;
      if (vertical) {
        x = along(a.left, a.right, w, vw, rtl && align ? (align === "start" ? "end" : "start") : align);
        y = side === "top" ? top - h - gap : a.bottom + gap;
        y = Math.max(edge, Math.min(y, vh - h - edge));
      } else {
        x = side === "left" ? a.left - w - gap : a.right + gap;
        x = Math.max(edge, Math.min(x, vw - w - edge));
        y = along(a.top, a.bottom, h, vh, align);
      }
      floating.style.left = x + "px";
      floating.style.top = y + "px";
      // Where it was put is not always where it is: a scroll bar on the
      // left (a page from right to left) or an ancestor with a transform
      // moves the origin. What is off is taken back.
      const at = floating.getBoundingClientRect();
      if (Math.abs(at.left - x) > 0.5) floating.style.left = 2 * x - at.left + "px";
      if (Math.abs(at.top - y) > 0.5) floating.style.top = 2 * y - at.top + "px";
      floating.dataset.side = side;
    };
    // The top layer puts it above dialogs and outside any clipping
    // ancestor; without it a fixed position does most of the job.
    if (floating.showPopover) { try { floating.showPopover(); } catch {} }
    let sizes = null;
    if (floating.dataset.fit !== undefined && anchor) {
      const body = anchor.closest(".sopro-dialog-body");
      if (body && body.scrollHeight > body.clientHeight) scroller = body;
      if (globalThis.ResizeObserver) sizes = new ResizeObserver(() => place("resize"));
    }
    place();
    if (sizes) { sizes.observe(floating); sizes.observe(anchor); }
    addEventListener("scroll", place, true);
    addEventListener("resize", place);
    return () => {
      if (sizes) sizes.disconnect();
      removeEventListener("scroll", place, true);
      removeEventListener("resize", place);
      if (floating.hidePopover) { try { floating.hidePopover(); } catch {} }
    };
  };
  // @end
  // Focus helpers that need more than one DOM call per element.
  const reachable = (el) => !el.closest("[inert]") && !el.matches(":disabled") &&
    (el.checkVisibility ? el.checkVisibility({ visibilityProperty: true }) : el.getClientRects().length > 0);
  globalThis.soproDom = {
    // Descendants matching selector that the user can actually reach: shown,
    // enabled and not inside an inert subtree.
    reachable: (el, selector) => [...el.querySelectorAll(selector)].filter(reachable),
    // Makes everything outside el inert, except keep, and returns the undo.
    isolate: (el, keep) => {
      const changed = [];
      for (let node = el; node !== document.body && node.parentElement; node = node.parentElement) {
        for (const sibling of node.parentElement.children) {
          if (sibling !== node && sibling !== keep && !sibling.inert) {
            sibling.inert = true;
            changed.push(sibling);
          }
        }
      }
      return () => { for (const sibling of changed) sibling.inert = false; };
    },
    // Keeps the offsets of the pinned columns of a table equal to the real
    // widths of the columns before them, whatever the layout gives each.
    // Header cells carry data-pin="start" or "end"; cell i reads
    // --sopro-pin-i. Returns the function that stops following.
    pins: (table) => {
      const measure = () => {
        const cells = [...table.tHead.rows[0].cells];
        const walk = (list, side) => {
          let offset = 0;
          for (const th of list) {
            if (th.dataset.pin !== side) continue;
            table.style.setProperty("--sopro-pin-" + cells.indexOf(th), offset + "px");
            offset += th.getBoundingClientRect().width;
          }
        };
        walk(cells, "start");
        walk([...cells].reverse(), "end");
      };
      measure();
      if (typeof ResizeObserver === "undefined") return () => {};
      const observer = new ResizeObserver(measure);
      // The table can keep its size while its columns trade width.
      observer.observe(table);
      for (const th of table.tHead.rows[0].cells) observer.observe(th);
      return () => observer.disconnect();
    },
    // Scrolls el into view inside its scrolling ancestor, moving as little
    // as possible.
    reveal: (el) => el.scrollIntoView({ block: "nearest", inline: "nearest" }),
  };
  // ---- Boot ----
  // How the application starts, in steps anyone can follow:
  //
  //   <html data-sopro-boot="loading | starting | ready | failed">
  //   --sopro-load-progress on <html>: how much of the application arrived,
  //     from 0 to 1. It is not set when that cannot be known.
  //   the event "sopro:boot" on document, whose detail is
  //     {state, loaded, total, error}: bytes of the application as it runs,
  //     not as it travels, and total is 0 when the build did not say it.
  //
  // A splash screen is anything in the page with data-sopro-splash: it is
  // given the same state in data-state and is removed when the application
  // is on the page. Inside it, data-sopro-bar is told the value of a
  // progress bar, data-sopro-percent and data-sopro-status are given their
  // texts and data-sopro-retry is the button shown when the start fails.
  // Nothing here waits for anything: a start that is quick shows no splash
  // worth the name.
  const root = document.documentElement;
  const total = +script.dataset.wasmSize || 0;
  const texts = {
    en: { loading: "Loading…", starting: "Starting…", failed: "The application could not be loaded.", unsupported: "This browser cannot run this application.", retry: "Try again" },
    es: { loading: "Cargando…", starting: "Iniciando…", failed: "No se pudo cargar la aplicación.", unsupported: "Este navegador no puede ejecutar esta aplicación.", retry: "Reintentar" },
    pt: { loading: "Carregando…", starting: "Iniciando…", failed: "Não foi possível carregar a aplicação.", unsupported: "Este navegador não consegue executar esta aplicação.", retry: "Tentar de novo" },
  };
  // The texts in the language of the reader: the one the application keeps,
  // when the splash says where; then those the browser asks for; then the
  // one of the page. A splash may bring texts of its own, by language.
  const textsFor = (el, lang) => {
    let own = {}, kept = null;
    if (el) {
      try { own = JSON.parse(el.dataset.texts || "{}"); } catch {}
      try { kept = el.dataset.remember && localStorage.getItem(el.dataset.remember); } catch {}
    }
    const asked = [lang, kept, ...(lang ? [] : navigator.languages || []), root.lang, "en"].filter(Boolean);
    const out = {};
    for (const l of asked.reverse()) Object.assign(out, texts[l.split("-")[0]], own[l.split("-")[0]], own[l]);
    return out;
  };
  // Shows a state of the start in a splash. The same function serves the
  // one of the page and, in a playground, one that is only being looked at.
  const present = (el, state, loaded, total, error, lang) => {
    const t = textsFor(el, lang);
    const known = total > 0 && state !== "failed";
    const part = known ? Math.min(loaded / total, 1) : 0;
    const percent = Math.floor(part * 100);
    if (el.dataset.state === state && el.dataset.progress === (known ? "" + percent : undefined)) return;
    el.dataset.state = state;
    if (known) el.dataset.progress = percent; else delete el.dataset.progress;
    const set = (name, text) => { for (const n of el.querySelectorAll("[data-sopro-" + name + "]")) n.textContent = text; };
    set("percent", known ? percent + "%" : "");
    set("status", state === "failed" ? t[error === "unsupported" ? error : "failed"] : t[state] || "");
    set("retry", t.retry);
    for (const bar of el.querySelectorAll("[data-sopro-bar]")) {
      bar.setAttribute("aria-label", t.loading);
      if (known) bar.setAttribute("aria-valuenow", percent); else bar.removeAttribute("aria-valuenow");
    }
    for (const b of el.querySelectorAll("[data-sopro-retry]")) b.hidden = state !== "failed";
  };
  // @when soproBootPreview
  globalThis.soproBootPreview = (el, state, loaded, total, error, lang) => {
    el.style.setProperty("--sopro-load-progress", total > 0 && state !== "failed" ? Math.min(loaded / total, 1) : "");
    delete el.dataset.state; // the language may be what changed
    present(el, state, loaded, total, error, lang);
  };
  // @end
  let splash = document.querySelector("[data-sopro-splash]");
  let state = "", ran = false;
  const tell = (next, loaded, error) => {
    state = next;
    root.dataset.soproBoot = next;
    if (total && next !== "failed") root.style.setProperty("--sopro-load-progress", Math.min(loaded / total, 1));
    else root.style.removeProperty("--sopro-load-progress");
    if (splash) present(splash, next, loaded, total, error);
    document.dispatchEvent(new CustomEvent("sopro:boot", { detail: { state: next, loaded, total, error } }));
  };
  // Counts what arrives without keeping it: the browser goes on compiling
  // the application while it downloads.
  const counted = (response) => {
    if (!response.body || !total) return response;
    const reader = response.body.getReader();
    let loaded = 0, shown = -1;
    return new Response(new ReadableStream({
      async pull(c) {
        const { done, value } = await reader.read();
        if (done) { c.close(); if (state === "loading") tell("starting", total); return; }
        loaded += value.byteLength;
        const percent = Math.floor(100 * loaded / total);
        if (percent !== shown && state === "loading") { shown = percent; tell("loading", loaded); }
        c.enqueue(value);
      },
      cancel: (reason) => reader.cancel(reason),
    }), { status: response.status, headers: response.headers });
  };
  const load = async (go) => {
    const response = await fetch(url);
    if (!response.ok) throw new Error("HTTP " + response.status);
    try {
      return await WebAssembly.instantiateStreaming(counted(response), go.importObject);
    } catch (err) {
      // Servers that do not send `Content-Type: application/wasm` make the
      // streaming path fail; compile from the full buffer instead.
      const again = await fetch(url);
      if (!again.ok) throw err;
      return WebAssembly.instantiate(await again.arrayBuffer(), go.importObject);
    }
  };
  const fail = (error) => {
    if (state === "ready" || state === "failed") return;
    tell("failed", 0, error);
    let retry = splash && splash.querySelector("[data-sopro-retry]");
    if (!retry) {
      // No splash, or one without a way out: the page says what happened.
      const t = textsFor(splash);
      const box = document.body.appendChild(document.createElement("div"));
      box.setAttribute("role", "alert");
      box.dataset.soproBootError = "";
      box.appendChild(document.createElement("p")).textContent = t[error === "unsupported" ? error : "failed"];
      retry = box.appendChild(document.createElement("button"));
      retry.type = "button";
      retry.textContent = t.retry;
    }
    retry.hidden = error === "unsupported";
    // Only the reader tries again, and each time is one attempt.
    retry.onclick = () => {
      if (ran) return location.reload();
      const box = document.querySelector("[data-sopro-boot-error]");
      if (box) box.remove();
      boot();
    };
    if (!retry.hidden) retry.focus();
  };
  const boot = () => {
    if (typeof WebAssembly !== "object" || !WebAssembly.instantiate) return fail("unsupported");
    tell("loading", 0);
    const go = new Go();
    load(go).then(({ instance }) => {
      if (state === "loading") tell("starting", total);
      ran = true;
      // The program of an application does not end; one that did, before
      // putting anything on the page, failed to start.
      return go.run(instance).then(() => fail("start"));
    }).catch((err) => { console.error(err); fail(ran ? "start" : "load"); });
  };
  // The application says when it is on the page.
  globalThis.soproBoot = {
    ready: () => {
      if (state === "ready") return;
      // The splash of the page, and not whatever the application may have
      // put on it that looks like one.
      const el = splash;
      tell("ready", total);
      splash = null;
      if (!el) return;
      // The splash leaves with the transition its styles give it, and at
      // once when they give none.
      const gone = () => el.remove();
      const style = getComputedStyle(el);
      if (parseFloat(style.transitionDuration) > 0 && style.display !== "none") {
        el.addEventListener("transitionend", gone, { once: true });
        setTimeout(gone, 1000);
      } else gone();
    },
  };
  // @when soproWorker
  // The service worker of an application that has one. It is registered
  // once the application is on the page, so that the two do not compete
  // for the network, and the page tells it which build it runs.
  const workers = script.dataset.sw && navigator.serviceWorker;
  if (workers) {
    const hello = () => workers.controller && workers.controller.postMessage({ sopro: "hello", build: script.dataset.build });
    const register = (e) => {
      if (e.detail.state !== "ready") return;
      document.removeEventListener("sopro:boot", register);
      // In Safari register may never answer. A page that has its worker
      // does not wait for that to speak to it.
      hello();
      workers.register(script.dataset.sw, { updateViaCache: "none" }).then(hello, () => {});
    };
    workers.addEventListener("controllerchange", hello);
    document.addEventListener("sopro:boot", register);
  }
  // @when soproPWA
  // What an application asks about being installed and about its versions.
  // What happens before it asks is kept for when it does.
  {
    const sw = script.dataset.sw ? navigator.serviceWorker : null;
    const had = !!(sw && sw.controller);
    const kept = [];
    let notify = null, offer = null, applying = false;
    const say = (kind, a = 0, b = 0, text = "") => { if (notify) notify(kind, a, b, text); else kept.push([kind, a, b, text]); };
    addEventListener("beforeinstallprompt", (e) => { e.preventDefault(); offer = e; say("installable", 1); });
    addEventListener("appinstalled", () => { offer = null; say("installable", 0); say("installed", 1); });
    if (sw) {
      sw.addEventListener("message", (e) => {
        const m = e.data;
        if (!m || m.sopro !== "pwa") return;
        // The files that arrive while a version is in use are of the next.
        const next = (m.state === "preparing" || m.state === "failed") && sw.controller ? "next-" : "";
        say(next + m.state, m.done | 0, m.total | 0, m.error || "");
      });
      sw.addEventListener("controllerchange", () => {
        if (applying) location.reload(); else if (had) say("stale");
      });
      const waiting = (reg) => { if (reg.waiting && sw.controller) say("update", 1); };
      sw.ready.then((reg) => {
        waiting(reg);
        const follow = () => {
          const next = reg.installing;
          if (next) next.addEventListener("statechange", () => { if (next.state === "installed") waiting(reg); });
        };
        // A page loaded again while a version arrives finds it on its way:
        // the event that tells of it was for the page before.
        follow();
        reg.addEventListener("updatefound", follow);
      });
    }
    globalThis.soproPWA = (fn) => {
      notify = fn;
      if (!sw) say("unavailable");
      if (matchMedia("(display-mode: standalone)").matches || navigator.standalone) say("installed", 1);
      for (const m of kept.splice(0)) fn(...m);
      return (command) => {
        if (command === "install" && offer) {
          const e = offer;
          offer = null;
          say("installable", 0);
          e.prompt();
          e.userChoice.then((c) => say("choice", c.outcome === "accepted" ? 1 : 0), () => {});
        } else if (sw && command === "apply") {
          sw.getRegistration().then((reg) => {
            if (!reg || !reg.waiting) return;
            applying = true;
            reg.waiting.postMessage({ sopro: "apply" });
          });
        } else if (sw && command === "check") {
          sw.getRegistration().then((reg) => reg && reg.update()).catch(() => {});
        }
      };
    };
  }
  // @end
  boot();
})();
