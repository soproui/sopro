// Sopro bridge: starts the WebAssembly application. Vanilla JS, no dependencies.
// Expects the compiler's wasm_exec.js (which defines the global `Go`) to be
// loaded first, and the application URL in this script's data-wasm attribute.
(() => {
  "use strict";
  const url = document.currentScript.dataset.wasm;
  // @when soproStore
  // Preferences. localStorage throws when storage is blocked or full, and an
  // exception crossing into WebAssembly would stop the application, so the
  // failures are turned into values here.
  globalThis.soproStore = {
    get: (key) => { try { return localStorage.getItem(key); } catch { return null; } },
    set: (key, value) => { try { localStorage.setItem(key, value); return true; } catch { return false; } },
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
    const end = (status, body, error) => {
      if (live) {
        live = false;
        done(status, body, error);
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
      .then((response) => response.text().then((body) => end(response.status, body, null)))
      .catch((error) => end(0, "", failed(error)));
    return () => { drop(); controller.abort(); };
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
    // Shows floating next to anchor and keeps it there while the page
    // scrolls or resizes. placement is top, bottom, start or end; the
    // opposite side is used when the preferred one has no room, and the
    // result is kept inside the viewport. Returns the function that hides it.
    anchor: (anchor, floating, placement) => {
      const gap = 6, edge = 8;
      const place = () => {
        const a = anchor.getBoundingClientRect();
        // data-fit makes a list as wide as the control it belongs to.
        if (floating.dataset.fit !== undefined) floating.style.width = a.width + "px";
        const w = floating.offsetWidth, h = floating.offsetHeight;
        const vw = document.documentElement.clientWidth, vh = document.documentElement.clientHeight;
        const rtl = getComputedStyle(anchor).direction === "rtl";
        let side = placement;
        if (side === "start") side = rtl ? "right" : "left";
        if (side === "end") side = rtl ? "left" : "right";
        const room = { top: a.top, bottom: vh - a.bottom, left: a.left, right: vw - a.right };
        const need = side === "top" || side === "bottom" ? h + gap : w + gap;
        const opposite = { top: "bottom", bottom: "top", left: "right", right: "left" }[side];
        if (room[side] < need && room[opposite] > room[side]) side = opposite;
        let x, y;
        if (side === "top" || side === "bottom") {
          x = a.left + (a.width - w) / 2;
          y = side === "top" ? a.top - h - gap : a.bottom + gap;
        } else {
          x = side === "left" ? a.left - w - gap : a.right + gap;
          y = a.top + (a.height - h) / 2;
        }
        x = Math.max(edge, Math.min(x, vw - w - edge));
        y = Math.max(edge, Math.min(y, vh - h - edge));
        floating.style.left = x + "px";
        floating.style.top = y + "px";
        floating.dataset.side = side;
      };
      // The top layer puts it above dialogs and outside any clipping
      // ancestor; without it a fixed position does most of the job.
      if (floating.showPopover) { try { floating.showPopover(); } catch {} }
      place();
      addEventListener("scroll", place, true);
      addEventListener("resize", place);
      return () => {
        removeEventListener("scroll", place, true);
        removeEventListener("resize", place);
        if (floating.hidePopover) { try { floating.hidePopover(); } catch {} }
      };
    },
  };
  const go = new Go();
  const load = async () => {
    const response = fetch(url);
    try {
      return await WebAssembly.instantiateStreaming(response, go.importObject);
    } catch (err) {
      // Servers that do not send `Content-Type: application/wasm` make the
      // streaming path fail; compile from the full buffer instead.
      const bytes = await (await fetch(url)).arrayBuffer();
      return WebAssembly.instantiate(bytes, go.importObject);
    }
  };
  load().then(({ instance }) => go.run(instance));
})();
