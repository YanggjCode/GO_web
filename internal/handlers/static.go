package handlers

import "net/http"

func IndexPage(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/index.html")
}

func AppScript(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/app.js")
}

func AppStyle(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "web/style.css")
}
