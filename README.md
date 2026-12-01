# GO_web

demo-go-rebuild 第 5 版：待办存 SQLite，重启还在。登录 token 仍在内存。

浏览器打开（在本目录执行 `go run ./cmd/demo`）：

http://127.0.0.1:8090/

教学账号：`demo` / `123456`

GitHub 上看每一步：打开仓库的 **Tags**（标签），不是右侧 Releases。  
地址：https://github.com/YanggjCode/GO_web/tags

每一步加了什么：

- [docs/step-1.md](docs/step-1.md) 列表和创建
- [docs/step-2.md](docs/step-2.md) 按编号查改删
- [docs/step-3.md](docs/step-3.md) 登录和中间件
- [docs/step-4.md](docs/step-4.md) 页面
- [docs/step-5.md](docs/step-5.md) 待办写入 SQLite

学习快照：

- `git checkout step-1`
- `git checkout step-2`
- `git checkout step-3` 有登录，还没有待办页面
- `git checkout step-4` 有页面，待办在内存，重启会丢
- `git checkout step-5` 待办在 `demo.db`
