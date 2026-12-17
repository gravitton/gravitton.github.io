(function () {
  const dialog = document.createElement("dialog");
  dialog.className = "zoom";

  function open(link) {
    const picture = link.querySelector("picture").cloneNode(true);
    const image = link.querySelector("img");
    dialog.style.setProperty("--width", image.naturalWidth + "px");
    dialog.style.setProperty("--ratio", image.naturalWidth / image.naturalHeight);
    dialog.replaceChildren(picture);
    dialog.showModal();
    dialog.scrollLeft = (dialog.scrollWidth - dialog.clientWidth) / 2;
    dialog.scrollTop = (dialog.scrollHeight - dialog.clientHeight) / 2;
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
