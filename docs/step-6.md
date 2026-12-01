# 第 6 步加了什么（当前工作区）

上一版快照：`git checkout step-5`  
本步标签：`step-6`

## 页面上能看见什么变化？

登录后，列表上方多了搜索框和三个按钮：全部 / 未完成 / 已完成。

输入标题里的几个字点搜索，列表只留下包含这些字的待办。点「已完成」只看勾过的。没有匹配时显示「没有匹配的待办」。

## 这一版改了什么

`GET /api/v1/todos` 增加查询参数。没有新路由。

| 参数 | 例子 | 含义 |
|---|---|---|
| （都不传） | `/api/v1/todos` | 和第 5 步一样，返回全部 |
| `keyword` | `?keyword=牛奶` | 标题包含这些字 |
| `done` | `?done=true` 或 `?done=false` | 只看已完成 / 未完成 |
| 两个一起 | `?keyword=买&done=false` | 标题包含「买」，且未完成 |

`done` 写成别的值（例如 `yes`）返回 400，`message` 为「无效的完成状态」。

| 路径 | 改动 |
|---|---|
| `internal/models/todo.go` | `ListTodosQuery`（Keyword + Done） |
| `internal/handlers/todo_handler.go` | `List` 读 URL 查询参数 |
| `internal/services/todo_service.go` | `List` 把条件传给 store |
| `internal/database/database.go` | SQL 按条件加 `WHERE` |
| `web/index.html` `app.js` `style.css` | 搜索框和筛选按钮 |

标题匹配用 SQLite 的 `instr(title, ?)`，把关键字当普通文字，不会把 `%` 当成通配符。

## 对照正式项目

正式项目列表接口同样用查询参数过滤，例如 `keyword=`。这一步只练：handler 读 query → service 原样下传 → database 拼 SQL。

## 怎么测

在 `demo-go-rebuild` 目录启动：

```powershell
go run ./cmd/demo
```

浏览器打开（端口以终端为准，常用 8094）：

http://127.0.0.1:8094/

1. `demo` / `123456` 登录  
2. 添加「买牛奶」「买面包」，勾选其中一条完成  
3. 搜索「牛奶」，应只剩「买牛奶」  
4. 点「已完成」，应只看到勾过的那条  
5. 点「全部」并清空搜索，两条都回来  
