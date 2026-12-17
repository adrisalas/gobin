package main

import (
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	fileServer := http.FileServer(http.Dir("./assets/static/"))
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /{$}", homeHandler)
	mux.HandleFunc("GET /bin/view/{id}", binView)
	mux.HandleFunc("GET /bin/create", newBinForm)
	mux.HandleFunc("POST /bin/create", createBin)

	log.Printf("Starting server on :4000\n")
	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
