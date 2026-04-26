const endpoint = "/bookmark",
  list = document.getElementById("bookmarkList"),
  dialog = document.getElementById("inputDialog"),
  form = document.getElementById("popupForm"),
  titleInput = document.getElementById("titleInput"),
  urlInput = document.getElementById("urlInput");

function createDeleteBtn(id, node) {
  const button = document.createElement("button");
  button.textContent = "Delete";
  button.className = "bookmarkDeleteBtn";
  button.dataset.id = id;
  button.addEventListener("click", async () => {
    try {
      const response = await fetch(`${endpoint}?id=${encodeURIComponent(id)}`, {
        method: "DELETE",
      });
      if (response.ok) node.remove();
    } catch (error) {
      console.error("Delete failed:", error);
    }
  });
  return button;
}

function createBookmarkNode({ id, title, url }) {
  const item = document.createElement("li"),
    container = document.createElement("div"),
    link = document.createElement("a"),
    titleNode = document.createElement("span"),
    urlNode = document.createElement("span");
  titleNode.className = "bookmarkTitle";
  urlNode.className = "bookmarkUrl";
  item.className = "bookmarkItem";
  container.className = "bookmarkContainer";
  link.href = url;
  titleNode.textContent = title;
  urlNode.textContent = url;
  link.append(titleNode, urlNode);
  container.append(link);
  const deleteBtn = createDeleteBtn(id, item);
  container.append(deleteBtn);
  item.append(container);
  container.addEventListener("mouseover", () => {
    deleteBtn.setAttribute("style", "visibility: visible;");
  });
  container.addEventListener("mouseleave", () => {
    deleteBtn.setAttribute("style", "visibility: hidden;");
  });

  return item;
}

async function loadBookmarks() {
  try {
    const response = await fetch(endpoint, {
      headers: { Accept: "application/json" },
    });
    if (!response.ok) return;
    const data = await response.json(),
      fragment = document.createDocumentFragment(),
      items = Array.isArray(data) ? data : [];
    for (const bookmark of items) fragment.append(createBookmarkNode(bookmark));
    list.replaceChildren(fragment);
  } catch (error) {
    console.error(error);
  }
}

document
  .getElementById("openDialog")
  .addEventListener("click", () => dialog.showModal());
document
  .getElementById("cancelBtn")
  .addEventListener("click", () => dialog.close());
form.addEventListener("submit", async (event) => {
  event.preventDefault();
  const payload = { title: titleInput.value, url: urlInput.value };
  try {
    const response = await fetch(endpoint, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    if (!response.ok) return;
    const created = await response.json();
    list.prepend(createBookmarkNode(created));
    form.reset();
    dialog.close();
    titleInput.focus();
  } catch (error) {
    console.error("Fetch failed:", error);
  }
});
loadBookmarks();
