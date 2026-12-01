# 第 2 步加了什么（标签 `step-2`）

对照：`git checkout step-2`  
上一版：`git checkout step-1`

## 这一版新增（不是给 Todo 多几个列）

在同一条请求线上补「按编号」的查、改、删。

| 路径 | 新增内容 |
|---|---|
| `cmd/demo/main.go` | 多 3 条路由：`GET/PATCH/DELETE /todos/{id}` |
| `internal/models/todo.go` | `UpdateTodoRequest`（指针字段，才能只改一项） |
| `internal/database/database.go` | `GetTodo` / `UpdateTodo` / `DeleteTodo` / `findIndex` |
| `internal/services/todo_service.go` | `Get` / `Update` / `Delete`，以及 `ErrNotFound` 等 |
| `internal/handlers/todo_handler.go` | `Get` / `Update` / `Delete` / `todoID` |
| `pkg/response/response.go` | `NotFound`（404） |
| `internal/services/todo_service_test.go` | 服务层单测 |

## 接口（相对第 1 步新加）

- `GET /api/v1/todos/{id}`
- `PATCH /api/v1/todos/{id}`
- `DELETE /api/v1/todos/{id}`

## 怎么测

先 POST 创建，再 GET/PATCH/DELETE 那条的 `{id}`。  
浏览器直接打开根路径仍会 404，请用 `/api/v1/health` 或带 id 的 API。
