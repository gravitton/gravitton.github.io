(function () {
  function focusCanvas(frame) {
    const page = frame.contentDocument;
    if (!page) {
      frame.focus();
      return;
    }

    const observer = new MutationObserver(focus);

    function focus() {
      const canvas = page.querySelector("canvas");
      if (canvas) {
        observer.disconnect();
        frame.focus();
        canvas.focus();
      }
    }

    observer.observe(page, { childList: true, subtree: true });
    focus();
  }

  function play(event) {
    if (event.metaKey || event.ctrlKey || event.shiftKey) {
      return;
    }

    event.preventDefault();
    const link = event.currentTarget;
    const screen = document.createElement("div");
    screen.className = link.className;
    const frame = document.createElement("iframe");
    frame.title = link.dataset.title;
    frame.src = link.href;
    frame.addEventListener("load", function () {
      focusCanvas(frame);
    });
    screen.append(frame);
    link.replaceWith(screen);
  }

  for (const link of document.querySelectorAll(".game a.screen")) {
    link.addEventListener("click", play);
  }
})();
