const findFile = document.getElementById("find-file");
const newFile = document.getElementById("new-file");
const modal = document.getElementById("file-modal");
const cancelBtn = document.getElementById("btn-cancel");
const confirmBtn = document.getElementById("btn-confirm");
const fileInput = document.getElementById("file-input");
const container = document.getElementById("homepage-container");
const main = document.getElementById("main-layout");

async function loadText(filename) {
  try {
    const response = await fetch(`../archive/${filename}.md`);
    const data = await response.text();
    container.innerText = data;
  } catch (error) {
    console.error("Error loading the text file:", error);
  }
}
async function postFile(filename, path, text) {
  try {
    await fetch(path, {
      method: "POST",
      headers: {
        "Content-Type": "text/plain",
      },
      body: filename + "\n" + text,
    });
  } catch (error) {
    console.error("erro: ", error);
  }
}

loadText("homepage");

document.addEventListener("DOMContentLoaded", () => {
  if (newFile) {
    newFile.addEventListener("click", () => {
      modal.showModal();
    });
  }
  if (cancelBtn) {
    cancelBtn.addEventListener("click", () => {
      modal.close();
      fileInput.value = ""; // Clear the text box so it's empty next time
    });
  }

  // 3. CAPTURE THE INPUT (CONFIRM)
  if (confirmBtn) {
    confirmBtn.addEventListener("click", () => {
      const filename = fileInput.value;
      postFile(filename, "createFile", "");
      modal.close();
      fileInput.value = ""; // Clear the text box

      main.innerHTML = "";
      main.innerHTML = `<div class="textarea-wrapper">
  <textarea class="full-width-element" placeholder="Type your message here..."></textarea>
  <button id="save" class="floating-btn">Save</button>
</div>`;
      loadText(filename);
      const textarea = document.querySelector(".full-width-element");
      const save = document.getElementById("save");
      if (save && textarea) {
        save.addEventListener("click", () => {
          postFile(filename, "saveFile", textarea.value);
        });
      }
    });
  }
  if (findFile) {
    newFile.addEventListener("click", () => {});
  }
});
