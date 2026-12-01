# 第 4 步加了什么（当前工作区）

上一版快照：`git checkout step-3`  
本步标签：`step-4`

## 页面什么时候出来？

就在这一步。第 1–3 步先把 API 走通，第 4 步才加页面，避免一面学分层一面学前端。

页面不是 Vue，也没有单独的前端端口。就是 `web/` 里三份静态文件，由同一个 Go 进程提供。浏览器打开 `/`，`app.js` 用 `fetch` 调 `/api/v1/...`。这和正式项目 `web/` 调 `server/` 是同一关系，只是更薄。

## 这一版新增

| 路径 | 新增内容 |
|---|---|
| `web/index.html` | 登录框 + 待办列表 |
| `web/app.js` | 调 login / me / todos；token 放 `localStorage` |
| `web/style.css` | 简单样式 |
| `internal/handlers/static.go` | 把上面三个文件发出去 |
| `cmd/demo/main.go` | 注册 `GET /`、`/app.js`、`/style.css` |
| 删除 `internal/handlers/home.go` | 第 3 步的说明页被真正页面替换 |

API 一套都没改。页面只是新的调用方。

## 怎么测

在 `demo-go-rebuild` 目录启动：

```powershell
go run ./cmd/demo
```

浏览器打开（端口以终端打印为准，当前常用 8094）：

http://127.0.0.1:8094/

1. 应看到登录页，不是 404  
2. 账号 `demo` / `123456` 登录  
3. 添加一条待办、勾选完成、删除  
4. 退出后再进列表应回到登录框  

如果页面是空白或 JS 404，说明不是在仓库根目录启动，找不到 `web/`。
