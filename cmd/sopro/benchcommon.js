// Engineering-only benchmark support, injected by `sopro bench` before the
// driver of the chosen suite. It is never part of a built application.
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

// Waits for the application, then times every scenario REPEAT times. A
// scenario is [setup, measured action, check].
const measure = async (ready, scenarios) => {
  const startup = await new Promise((resolve, reject) => {
    const started = performance.now();
    const poll = () => {
      if (q(ready)) return resolve(performance.now());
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
  return samples;
};

// What 50 repetitions of cycle leave behind, after a warm-up that lets the
// heap reach its working size.
const growthOf = (cycle) => {
  for (let i = 0; i < 10; i++) cycle();
  const before = probe();
  for (let i = 0; i < 50; i++) cycle();
  const after = probe();
  return {
    callbacksBefore: before.callbacks, callbacksAfter: after.callbacks,
    sysBefore: before.sys, sysAfter: after.sys,
    heapBefore: before.heap, heapAfter: after.heap,
  };
};

// At rest nothing should be scheduled. timers excludes the driver's sleep.
const atRest = async () => {
  await sleep(50);
  const before = { ...idle };
  await sleep(1000);
  return { timers: idle.timers - before.timers - 1, frames: idle.frames - before.frames };
};

const report = (run) => {
  const post = (data) => fetch("/__result", { method: "POST", body: JSON.stringify(data) });
  run().then((r) => post({ ok: true, userAgent: navigator.userAgent, ...r }),
    (err) => post({ ok: false, error: String(err) + "\n" + (err.stack || "") }));
};
