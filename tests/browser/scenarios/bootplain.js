// The start of an application built without a splash screen: nothing is
// shown while it loads, and a failure is still told.
scenario(async () => {
  const host = (mode) => fetch("/__mode?set=" + mode).then((r) => r.text());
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
  const state = (d) => d.documentElement.dataset.soproBoot;

  await host("slow");
  let f = await open("/app/");
  let d = f.contentDocument, w = f.contentWindow;
  assert(!d.querySelector("[data-sopro-splash]"), "no splash was written");
  assert(![...d.querySelectorAll("link[rel=stylesheet]")].some((l) => l.href.includes("splash")), "nor its styles");
  await until(() => state(d) === "loading" && +d.documentElement.style.getPropertyValue("--sopro-load-progress") > 0.1, "the page still says how the start is going");
  await until(() => state(d) === "ready" && q("page-title", d), "and when it is ready");
  f.remove();

  await host("refuse");
  f = await open("/app/");
  d = f.contentDocument; w = f.contentWindow;
  await until(() => state(d) === "failed", "the start fails");
  const box = d.querySelector("[data-sopro-boot-error]");
  assert(box && box.getAttribute("role") === "alert", "the page says so, as an alert");
  // With no splash to say where the application keeps its language, the
  // words are in the first language the browser asks for that Sopro has.
  const words = {
    en: ["The application could not be loaded.", "Try again"],
    es: ["No se pudo cargar la aplicación.", "Reintentar"],
    pt: ["Não foi possível carregar a aplicação.", "Tentar de novo"],
  }[(w.navigator.languages[0] || "en").split("-")[0]] || ["The application could not be loaded.", "Try again"];
  equal(box.querySelector("p").textContent, words[0], "in words, in the language of the browser");
  const retry = box.querySelector("button");
  equal(retry.textContent, words[1], "with a way to try again");
  await host("ok");
  retry.click();
  await until(() => state(d) === "ready" && q("page-title", d), "which starts the application");
  assert(!d.querySelector("[data-sopro-boot-error]"), "and the message is gone");
  f.remove();
});
