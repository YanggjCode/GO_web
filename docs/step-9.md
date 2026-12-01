# 第 9 步加了什么（当前工作区）

上一版快照：`git checkout step-8`  
本步标签：`step-9`

## 为什么现在才加 Vue？

第 4 / 8 步的 HTML 只是为了看见 API。界面粗糙是因为没有组件库。正式项目 `web/` 用的是 Vue 3 + Vite + Vue Router + TDesign。这一步才把这一层接上。

Go 的 `/api/v1` **没改**。浏览器不再打开 Go 的 8090 首页，而是打开 Vite。

## 现在要开两个进程

在 `demo-go-rebuild` 目录：

```powershell
go run ./cmd/demo
```

另开一个终端：

```powershell
cd web
pnpm install
pnpm dev
```

浏览器打开：

http://127.0.0.1:3999/

账号仍是 `demo` / `123456`，对照 `other` / `123456`。

Vite 把 `/api` 转到 `http://127.0.0.1:8090`。Go 必须用默认端口 8090（不要再开 8094，否则页面登录会失败）。

打开 http://127.0.0.1:8090/ 只会看到一行说明：页面已经改到 3999。

## 这一版新增

| 路径 | 改动 |
|---|---|
| `web/` | 换成 Vite + Vue 3 工程（删掉原来的 `index.html`/`app.js`/`style.css` 用法） |
| `web/src/api/` | axios 调 `/api/v1`，token 仍放 `localStorage` |
| `web/src/router/` | `/login`、`/overview`、`/todos` |
| `web/src/layouts/AppLayout.vue` | TDesign 侧栏 + 顶栏 |
| `web/src/views/` | 登录、概览、待办 |
| `cmd/demo/main.go` | 不再提供 `/app.js`、`/style.css` |
| `internal/handlers/static.go` | 根路径提示去 3999 |

没加 Pinia。用户名登录后调 `/api/v1/auth/me` 即可。

## 对照正式项目

| 正式项目 | 这一步 |
|---|---|
| `web/` + `pnpm dev` 端口 3998 | `web/` + `pnpm dev` 端口 3999 |
| proxy `/api` → `:8069` | proxy `/api` → `:8090` |
| Vue Router + TDesign | 同样，只少菜单权限和 Pinia |

## 怎么测

1. 两个进程都起来  
2. 3999 应看到 TDesign 登录卡片，不是第 8 步手写 CSS  
3. 登录后概览有数字，点「未完成」进入待办筛选  
4. 添加、勾选、删除、搜索仍走原来的 API  
5. `cd web && pnpm build` 应能通过  
