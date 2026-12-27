// An application built with -base and -fallback, served the way GitHub
// Pages serves a project: under a path, with 404.html for unknown paths.
scenario(async () => {
  const base = "/sopro";
  const title = (doc) => q("page-title", doc).textContent;
  const menu = (doc, href) => [...doc.querySelectorAll("a.sopro-nav-item")].find((a) => a.getAttribute("href") === href);

  // The entry point.
  let f = await loadFrame(1100, base + "/", "page-title");
  let d = f.contentDocument, w = f.contentWindow;
  equal(title(d), "Sopro UI", "the first page under the base");
  equal(w.location.pathname, base + "/", "the address keeps the base");
  equal(d.querySelector('a.sopro-nav-item[aria-current="page"]').getAttribute("href"), base + "/", "the current item");
  assert([...d.querySelectorAll("a.sopro-nav-item, a.doc-card")].every((a) => a.getAttribute("href").startsWith(base + "/")),
    "every link carries the base");
  assert([...d.querySelectorAll("link[rel=stylesheet], script[src]")].every((el) => (el.getAttribute("href") || el.getAttribute("src")).startsWith(base + "/assets/")),
    "the assets are loaded from under the base");
  // Static files: the page icon and an image the application points to.
  equal(d.querySelector("link[rel=icon]").getAttribute("href"), base + "/static/favicon.png", "the page icon");
  assert(/^v\d+\.\d+\.\d+(-dev)? · test-revision$/.test(q("version", d).textContent), "the version and the revision of the build: " + q("version", d).textContent);
  const logo = d.querySelector("img.doc-logo");
  equal(logo.getAttribute("src"), base + "/static/logo.png", "an image under the base");
  await until(() => logo.complete && logo.naturalWidth > 0, "the image loads");

  // Navigation writes the base into the address and keeps it out of the routes.
  w.__marker = 1;
  openMenu(d);
  // The page is in another area: its menu comes with the area.
  q("areas", d).querySelectorAll("a")[1].click();
  openMenu(d);
  menu(d, base + "/ui/grid").click();
  equal(title(d), "Data grid", "a page by its menu item");
  equal(w.location.pathname, base + "/ui/grid", "the address of the page");
  // The page that follows is whichever the catalog says.
  q("next", d).click();
  const after = w.location.pathname;
  assert(after.startsWith(base + "/ui/") && after !== base + "/ui/grid", "navigation from the application's own code: " + after);
  const afterTitle = title(d);
  assert(afterTitle && afterTitle !== "Data grid", "which shows the page of that address: " + afterTitle);
  w.history.back();
  await until(() => title(d) === "Data grid", "the back button");
  equal(w.__marker, 1, "without reloading");
  f.remove();

  // A deep link: the host answers 404 with the fallback, and the page shows.
  const status = (await fetch(base + "/ui/tree")).status;
  equal(status, 404, "the host has no file for a route");
  f = await loadFrame(1100, base + "/ui/tree?x=1", "page-title");
  d = f.contentDocument;
  equal(title(d), "Tree", "a deep link shows its page");
  equal(f.contentWindow.location.pathname + f.contentWindow.location.search, base + "/ui/tree?x=1", "and keeps its address");
  f.remove();

  f = await loadFrame(1100, base + "/nowhere", "page-title");
  equal(title(f.contentDocument), "Page not found", "an unknown path shows the application's own page");
  assert(f.contentDocument.body.textContent.includes("/nowhere") && !f.contentDocument.body.textContent.includes(base + "/nowhere"),
    "which names the path inside the application");
  f.remove();
  return {};
});
