package main

import (
	"log"
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello World!"))
}

func binView(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Displaying bin..."))
}

func binCreate(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Writing to bin..."))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/{$}", homeHandler)
	mux.HandleFunc("/bin/view", binView)
	mux.HandleFunc("/bin/create", binCreate)

	log.Printf("Starting server on :4000\n")
	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
