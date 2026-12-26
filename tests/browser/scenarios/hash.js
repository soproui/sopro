// An application built with -routes hash, on a host that answers only for
// the files it has: the address of a page is after the "#".
scenario(async () => {
  const base = "/app";
  const title = (doc) => q("page-title", doc).textContent;
  const menu = (doc, href) => [...doc.querySelectorAll("a.sopro-nav-item")].find((a) => a.getAttribute("href") === href);

  let f = await loadFrame(1100, base + "/", "page-title");
  let d = f.contentDocument, w = f.contentWindow;
  equal(title(d), "Sopro UI", "the first page");
  equal(w.location.pathname + w.location.hash, base + "/", "the address of the first page");
  assert([...d.querySelectorAll("a.sopro-nav-item, a.doc-card")].every((a) => a.getAttribute("href").startsWith("#/")),
    "every link to a page is after the #");
  equal(d.querySelector('a.sopro-nav-item[aria-current="page"]').getAttribute("href"), "#/", "the current item");
  // Files are not pages: they keep their address under the base.
  const logo = d.querySelector("img.doc-logo");
  equal(logo.getAttribute("src"), base + "/static/logo.png", "an image of the application");
  await until(() => logo.complete && logo.naturalWidth > 0, "the image loads");

  // Navigation changes what is after the #, and nothing else.
  w.__marker = 1;
  menu(d, "#/ui/grid").click();
  equal(title(d), "Data grid", "a page by its menu item");
  equal(w.location.pathname + w.location.hash, base + "/#/ui/grid", "the address of the page");
  equal(d.querySelector('a.sopro-nav-item[aria-current="page"]').getAttribute("href"), "#/ui/grid", "the menu follows");
  q("next", d).click();
  equal(w.location.hash, "#/ui/virtual", "navigation from the application's own code");
  w.history.back();
  await until(() => title(d) === "Data grid", "the back button");
  w.history.forward();
  await until(() => title(d) === "Long lists", "and forward");
  // An address typed, or a plain link: the page follows.
  w.location.hash = "#/ui/tree";
  await until(() => title(d) === "Tree", "an address written by hand");
  equal(w.__marker, 1, "all of it without reloading");
  f.remove();

  // A deep link, and a reload of it: the host is asked for the same file.
  equal((await fetch(base + "/ui/tree")).status, 404, "the host has no file for a route");
  f = await loadFrame(1100, base + "/#/ui/tabs?x=1", "page-title");
  d = f.contentDocument;
  w = f.contentWindow;
  equal(title(d), "Tabs", "a deep link shows its page");
  equal(w.location.pathname + w.location.hash, base + "/#/ui/tabs?x=1", "and keeps its address");
  f.remove();

  f = await loadFrame(1100, base + "/#/nowhere", "page-title");
  equal(title(f.contentDocument), "Page not found", "an unknown address shows the application's own page");
  f.remove();
  return {};
});
