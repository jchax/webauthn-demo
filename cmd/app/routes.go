package main

import (
	"net/http"
	"os"
)

func (app *application) routes() http.Handler {
	mux := http.NewServeMux()

	mux.Handle("GET /static/", http.FileServerFS(os.DirFS("./assets")))
	mux.HandleFunc("GET /bootstrap", app.bootstrapHandler)
	return mux
}
