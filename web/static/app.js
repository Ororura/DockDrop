const dropzone = document.getElementById("dropzone");
const fileInput = document.getElementById("file-input");

if (dropzone && fileInput) {
  const setLabel = (count) => {
    const title = dropzone.querySelector(".dropzone-title");
    if (!title) return;
    title.textContent = count > 0 ? `${count} file${count === 1 ? "" : "s"} selected` : "Drop files here";
  };

  ["dragenter", "dragover"].forEach((eventName) => {
    dropzone.addEventListener(eventName, (event) => {
      event.preventDefault();
      dropzone.classList.add("dragover");
    });
  });

  ["dragleave", "drop"].forEach((eventName) => {
    dropzone.addEventListener(eventName, (event) => {
      event.preventDefault();
      dropzone.classList.remove("dragover");
    });
  });

  dropzone.addEventListener("drop", (event) => {
    if (event.dataTransfer?.files?.length) {
      fileInput.files = event.dataTransfer.files;
      setLabel(event.dataTransfer.files.length);
    }
  });

  fileInput.addEventListener("change", () => {
    setLabel(fileInput.files?.length ?? 0);
  });
}

document.querySelectorAll("[data-copy]").forEach((button) => {
  button.addEventListener("click", async () => {
    const value = button.getAttribute("data-copy");
    if (!value) return;
    try {
      await navigator.clipboard.writeText(value);
      button.textContent = "Copied";
      setTimeout(() => {
        button.textContent = "Copy link";
      }, 1200);
    } catch (_) {
      button.textContent = "Copy failed";
    }
  });
});

document.querySelectorAll(".danger-form").forEach((form) => {
  form.addEventListener("submit", (event) => {
    if (!window.confirm("Delete this item permanently?")) {
      event.preventDefault();
    }
  });
});
