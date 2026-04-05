const dropzone = document.getElementById("dropzone");
const fileInput = document.getElementById("file-input");
const selectedFiles = document.getElementById("selected-files");
const activity = document.getElementById("activity");
const activityLabel = document.getElementById("activity-label");

const showActivity = (label) => {
  if (!activity) return;
  if (activityLabel && label) {
    activityLabel.textContent = label;
  }
  activity.hidden = false;
  document.body.classList.add("busy");
};

const renderSelectedFiles = (files) => {
  if (!selectedFiles) return;
  if (!files || files.length === 0) {
    selectedFiles.hidden = true;
    selectedFiles.replaceChildren();
    return;
  }

  const fragment = document.createDocumentFragment();

  Array.from(files)
    .slice(0, 4)
    .forEach((file) => {
      const chip = document.createElement("span");
      chip.className = "selected-file";
      chip.textContent = file.name;
      fragment.appendChild(chip);
    });

  if (files.length > 4) {
    const overflow = document.createElement("span");
    overflow.className = "selected-file";
    overflow.textContent = `+${files.length - 4} more`;
    fragment.appendChild(overflow);
  }

  selectedFiles.replaceChildren(fragment);
  selectedFiles.hidden = false;
};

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
      renderSelectedFiles(event.dataTransfer.files);
    }
  });

  fileInput.addEventListener("change", () => {
    const files = fileInput.files;
    setLabel(files?.length ?? 0);
    renderSelectedFiles(files);
  });
}

document.querySelectorAll("[data-copy]").forEach((button) => {
  button.addEventListener("click", async () => {
    const value = button.getAttribute("data-copy");
    if (!value) return;

    const originalText = button.textContent;
    try {
      await navigator.clipboard.writeText(value);
      button.textContent = "Copied";
      setTimeout(() => {
        button.textContent = originalText;
      }, 1400);
    } catch (_) {
      button.textContent = "Copy failed";
      setTimeout(() => {
        button.textContent = originalText;
      }, 1400);
    }
  });
});

document.querySelectorAll("form[data-pending-text]").forEach((form) => {
  form.addEventListener("submit", (event) => {
    const confirmMessage = form.getAttribute("data-confirm");
    if (confirmMessage && !window.confirm(confirmMessage)) {
      event.preventDefault();
      return;
    }

    const submitter = event.submitter || form.querySelector('button[type="submit"], input[type="submit"]');
    if (submitter) {
      if (!submitter.dataset.originalText) {
        submitter.dataset.originalText = submitter.textContent;
      }
      submitter.disabled = true;
      submitter.textContent = form.getAttribute("data-pending-text") || "Working...";
    }

    showActivity(form.getAttribute("data-activity-label") || "Working...");
  });
});
