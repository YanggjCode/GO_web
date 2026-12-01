package handlers

import (
	"net/http"
)

func Home(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(`<!doctype html>
<html lang="zh-CN">
<head>
  <meta charset="utf-8">
  <title>demo-go-rebuild 第 3 版</title>
</head>
<body>
  <h1>服务是通的</h1>
  <p>请打开 <a href="/api/v1/health">/api/v1/health</a>。未登录打开 <a href="/api/v1/todos">/api/v1/todos</a> 会 401。</p>
  <p>账号 demo / 123456。详见 docs/step-3.md</p>
</body>
</html>`))
}
