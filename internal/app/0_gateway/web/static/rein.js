// The one script of rein ui. On the page of a running action it follows
// the steps as the server sends them, one line per step, its outcome
// replacing its start as the CLI's line does, and reloads the page once
// the action has ended, which then shows the outcome; where the stream
// fails, it reloads the page every two seconds instead. Everything else on
// the pages works without it.
(function () {
  "use strict";
  var run = document.querySelector('.run[data-running="true"]');
  if (!run || !window.EventSource) {
    return;
  }
  var steps = run.querySelector(".steps");

  function lineOf(key) {
    var lines = steps.children;
    for (var index = 0; index < lines.length; index++) {
      if (lines[index].dataset.key === key) {
        return lines[index];
      }
    }
    var line = document.createElement("li");
    line.dataset.key = key;
    var text = document.createElement("span");
    text.className = "text";
    var note = document.createElement("span");
    note.className = "note muted";
    line.appendChild(text);
    line.appendChild(note);
    steps.appendChild(line);
    return line;
  }

  // the code a login asks for, as a step of its own: the code large, Copy
  // and Open GitHub, and where and until when to type it (D70)
  function codeOf(event) {
    var box = document.createElement("div");
    box.className = "device-code";
    var value = document.createElement("code");
    value.className = "code-value";
    value.textContent = event.code;
    var copy = document.createElement("button");
    copy.type = "button";
    copy.className = "secondary";
    copy.dataset.copy = event.code;
    copy.textContent = "Copy";
    var open = document.createElement("a");
    open.className = "button";
    open.href = event.link;
    open.target = "_blank";
    open.rel = "noopener";
    open.dataset.openLink = "";
    open.textContent = "Open GitHub";
    box.appendChild(value);
    box.appendChild(copy);
    box.appendChild(open);
    var hint = document.createElement("div");
    hint.className = "detail muted";
    hint.textContent = event.hint;
    var both = document.createDocumentFragment();
    both.appendChild(box);
    both.appendChild(hint);
    return both;
  }

  var source = new EventSource("/run/events?from=" + encodeURIComponent(run.dataset.from));
  source.addEventListener("step", function (message) {
    var event = JSON.parse(message.data);
    var line = lineOf(event.key);
    if (event.kind === "code") {
      line.className = "code";
      line.querySelector(".text").textContent = event.text;
      line.appendChild(codeOf(event));
      return;
    }
    if (event.kind === "detail") {
      var detail = document.createElement("div");
      detail.className = "detail muted";
      detail.textContent = event.detail;
      if (event.link) {
        var open = document.createElement("a");
        open.className = "button";
        open.href = event.link;
        open.target = "_blank";
        open.rel = "noopener";
        open.dataset.openLink = "";
        open.textContent = "Open";
        detail.appendChild(document.createTextNode(" "));
        detail.appendChild(open);
      }
      line.appendChild(detail);
      return;
    }
    if (event.kind === "note") {
      line.querySelector(".note").textContent = event.note;
      return;
    }
    line.className = event.kind;
    line.querySelector(".text").textContent = event.text;
  });
  source.addEventListener("end", function () {
    source.close();
    window.location.reload();
  });
  // where the stream cannot run, such as in a webview that does not carry it,
  // the page shows the steps so far each time it loads, so it loads again
  source.addEventListener("error", function () {
    source.close();
    window.setTimeout(function () {
      window.location.reload();
    }, 2000);
  });
})();

// Copy puts a code on the clipboard; where the clipboard API is refused,
// as the window's webview may on the app's own pages, a selected field is
// copied instead
document.addEventListener("click", function (event) {
  var button = event.target.closest ? event.target.closest("button[data-copy]") : null;
  if (!button) {
    return;
  }
  var text = button.dataset.copy;
  function copied() {
    button.textContent = "Copied";
    window.setTimeout(function () {
      button.textContent = "Copy";
    }, 2000);
  }
  function bySelection() {
    var field = document.createElement("textarea");
    field.value = text;
    field.setAttribute("readonly", "");
    field.style.position = "fixed";
    field.style.opacity = "0";
    document.body.appendChild(field);
    field.select();
    var done = false;
    try {
      done = document.execCommand("copy");
    } catch (error) {
      done = false;
    }
    document.body.removeChild(field);
    if (done) {
      copied();
    }
  }
  if (navigator.clipboard && navigator.clipboard.writeText) {
    navigator.clipboard.writeText(text).then(copied, bySelection);
    return;
  }
  bySelection();
});

// in the app's window a link out opens in the browser, never in the window
document.addEventListener("click", function (event) {
  var link = event.target.closest ? event.target.closest("a[data-open-link]") : null;
  if (!link || document.body.dataset.window !== "true") {
    return;
  }
  event.preventDefault();
  fetch("/open-link", { method: "POST", body: new URLSearchParams({ link: link.href }) });
});
