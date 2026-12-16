package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Add("Server", "Go")
	w.Write([]byte("Hello World!"))
}

func binView(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		http.NotFound(w, r)
		return
	}

	msg := fmt.Sprintf("Displaying bin: %d", id)
	w.Write([]byte(msg))
}

func newBinForm(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Display form to create bin..."))
}

func createBin(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusCreated)
	w.Write([]byte("Creating bin..."))
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", homeHandler)
	mux.HandleFunc("GET /bin/view/{id}", binView)
	mux.HandleFunc("GET /bin/create", newBinForm)
	mux.HandleFunc("POST /bin/create", createBin)

	log.Printf("Starting server on :4000\n")
	err := http.ListenAndServe(":4000", mux)
	log.Fatal(err)
}
