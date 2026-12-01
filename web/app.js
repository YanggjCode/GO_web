const tokenKey = "demo-token";

const loginPanel = document.getElementById("login-panel");
const appPanel = document.getElementById("app-panel");
const loginError = document.getElementById("login-error");
const appError = document.getElementById("app-error");
const listEl = document.getElementById("list");
const who = document.getElementById("who");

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
  appError.textContent = "";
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

async function login() {
  loginError.textContent = "";
  try {
    const data = await request("POST", "/api/v1/auth/login", {
      username: document.getElementById("username").value.trim(),
      password: document.getElementById("password").value,
    });
    setToken(data.token);
    who.textContent = "已登录：" + data.user.username;
    showApp();
    await loadTodos();
  } catch (err) {
    loginError.textContent = err.message;
  }
}

async function loadTodos() {
  appError.textContent = "";
  try {
    const todos = await request("GET", "/api/v1/todos");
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
      const del = document.createElement("button");
      del.type = "button";
      del.className = "link";
      del.textContent = "删除";
      del.addEventListener("click", () => removeTodo(todo.id));
      li.append(box, title, del);
      listEl.append(li);
    });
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
    who.textContent = "已登录：" + me.username;
    showApp();
    await loadTodos();
  } catch (_err) {
    showLogin("");
  }
}

document.getElementById("login-btn").addEventListener("click", login);
document.getElementById("logout-btn").addEventListener("click", () => {
  setToken("");
  showLogin("");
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
