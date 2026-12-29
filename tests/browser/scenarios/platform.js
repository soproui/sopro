// What the client and the DOM layer do only in a browser: a stream of
// events, the content of a file, a cookie, a copy outside a secure context.
scenario(async () => {
  const readyMs = await ready("open");
  const text = (id) => q(id).textContent;

  // The first answer comes in pieces cut in the middle of a letter and of a
  // line end, and ends; the second connection says there is no more.
  q("open").click();
  await until(() => text("state") === "2", "the stream ends: " + text("state"));
  equal(text("events"), "message:olá:|tick:one\ntwo:7|message:after:7|", "the events, in order");

  q("send").click();
  await until(() => text("fields") !== "", "the refusal");
  equal(text("fields"), "invalid already taken", "the errors of the fields");
  equal(text("told"), "422 3", "the headers of the answer");

  const choose = (bytes) => {
    const chosen = new DataTransfer();
    chosen.items.add(new File([new Uint8Array(bytes)], "a.csv", { type: "text/csv" }));
    q("file").files = chosen.files;
    q("file").dispatchEvent(new Event("change", { bubbles: true }));
  };
  choose([74, 111, 115, 0xe9]);
  await until(() => text("text") !== "" && text("legacy") !== "" && text("bytes") !== "", "the file is read");
  equal(text("text"), "not utf-8", "a file that is not UTF-8 says so");
  equal(text("legacy"), "José", "and is read in its encoding");
  equal(text("bytes"), "4 233", "its bytes");
  choose([0xef, 0xbb, 0xbf, 0xc3, 0xa9]);
  await until(() => text("text") === "é", "UTF-8, without its mark");

  document.cookie = "XSRF-TOKEN=ab%2Bc%3D";
  q("read-cookie").click();
  equal(text("cookie"), "ab+c=", "a cookie");

  // As in a page over plain HTTP. A script is not a user, so the browser's
  // own command is replaced by one that says what is selected.
  Object.defineProperty(navigator, "clipboard", { value: undefined, configurable: true });
  let selected = "";
  document.execCommand = (name) => {
    const area = document.activeElement;
    selected = name + " " + area.value.slice(area.selectionStart, area.selectionEnd);
    return true;
  };
  q("copy").focus();
  q("copy").click();
  equal(text("copied"), "true", "the copy is reported");
  equal(selected, "copy a\nb", "what was copied");
  assert(document.activeElement === q("copy"), "the focus comes back");
  assert(!document.querySelector("textarea"), "nothing is left in the page");

  equal(text("formats"), "2026-03-01 00:00 1,234.50", "a day is a day where the user is");

  const rows = () => [...q("grid").querySelectorAll("tbody tr[aria-rowindex]")];
  await until(() => rows().length === 2, "two rows");
  const [first, second] = rows();
  q("change").click();
  await until(() => rows()[0].textContent === "2", "the row that changed: " + rows()[0].textContent);
  assert(rows()[1] === second && rows()[0] !== first, "only it is drawn again");
  return { readyMs };
});
