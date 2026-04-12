const url = "/bookmark";

function createDeleteBtn(id) {
  const button = document.createElement("button");
  button.textContent = "Delete";
  button.className = "bookmarkDeleteBtn";
  button.setAttribute("data-id", id);
  button.addEventListener("click", async function (e) {
    try {
      const response = await fetch(url + `?id=${id}`, {
        method: "DELETE",
        headers: { "Content-Type": "application/json" },
      });
      if (response.ok) {
        location.reload();
      }
    } catch (error) {
      console.error("Delete failed:", error);
    }
  });
  return button;
}

function createBookmarkDiv(id, title, url) {
  const div = document.createElement("div");
  div.innerHTML = `
    <a href = ${url}>
      <span class="bookmarkTitle"> ${title} </span>
      <span class="bookmarkUrl"> ${url} </span>
    </a>
  `;
  div.appendChild(createDeleteBtn(id));
  return div;
}

document.addEventListener("DOMContentLoaded", async function () {
  try {
    const response = await fetch(url, { method: "GET" });
    const data = await response.json();
    data.forEach(({ id, title, url }) => {
      const div = createBookmarkDiv(id, title, url);
      document
        .querySelector("#bookmark_list")
        .appendChild(document.createElement("li").appendChild(div));
    });
  } catch (error) {
    console.error(error);
  }
});

const dialog = document.getElementById("inputDialog");
const form = document.getElementById("popupForm");

document.getElementById("openDialog").addEventListener("click", () => {
  dialog.showModal();
});

document.getElementById("cancelBtn").addEventListener("click", () => {
  dialog.close();
});

form.addEventListener("submit", async (e) => {
  const data = {
    title: document.getElementById("titleInput").value,
    url: document.getElementById("urlInput").value,
  };

  try {
    const response = await fetch(url, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(data),
    });

    if (response.ok) {
      form.reset();
      location.reload();
    }
  } catch (error) {
    console.error("Fetch failed:", error);
  }
});
