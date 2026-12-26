// What the tutor holds on to as it is used: every page of it is opened, in
// cycles, and the heap after a collection is read at the end of each. It
// needs the tutor built with the tag diag (docs/site/diag_on.go).
scenario(async () => {
  const about = await fetch("/__about").then((r) => r.json());
  const frame = document.createElement("iframe");
  frame.style.cssText = "width:1200px;height:700px;border:0";
  frame.src = about.base;
  document.body.append(frame);
  await new Promise((resolve) => frame.addEventListener("load", resolve, { once: true }));
  const w = frame.contentWindow, d = frame.contentDocument;
  await until(() => d.documentElement.dataset.soproBoot === "ready", "the tutor starts");
  const index = await fetch(about.base + "static/search/en.json").then((r) => r.json());
  const pages = [...new Set(index.filter((e) => e[0] === "p").map((e) => e[1]))];
  const heap = () => {
    q("diag", d).click();
    const [, used, sys] = q("diag", d).textContent.match(/heap=(\d+) sys=(\d+)/);
    return { used: Number(used), sys: Number(sys) };
  };
  const go = async (path) => {
    w.history.pushState({}, "", about.base.replace(/\/$/, "") + path);
    w.dispatchEvent(new w.PopStateEvent("popstate"));
    await until(() => q("page-title", d) && d.querySelector("main"), "the page " + path);
    await sleep(about.pause);
  };
  const out = { pages: pages.length, startKB: Math.round(heap().used / 1024) };
  const used = [];
  for (let cycle = 1; cycle <= about.cycles; cycle++) {
    for (const path of pages) await go(path);
    await go("/");
    const h = heap();
    used.push(h.used);
    out["cycle" + cycle + "KB"] = Math.round(h.used / 1024);
    out.memoryKB = Math.round(h.sys / 1024);
  }
  out.growthPerCycleKB = Math.round((used.at(-1) - used[1]) / (used.length - 2) / 1024 * 10) / 10;
  return out;
});
