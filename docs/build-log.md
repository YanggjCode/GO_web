# demo-go-rebuild 搭建记录

## 第 0 步

- 已删除 `demo-go-minimal` 和旧的 `demo-go-rebuild`
- 新建空目录 `demo-go-rebuild/`
- 设计图：`docs/architecture.svg`（第 0 版）

## 第 1 步

最小 Todo 服务已可运行。`main` 组装顺序：

`config.Load()` → `database.Connect()` → `NewTodoService` → `NewTodoHandler` → 注册 3 条路由 → `ListenAndServe`

| 接口 | Handler | Service | 返回 |
|---|---|---|---|
| GET /api/v1/health | TodoHandler.Health | 无 | `{status, name}` |
| GET /api/v1/todos | TodoHandler.List | TodoService.List | `[]Todo` |
| POST /api/v1/todos | TodoHandler.Create | TodoService.Create | 新 `Todo`；标题为空则 400 |

存储是内存列表，重启进程数据会没。默认端口 `8090`。

## 目标（先少后多）

一条请求线：

调用方 → cmd/demo（入口+路由） → handlers → services → database → models

旁边两个：`config` 启动时读一次；`pkg/response` 负责写 JSON。

只做 3 个接口：

- `GET /api/v1/health`
- `GET /api/v1/todos`
- `POST /api/v1/todos`

不做：登录、Casbin、Postgres、前端页面、第二个业务模块。

## 计划中的搭建顺序（看懂图之后才写）

1. `cmd/demo` 能响应 health
2. 拆出 `internal/config`
3. 打通 Todo：models → database → services → handlers → pkg/response

## 第 2 步

Git 快照：标签 `step-2`（与 `step-1` 分开，便于对照学习）。

在同一条请求线上补齐按编号的查、改、删。`main` 多注册 3 条路由。

| 接口 | Handler | Service | Store | 返回 |
|---|---|---|---|---|
| GET /api/v1/todos/{id} | TodoHandler.Get | TodoService.Get | Store.GetTodo | 一条 `Todo`；不存在则 404 |
| PATCH /api/v1/todos/{id} | TodoHandler.Update | TodoService.Update | Store.UpdateTodo | 更新后的 `Todo`。`title`、`done` 可只传一个；都没传则 400；标题为空则 400 |
| DELETE /api/v1/todos/{id} | TodoHandler.Delete | TodoService.Delete | Store.DeleteTodo | `{"id"}`；不存在则 404 |

编号不是正整数时返回 400，`message` 为「无效的待办编号」。存储仍是内存列表。

新增类型：`models.UpdateTodoRequest`。新增响应函数：`response.NotFound`。

每一步上传前必须有对应 `docs/step-N.md`，写清：加了哪些文件、加了哪些接口、怎么测。

- 第 1 步：`docs/step-1.md`（标签 `step-1`）
- 第 2 步：`docs/step-2.md`（标签 `step-2`）
- 第 3 步：`docs/step-3.md`（标签 `step-3`）
- 第 4 步：`docs/step-4.md`（标签 `step-4`）
- 第 5 步：`docs/step-5.md`（标签 `step-5`）
- 第 6 步：`docs/step-6.md`（标签 `step-6`）
- 第 7 步：`docs/step-7.md`（标签 `step-7`）
- 第 8 步：`docs/step-8.md`（标签 `step-8`）
- 第 9 步：`docs/step-9.md`（标签 `step-9`）

## 第 3 步

详细清单见 `docs/step-3.md`。

在 handlers 前面加一道门：`internal/middleware`。health 和 login 公开，其余要 `Authorization: Bearer <token>`。

浏览器打开根路径 `/` 以前会 404（没注册首页）。现已补 `GET /` 说明页。测第 3 步请用 `/api/v1/health`（200）和未登录的 `/api/v1/todos`（401）。

固定账号：`demo` / `123456`。token 存在 AuthService 的内存 map 里，重启失效。不是 JWT。

| 接口 | 是否要 token | Handler | Service | 返回 |
|---|---|---|---|---|
| POST /api/v1/auth/login | 否 | AuthHandler.Login | AuthService.Login | `{token, user}`；密码错 401 |
| GET /api/v1/auth/me | 是 | AuthHandler.Me | 无（从 context 取用户名） | `{username}` |
| 全部 /todos* | 是 | 同第 1/2 步 | 同第 1/2 步 | 没 token 或 token 无效 → 401 |

对照正式项目：`internal/middleware/auth_middleware.go` + `POST /api/v1/auth/login`。

## 第 4 步

详细清单见 `docs/step-4.md`。

加上页面：`web/index.html` + `app.js` + `style.css`。根路径 `/` 打开待办页。页面 `fetch` 现有 API，token 存在浏览器 `localStorage`。

没有新的业务接口。对照正式项目：`web/src/api` 调 `/api/v1`。

## 第 5 步

详细清单见 `docs/step-5.md`。

`internal/database` 从内存切片换成 SQLite 文件。默认路径 `./demo.db`，可用 `SQLITE_PATH` 覆盖。驱动是 `modernc.org/sqlite`（纯 Go，Windows 不用 CGO）。

页面和 API 没变。重启进程后待办还在；登录 token 仍在内存，要重新登录。

对照正式项目：还是 services 调 database，只是库从 Postgres 换成了本机文件。

## 第 6 步

详细清单见 `docs/step-6.md`。

`GET /api/v1/todos` 增加 `keyword`、`done` 查询参数。handler 读 URL，service 下传，database 拼 `WHERE`。页面加搜索框和全部/未完成/已完成。

对照正式项目：列表接口的 `keyword=` 过滤。

## 第 7 步

详细清单见 `docs/step-7.md`。

用户进 `users` 表。待办带 `user_id`。登录查库，不再写死账号。中间件把用户 id 放进 context，Todo 的 SQL 都加 `WHERE user_id = ?`。对照账号 `other` / `123456`。

token 仍在内存。密码明文，只为少一层。

对照正式项目：业务数据按当前登录用户过滤。

## 第 8 步

详细清单见 `docs/step-8.md`。

界面从第 4 步的小卡片换成后台壳：独立登录页、侧栏、顶栏、概览数字。API 没变。仍不是 Vue / TDesign。

对照正式项目：`web/` 的 layout + 多个视图，这里用静态 HTML 先做出形状。

## 第 9 步（当前）

详细清单见 `docs/step-9.md`。

`web/` 换成 Vue 3 + Vite + Vue Router + TDesign。开发时 `pnpm dev` 开 3999，把 `/api` 代理到 Go `:8090`。根路径提示去 Vue。API 没变。

对照正式项目：`web/pnpm dev` 代理到 `server`。

## 之后每加一层

- 改 `docs/architecture.svg`
- 在本文件追加一节：加了什么、对应哪些目录/函数
- 用新的 git 标签与上一版分开（step-1 / step-2 / …）
