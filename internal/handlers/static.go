package handlers

import (
	"fmt"
	"net/http"
)

func IndexPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	fmt.Fprint(w, "第 9 步页面改到 Vue 了。请打开：\n\nhttp://127.0.0.1:3999/\n\n本进程只提供 /api/v1 。")
}
