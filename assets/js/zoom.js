(function () {
  const dialog = document.createElement("dialog");
  dialog.className = "zoom";

  function open(link) {
    dialog.replaceChildren(link.querySelector("picture").cloneNode(true));
    dialog.showModal();
    history.pushState({ zoom: true }, "");
  }

  function closed() {
    if (history.state?.zoom) {
      history.back();
    }
  }

  function returned() {
    if (dialog.open) {
      dialog.close();
    }
  }

  function bind() {
    document.body.append(dialog);
    dialog.addEventListener("click", function () {
      dialog.close();
    });
    dialog.addEventListener("close", closed);
    window.addEventListener("popstate", returned);
    for (const link of document.querySelectorAll("a.zoom")) {
      link.addEventListener("click", function (event) {
        event.preventDefault();
        open(link);
      });
    }
  }

  bind();
})();
