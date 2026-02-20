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
async function createFile(filename) {
  try {
    await fetch("createFile", {
      method: "POST",
      headers: {
        "Content-Type": "text/plain",
      },
      body: filename,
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
      createFile(filename);
      modal.close();
      fileInput.value = ""; // Clear the text box

      main.innerHTML = "";
      main.innerHTML = `
      <div
        id="homepage-container"
        style="white-space: pre; font-family: monospace; overflow-x: auto"
      ></div> `;
      loadText(filename);
    });
  }
  if (findFile) {
    newFile.addEventListener("click", () => {});
  }
});
