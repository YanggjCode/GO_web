# 第 1 步加了什么（标签 `step-1`）

对照：`git checkout step-1`

## 这一版新增

从空目录搭出最小 Todo 服务：只能探活、列表、创建。

| 路径 | 包 | 作用 |
|---|---|---|
| `cmd/demo/main.go` | `main` | 组装 + 注册 3 条路由 + 启动 |
| `internal/config/config.go` | `config` | `Load()` 读端口，默认 8090 |
| `internal/models/todo.go` | `models` | `Todo`、`CreateTodoRequest` |
| `internal/database/database.go` | `database` | 内存列表：`Connect` / `ListTodos` / `CreateTodo` |
| `internal/services/todo_service.go` | `services` | `List` / `Create`，空标题报错 |
| `internal/handlers/todo_handler.go` | `handlers` | `Health` / `List` / `Create` |
| `pkg/response/response.go` | `response` | `{code, message, data}` |

## 接口

- `GET /api/v1/health`
- `GET /api/v1/todos`
- `POST /api/v1/todos`

## 怎么测

浏览器打开：`http://127.0.0.1:8090/api/v1/health`  
不要只打开 `http://127.0.0.1:8090/`（第 1 版根路径没有页面）。
