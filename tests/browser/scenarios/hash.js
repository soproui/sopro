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

  openMenu(d);
  // Navigation changes what is after the #, and nothing else.
  w.__marker = 1;
  // The page is in another area: its menu comes with the area.
  q("areas", d).querySelectorAll("a")[1].click();
  openMenu(d);
  menu(d, "#/ui/grid").click();
  equal(title(d), "DataGrid", "a page by its menu item");
  equal(w.location.pathname + w.location.hash, base + "/#/ui/grid", "the address of the page");
  equal(d.querySelector('a.sopro-nav-item[aria-current="page"]').getAttribute("href"), "#/ui/grid", "the menu follows");
  // The page that follows is whichever the catalog says.
  q("next", d).click();
  const after = w.location.hash;
  assert(after.startsWith("#/ui/") && after !== "#/ui/grid", "navigation from the application's own code: " + after);
  const afterTitle = title(d);
  assert(afterTitle && afterTitle !== "DataGrid", "which shows the page of that address: " + afterTitle);
  w.history.back();
  await until(() => title(d) === "DataGrid", "the back button");
  w.history.forward();
  await until(() => title(d) === afterTitle, "and forward");
  // An address typed, or a plain link: the page follows.
  w.location.hash = "#/ui/virtual";
  await until(() => title(d) === "VirtualList", "an address written by hand");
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

  // The "#" holds the address of the page, so a section has none: the index
  // of a page scrolls to a section and leaves the address alone.
  f = await loadFrame(1500, base + "/#/ui/grid", "page-title");
  d = f.contentDocument;
  w = f.contentWindow;
  assert(!d.querySelector(".doc-anchor"), "a section has no link to itself in hash mode");
  const lines = [...q("index", d).querySelectorAll("a")], heads = [...d.querySelectorAll(".doc-text h2[id]")];
  assert(lines.length > 1 && lines.every((a) => a.getAttribute("href") === "#/ui/grid"), "the lines of the index keep the address of the page");
  lines[1].click();
  await until(() => w.scrollY > 0 && Math.abs(heads[1].getBoundingClientRect().top) < 120, "a line of the index scrolls to its section");
  equal(w.location.hash, "#/ui/grid", "and the address stays");
  equal(title(d), "DataGrid", "on the same page");

  // The search: its index is a file, under the base, and a result opens a
  // page after the "#" and scrolls to its section.
  q("search-open", d).click();
  const found = () => [...q("search", d).querySelectorAll("[role=option]")];
  const field = () => q("search", d).querySelector(".sopro-palette-input");
  await until(() => field(), "the search opens");
  field().value = "maxsize";
  field().dispatchEvent(new w.Event("input", { bubbles: true }));
  await until(() => found().length > 0 && found()[0].textContent.includes("MaxSize"), "the index is found under the base");
  found()[0].click();
  await until(() => title(d) === "FileUpload", "a result opens its page");
  equal(w.location.pathname + w.location.hash, base + "/#/ui/upload", "after the #");
  // The section is near the end of its page: it goes to the top, or as far as the page scrolls.
  const atEnd = () => w.scrollY + w.innerHeight >= d.documentElement.scrollHeight - 2;
  await until(() => w.scrollY > 0 && (Math.abs(d.getElementById("properties-and-methods").getBoundingClientRect().top) < 120 || atEnd()), "and scrolls to its section");
  f.remove();

  f = await loadFrame(1100, base + "/#/nowhere", "page-title");
  equal(title(f.contentDocument), "Page not found", "an unknown address shows the application's own page");
  f.remove();
  return {};
});
