// Engineering-only benchmark driver, injected by `sopro bench` into the
// page of benchmarks/app. It is never part of a built application.
"use strict";

// Count what would keep the CPU busy at rest. This script runs before the
// deferred application scripts, so the wrappers see every call.
const idle = { timers: 0, frames: 0 };
for (const name of ["setTimeout", "setInterval"]) {
  const original = window[name];
  window[name] = (...args) => { idle.timers++; return original(...args); };
}
const originalRAF = window.requestAnimationFrame;
window.requestAnimationFrame = (cb) => { idle.frames++; return originalRAF(cb); };

const q = (id) => document.querySelector(`[data-testid="${id}"]`);
const sleep = (ms) => new Promise((resolve) => setTimeout(resolve, ms));
const count = () => q("rows").children.length;
const click = (id) => q(id).click();
const expect = (cond, msg) => { if (!cond) throw new Error("bench check failed: " + msg); };
const probe = () => {
  click("probe");
  const m = q("probe-out").textContent.match(/callbacks=(\d+) sys=(\d+) heap=(\d+)/);
  return { callbacks: Number(m[1]), sys: Number(m[2]), heap: Number(m[3]) };
};

// Times fn including the style and layout work it causes.
const time = (fn) => {
  const start = performance.now();
  fn();
  document.body.offsetHeight; // force layout
  return performance.now() - start;
};

const REPEAT = 10;
const scenarios = {
  // Each entry: [setup, measured action, check].
  create1000: [() => click("clear"), () => click("create"), () => expect(count() === 1000, "1000 rows")],
  replace1000: [() => click("create"), () => click("create"), () => expect(count() === 1000, "1000 rows")],
  append1000: [() => { click("clear"); click("create"); }, () => click("append"), () => expect(count() === 2000, "2000 rows")],
  updateEvery10th: [() => click("create"), () => click("update-tenth"), () => expect(q("rows").children[0].textContent.includes("!"), "label updated")],
  swapRows: [() => click("create"), () => click("swap"), () => expect(count() === 1000, "1000 rows")],
  removeRow: [() => click("create"), () => click("remove"), () => expect(count() === 999, "999 rows")],
  clear1000: [() => click("create"), () => click("clear"), () => expect(count() === 0, "no rows")],
  mount100Rows: [() => { if (q("cycle")) click("toggle"); }, () => click("toggle"), () => expect(q("cycle").children.length === 100, "100 rows")],
  unmount100Rows: [() => { if (!q("cycle")) click("toggle"); }, () => click("toggle"), () => expect(!q("cycle"), "unmounted")],
};

const run = async () => {
  const startup = await new Promise((resolve, reject) => {
    const started = performance.now();
    const poll = () => {
      if (q("controls")) return resolve(performance.now());
      if (performance.now() - started > 20000) return reject(new Error("the app did not start"));
      setTimeout(poll, 1);
    };
    poll();
  });

  const samples = { startup: [startup] };
  for (const [name, [setup, action, check]] of Object.entries(scenarios)) {
    samples[name] = [];
    for (let i = 0; i < REPEAT; i++) {
      setup();
      document.body.offsetHeight;
      await sleep(0);
      samples[name].push(time(action));
      check();
    }
  }

  // One cell: too fast to time alone, so the mean of many.
  click("create");
  const n = 1000;
  const total = time(() => { for (let i = 0; i < n; i++) click("update-one"); });
  samples.updateOneCellMean = [total / n];
  click("clear");

  // Growth under repetition: the same work, many times, should not keep
  // adding listeners or memory.
  const cycle = () => { click("create"); click("clear"); click("toggle"); click("toggle"); };
  for (let i = 0; i < 10; i++) cycle(); // warm up: let the heap reach its working size
  const before = probe();
  for (let i = 0; i < 50; i++) cycle();
  const after = probe();

  // At rest nothing should be scheduled.
  await sleep(50);
  const idleBefore = { ...idle };
  await sleep(1000);
  const atRest = { timers: idle.timers - idleBefore.timers - 1, frames: idle.frames - idleBefore.frames };

  return {
    userAgent: navigator.userAgent,
    samples,
    growth: {
      callbacksBefore: before.callbacks, callbacksAfter: after.callbacks,
      sysBefore: before.sys, sysAfter: after.sys,
      heapBefore: before.heap, heapAfter: after.heap,
    },
    atRest, // timers excludes the driver's own sleep
  };
};

const post = (data) => fetch("/__result", { method: "POST", body: JSON.stringify(data) });
run().then((r) => post({ ok: true, ...r }), (err) => post({ ok: false, error: String(err) + "\n" + (err.stack || "") }));
