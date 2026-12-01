# 第 7 步加了什么（当前工作区）

上一版快照：`git checkout step-6`  
本步标签：`step-7`

## 页面上能看见什么变化？

登录页多了一行对照账号：`other` / `123456`。

用 `demo` 登录，看到的是 demo 的待办。退出后再用 `other` 登录，列表是空的（或只有 other 自己加的），看不到 demo 的条目。旧数据会归到 demo（第 5 步库里还没有 `user_id` 时，启动会自动补上并默认属于 demo）。

## 这一版改了什么

没有新路由。变化是：用户进数据库，待办带主人。

| 路径 | 改动 |
|---|---|
| `internal/database/database.go` | 新表 `users`；`todos.user_id`；查改删都带 `user_id` |
| `internal/services/auth_service.go` | 登录查 `users` 表，不再写死 `demo` |
| `internal/middleware/auth.go` | context 里放用户 id + 用户名 |
| `internal/handlers/todo_handler.go` | 所有 Todo 操作带上当前用户 id |
| `web/index.html` | 提示对照账号 |

启动时写入两个教学账号（已存在则跳过）：

- `demo` / `123456`
- `other` / `123456`

密码明文存在 SQLite 里，只为了少一层概念。正式项目会哈希。token 仍在内存，重启要重新登录。

看别人的待办（Get / 改 / 删）一律当 404，不告诉你这条存在。

## 对照正式项目

正式项目的业务数据也按当前登录用户（或权限）过滤。这一步只练：中间件认出是谁 → handler 把 user id 传下去 → SQL `WHERE user_id = ?`。

## 怎么测

```powershell
go run ./cmd/demo
```

浏览器打开（常用 8094）：

http://127.0.0.1:8094/

1. `demo` / `123456` 登录，确认能看到自己之前的待办，再加一条「demo可见」  
2. 退出，换成 `other` / `123456`  
3. 不应看到「demo可见」；加一条「other可见」  
4. 再退回 demo，「other可见」不应出现  
