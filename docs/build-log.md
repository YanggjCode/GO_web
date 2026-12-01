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

## 第 2 步（当前）

在同一条请求线上补齐按编号的查、改、删。`main` 多注册 3 条路由。

| 接口 | Handler | Service | Store | 返回 |
|---|---|---|---|---|
| GET /api/v1/todos/{id} | TodoHandler.Get | TodoService.Get | Store.GetTodo | 一条 `Todo`；不存在则 404 |
| PATCH /api/v1/todos/{id} | TodoHandler.Update | TodoService.Update | Store.UpdateTodo | 更新后的 `Todo`。`title`、`done` 可只传一个；都没传则 400；标题为空则 400 |
| DELETE /api/v1/todos/{id} | TodoHandler.Delete | TodoService.Delete | Store.DeleteTodo | `{"id"}`；不存在则 404 |

编号不是正整数时返回 400，`message` 为「无效的待办编号」。存储仍是内存列表。

新增类型：`models.UpdateTodoRequest`。新增响应函数：`response.NotFound`。

## 之后每加一层

- 改 `docs/architecture.svg`
- 在本文件追加一节：加了什么、对应哪些目录/函数
