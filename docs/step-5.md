# 第 5 步加了什么（当前工作区）

上一版快照：`git checkout step-4`  
本步标签：`step-5`

## 页面上能看见什么变化？

接口和页面都没换。变化在关机之后：第 4 步重启进程，待办列表变空；这一步重启后再登录，刚才加的待办还在。

登录 token 仍然只在内存里。重启后要重新登录，但列表数据已经在 `demo.db` 文件里。

## 这一版改了什么

| 路径 | 改动 |
|---|---|
| `internal/database/database.go` | 内存切片换成 SQLite。`Connect` 建表，`List/Create/Get/Update/Delete` 走 SQL |
| `internal/config/config.go` | 增加 `SQLITE_PATH`，默认 `./demo.db` |
| `cmd/demo/main.go` | 启动时打开数据库，退出时 `Close` |
| `internal/services/todo_service.go` | 把 store 返回的错误往上抛（以前内存不会失败） |
| `go.mod` | 增加纯 Go 驱动 `modernc.org/sqlite`（Windows 不用装 C 编译器） |
| `.gitignore` | 忽略 `*.db`，数据库文件不进 git |

API 一套没变。handlers、页面、登录都没改。

## 对照正式项目

正式项目是 PostgreSQL + GORM。这里用 SQLite + 标准库 `database/sql`，只为了先看见「数据在文件里」。分层位置一样：还是 `services` 调 `database`。

## 怎么测

在 `demo-go-rebuild` 目录启动：

```powershell
go run ./cmd/demo
```

浏览器打开（端口以终端为准，常用 8094）：

http://127.0.0.1:8094/

1. `demo` / `123456` 登录  
2. 添加一条待办  
3. 停掉终端里的服务，再执行一次 `go run ./cmd/demo`  
4. 重新登录：刚才那条还在  
5. 本目录会出现 `demo.db`（已 gitignore）

测试用内存库，不写文件：`SQLITE_PATH=:memory:`。
