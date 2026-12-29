// A build with a service worker, and then `sopro dev` at the same address:
// the worker of the build would go on showing what it kept. The one that
// takes its place loads every page of the address again, this one too, so
// the scenario goes on from where it was.
scenario(async () => {
  const frame = document.createElement("iframe");
  frame.style.cssText = "width:1000px;height:500px;border:0";
  const shown = () => {
    const d = frame.contentDocument;
    if (!d) return "no document";
    return [d.URL, "boot " + d.documentElement.dataset.soproBoot, "of the build " + !!d.querySelector("meta[name=sopro-revision]")].join(" | ");
  };
  const long = async (fn, msg, seconds = 30) => {
    for (const end = performance.now() + seconds * 1000; ;) {
      try { return await until(fn, msg); } catch (error) {
        if (performance.now() > end) throw new Error(error.message + "; the frame: " + shown());
      }
    }
  };
  const built = () => {
    const d = frame.contentDocument;
    return d && d.documentElement.dataset.soproBoot === "ready" ? !!d.querySelector("meta[name=sopro-revision]") : null;
  };
  const from = sessionStorage.getItem("developing-from");
  if (!from) {
    for (const reg of await navigator.serviceWorker.getRegistrations()) await reg.unregister();
    for (const name of await caches.keys()) await caches.delete(name);
    frame.src = "/plain";
    document.body.append(frame);
    await long(() => built() === true, "the build");
    await frame.contentWindow.navigator.serviceWorker.ready;
    await long(async () => (await (await caches.open((await caches.keys()).find((k) => !k.endsWith(":notes")))).keys()).length > 5, "its worker keeps it");
    sessionStorage.setItem("developing-from", Date.now());
    await fetch("/__mode?set=dev");
    frame.src = "/plain?again";
  } else {
    frame.src = "/plain?again";
    document.body.append(frame);
  }
  // A browser looks for another worker when it thinks fit: Chrome waits for
  // the one it has to be idle.
  await long(() => built() === false, "what is being developed is shown, with nobody clearing anything", 80);
  await long(async () => (await navigator.serviceWorker.getRegistrations()).length === 0, "the worker left");
  equal((await caches.keys()).filter((k) => k.startsWith("sopro:/:")).join(), "", "and what it kept");
  return { seconds: Math.round((Date.now() - (from || sessionStorage.getItem("developing-from"))) / 1000) };
});
