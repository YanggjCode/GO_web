# 第 3 步加了什么（当前工作区）

上一版快照：`git checkout step-2`  
本步还没打 `step-3` 标签。

## 为什么你刚才测「没成功」

打开的是：

`http://127.0.0.1:8094/`

这是**网站根路径**。第 3 步一开始只注册了 `/api/v1/...`，根路径没有 handler，Go 默认就是 `404 page not found`。  
**服务是通的**，只是这个网址没有页面。

请改测：

- 探活：http://127.0.0.1:8094/api/v1/health  （应 200）
- 未登录列表：http://127.0.0.1:8094/api/v1/todos  （应 401，这是第 3 步的正确结果）

本步已补 `GET /` 说明页，刷新根路径应能看到说明，不再是空白 404。

## 这一版新增

在 handlers 前面加一道门，对应正式项目的 `AuthMiddleware`。

| 路径 | 新增内容 |
|---|---|
| `internal/middleware/auth.go` | **新包** `middleware`。`RequireToken` 读 `Authorization: Bearer` |
| `internal/models/auth.go` | `LoginRequest` / `LoginResponse` / `UserResponse` |
| `internal/services/auth_service.go` | `Login` 发 token，`Lookup` 校验 token（内存 map） |
| `internal/handlers/auth_handler.go` | `Login`、`Me` |
| `internal/handlers/home.go` | 根路径说明页，避免再踩 404 |
| `pkg/response/response.go` | `Unauthorized`（401） |
| `cmd/demo/main.go` | 注册 login/me；Todo 路由全部套上 `protect(...)` |
| `internal/services/auth_service_test.go` | 登录单测 |

Todo 的查改删函数本身没改，只是进 handler 前先过中间件。

## 接口（相对第 2 步新加）

| 方法 | 路径 | 要 token？ | 正确结果 |
|---|---|---|---|
| GET | `/` | 否 | HTML 说明页 |
| GET | `/api/v1/health` | 否 | 200 |
| POST | `/api/v1/auth/login` | 否 | 200 + token；密码错 401 |
| GET | `/api/v1/auth/me` | 是 | 200 `{username}` |
| 全部 | `/api/v1/todos*` | 是 | 没 header → 401 |

教学账号：`demo` / `123456`。token 在内存里，重启失效。

## 浏览器怎么测

1. http://127.0.0.1:8094/ 看到说明页  
2. http://127.0.0.1:8094/api/v1/health 看到 JSON `status: ok`  
3. http://127.0.0.1:8094/api/v1/todos 看到 401（没登录，正确）

登录要用 POST，地址栏做不了。用：

```powershell
python -c "import json,urllib.request; b=json.dumps({'username':'demo','password':'123456'}).encode(); r=urllib.request.Request('http://127.0.0.1:8094/api/v1/auth/login', data=b, headers={'Content-Type':'application/json'}, method='POST'); print(urllib.request.urlopen(r).read().decode())"
```

把返回的 `token` 带上再调 todos。
