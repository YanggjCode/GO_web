const tokenKey = "demo-token";

const loginPanel = document.getElementById("login-panel");
const appPanel = document.getElementById("app-panel");
const loginError = document.getElementById("login-error");
const appError = document.getElementById("app-error");
const listEl = document.getElementById("list");
const who = document.getElementById("who");
const emptyHint = document.getElementById("empty-hint");
const listCount = document.getElementById("list-count");
const pageTitle = document.getElementById("page-title");
let doneFilter = "";
let currentView = "overview";

function token() {
  return localStorage.getItem(tokenKey) || "";
}

function setToken(value) {
  if (value) {
    localStorage.setItem(tokenKey, value);
  } else {
    localStorage.removeItem(tokenKey);
  }
}

function showLogin(message) {
  loginPanel.hidden = false;
  appPanel.hidden = true;
  loginError.textContent = message || "";
}

function showApp() {
  loginPanel.hidden = true;
  appPanel.hidden = false;
  if (appError) {
    appError.textContent = "";
  }
}

function setWho(name) {
  who.textContent = name;
}

async function request(method, path, body) {
  const headers = {};
  if (body !== undefined) {
    headers["Content-Type"] = "application/json";
  }
  if (token()) {
    headers.Authorization = "Bearer " + token();
  }
  const resp = await fetch(path, {
    method,
    headers,
    body: body !== undefined ? JSON.stringify(body) : undefined,
  });
  const payload = await resp.json();
  if (payload.code === 401) {
    setToken("");
    showLogin(payload.message || "请先登录");
    throw new Error(payload.message);
  }
  if (payload.code >= 400) {
    throw new Error(payload.message || "请求失败");
  }
  return payload.data;
}

function formatTime(value) {
  if (!value) {
    return "";
  }
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) {
    return "";
  }
  const pad = (n) => String(n).padStart(2, "0");
  return (
    date.getFullYear() +
    "-" +
    pad(date.getMonth() + 1) +
    "-" +
    pad(date.getDate()) +
    " " +
    pad(date.getHours()) +
    ":" +
    pad(date.getMinutes())
  );
}

function setFilter(value) {
  doneFilter = value || "";
  document.querySelectorAll("#filters button").forEach((el) => {
    el.classList.toggle("active", (el.getAttribute("data-done") || "") === doneFilter);
  });
}

function setView(name) {
  currentView = name;
  document.getElementById("view-overview").hidden = name !== "overview";
  document.getElementById("view-todos").hidden = name !== "todos";
  pageTitle.textContent = name === "overview" ? "概览" : "待办";
  document.querySelectorAll("#nav button").forEach((el) => {
    el.classList.toggle("active", el.getAttribute("data-view") === name);
  });
}

async function showView(name) {
  setView(name);
  if (name === "overview") {
    await loadOverview();
  } else {
    await loadTodos();
  }
}

async function login(event) {
  event.preventDefault();
  loginError.textContent = "";
  try {
    const data = await request("POST", "/api/v1/auth/login", {
      username: document.getElementById("username").value.trim(),
      password: document.getElementById("password").value,
    });
    setToken(data.token);
    setWho(data.user.username);
    showApp();
    await showView("overview");
  } catch (err) {
    loginError.textContent = err.message;
  }
}

async function loadOverview() {
  try {
    const todos = (await request("GET", "/api/v1/todos")) || [];
    const done = todos.filter((todo) => todo.done).length;
    document.getElementById("stat-all-value").textContent = String(todos.length);
    document.getElementById("stat-open-value").textContent = String(todos.length - done);
    document.getElementById("stat-done-value").textContent = String(done);
  } catch (err) {
    if (token()) {
      appError.textContent = err.message;
    }
  }
}

async function loadTodos() {
  appError.textContent = "";
  try {
    const params = new URLSearchParams();
    const keyword = document.getElementById("keyword").value.trim();
    if (keyword) {
      params.set("keyword", keyword);
    }
    if (doneFilter) {
      params.set("done", doneFilter);
    }
    const query = params.toString();
    const todos = await request("GET", "/api/v1/todos" + (query ? "?" + query : ""));
    listEl.innerHTML = "";
    (todos || []).forEach((todo) => {
      const li = document.createElement("li");
      if (todo.done) {
        li.className = "done";
      }
      const box = document.createElement("input");
      box.type = "checkbox";
      box.checked = todo.done;
      box.addEventListener("change", () => toggleTodo(todo.id, box.checked));
      const title = document.createElement("span");
      title.textContent = todo.title;
      const meta = document.createElement("span");
      meta.className = "meta";
      meta.textContent = formatTime(todo.created_at);
      const del = document.createElement("button");
      del.type = "button";
      del.className = "link";
      del.textContent = "删除";
      del.addEventListener("click", () => removeTodo(todo.id));
      li.append(box, title, meta, del);
      listEl.append(li);
    });
    const n = (todos || []).length;
    listCount.textContent = "共 " + n + " 条";
    emptyHint.hidden = n > 0;
  } catch (err) {
    if (token()) {
      appError.textContent = err.message;
    }
  }
}

async function toggleTodo(id, done) {
  try {
    await request("PATCH", "/api/v1/todos/" + id, { done });
    await loadTodos();
  } catch (err) {
    appError.textContent = err.message;
  }
}

async function removeTodo(id) {
  try {
    await request("DELETE", "/api/v1/todos/" + id);
    await loadTodos();
  } catch (err) {
    appError.textContent = err.message;
  }
}

async function restoreSession() {
  if (!token()) {
    showLogin("");
    return;
  }
  try {
    const me = await request("GET", "/api/v1/auth/me");
    setWho(me.username);
    showApp();
    await showView("overview");
  } catch (_err) {
    showLogin("");
  }
}

document.getElementById("login-form").addEventListener("submit", login);
document.getElementById("logout-btn").addEventListener("click", () => {
  setToken("");
  showLogin("");
});
document.getElementById("nav").addEventListener("click", async (event) => {
  const btn = event.target.closest("button[data-view]");
  if (!btn) {
    return;
  }
  await showView(btn.getAttribute("data-view"));
});
document.querySelectorAll(".stat").forEach((el) => {
  el.addEventListener("click", async () => {
    setFilter(el.getAttribute("data-jump") || "");
    document.getElementById("keyword").value = "";
    await showView("todos");
  });
});
document.getElementById("search-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  await loadTodos();
});
document.getElementById("filters").addEventListener("click", async (event) => {
  const btn = event.target.closest("button[data-done]");
  if (!btn) {
    return;
  }
  setFilter(btn.getAttribute("data-done") || "");
  await loadTodos();
});
document.getElementById("add-form").addEventListener("submit", async (event) => {
  event.preventDefault();
  const input = document.getElementById("title");
  appError.textContent = "";
  try {
    await request("POST", "/api/v1/todos", { title: input.value });
    input.value = "";
    await loadTodos();
  } catch (err) {
    appError.textContent = err.message;
  }
});

restoreSession();
