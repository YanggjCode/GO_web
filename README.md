# GO_web

demo-go-rebuild 第 8 版：后台布局（登录页、侧栏、顶栏、概览）。还不是 Vue。

浏览器打开（在本目录执行 `go run ./cmd/demo`）：

http://127.0.0.1:8090/

教学账号：`demo` / `123456`，对照账号：`other` / `123456`

GitHub 上看每一步：打开仓库的 **Tags**（标签），不是右侧 Releases。  
地址：https://github.com/YanggjCode/GO_web/tags

每一步加了什么：

- [docs/step-1.md](docs/step-1.md) 列表和创建
- [docs/step-2.md](docs/step-2.md) 按编号查改删
- [docs/step-3.md](docs/step-3.md) 登录和中间件
- [docs/step-4.md](docs/step-4.md) 页面
- [docs/step-5.md](docs/step-5.md) 待办写入 SQLite
- [docs/step-6.md](docs/step-6.md) 搜索和筛选
- [docs/step-7.md](docs/step-7.md) 待办归当前用户
- [docs/step-8.md](docs/step-8.md) 后台布局

学习快照：

- `git checkout step-1`
- `git checkout step-2`
- `git checkout step-3` 有登录，还没有待办页面
- `git checkout step-4` 有页面，待办在内存，重启会丢
- `git checkout step-5` 待办在 `demo.db`
- `git checkout step-6` 列表可搜索、可按完成状态筛选
- `git checkout step-7` 每人只看见自己的待办
- `git checkout step-8` 有侧栏和概览，仍不是 Vue
