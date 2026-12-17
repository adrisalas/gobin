package main

import (
	"net/http"

	"github.com/adrisalas/gobin/internal/utils"
)

func (app *application) routes() *http.ServeMux {
	mux := http.NewServeMux()

	fileServer := http.FileServer(utils.NeuteredFileSystem{FS: http.Dir(app.cfg.staticDir)})
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /{$}", app.home)
	mux.HandleFunc("GET /bin/view/{id}", app.binView)
	mux.HandleFunc("GET /bin/create", app.newBinForm)
	mux.HandleFunc("POST /bin/create", app.createBin)

	return mux
}
