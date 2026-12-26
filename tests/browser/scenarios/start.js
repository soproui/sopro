// How long an application takes to start, as a distribution: the time from
// the start of the navigation of a frame to the application having mounted
// its first screen, with nothing kept by the browser (cold), with its files
// kept (warm) and, for an installed application, from its service worker.
scenario(async () => {
  const about = await fetch("/__about").then((r) => r.json());
  const host = (mode) => fetch("/__mode?set=" + mode);
  const load = (keep) => new Promise((resolve, reject) => {
    const frame = document.createElement("iframe");
    frame.style.cssText = "width:1200px;height:700px;border:0";
    frame.src = about.base;
    document.body.append(frame);
    frame.scrollIntoView();
    const limit = setTimeout(() => { clearInterval(poll); const d = frame.contentDocument; reject(new Error("the application did not start in 20 s: " + (d ? JSON.stringify({ ...d.documentElement.dataset }) + " " + d.location.href + " " + d.body.innerHTML.slice(0, 200) : "no document"))); }, 20000);
    const poll = setInterval(() => {
      const d = frame.contentDocument;
      if (!d || !d.documentElement) return;
      // An application that does not use core.Mount (the counter, on the
      // bare engine) does not say it is ready: its first element does.
      if (about.first ? !q(about.first, d) : d.documentElement.dataset.soproBoot !== "ready") return;
      const ms = frame.contentWindow.performance.now();
      clearInterval(poll);
      clearTimeout(limit);
      if (keep) resolve({ ms, frame }); else { frame.remove(); resolve({ ms }); }
    }, 1);
  });
  const series = async (n) => {
    const all = [];
    for (let i = 0; i < n; i++) all.push((await load()).ms);
    all.sort((x, y) => x - y);
    const at = (p) => all[Math.min(all.length - 1, Math.floor(p * all.length))];
    return { min: all[0], median: at(0.5), p90: at(0.9), max: all.at(-1) };
  };
  const out = { loads: about.loads };
  const put = (name, s) => { for (const k in s) out[name + "_" + k] = Math.round(s[k] * 10) / 10; };

  let stage = "start";
  const measured = (async () => {
    if (!about.pwa) {
      stage = "cold";
      await host("cold");
      put("cold", await series(about.loads));
      stage = "warm";
      await host("warm");
      await load(); // fills what the browser keeps
      put("warm", await series(about.loads));
      return;
    }
    // An installed application: a first visit keeps the build, and the
    // loads measured are answered by the worker, with the host turned off.
    stage = "the first visit";
    await host("warm");
    const first = await load(true);
    const sw = first.frame.contentWindow.navigator.serviceWorker;
    stage = "the worker takes the page";
    for (let i = 0; !sw.controller; i++) {
      if (i > 600) throw new Error("no worker controls the page");
      await sleep(50);
    }
    stage = "the build is kept";
    await new Promise((resolve, reject) => {
      const ask = setInterval(() => sw.controller && sw.controller.postMessage({ sopro: "hello", build: first.frame.contentDocument.querySelector("script[data-build]").dataset.build }), 500);
      sw.addEventListener("message", (e) => {
        if (!e.data || e.data.sopro !== "pwa") return;
        if (e.data.state === "ready") { clearInterval(ask); resolve(); }
        if (e.data.state === "failed") { clearInterval(ask); reject(new Error("the build was not kept: " + e.data.error)); }
      });
    });
    first.frame.remove();
    stage = "installed";
    await host("offline");
    put("installed", await series(about.loads));
    await host("warm");
  })();
  await Promise.race([measured, sleep(about.limit * 1000).then(() => { throw new Error("stuck at: " + stage); })]);
  return out;
});
