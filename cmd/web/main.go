package main

import (
	"flag"
	"log"
	"net/http"
	"path/filepath"
)

type config struct {
	port      string
	staticDir string
}

func main() {
	var cfg config
	flag.StringVar(&cfg.port, "port", ":4000", "HTTP network port")
	flag.StringVar(&cfg.staticDir, "staticDir", "./assets/static/", "static folder directory")
	flag.Parse()

	mux := http.NewServeMux()

	fileServer := http.FileServer(neuteredFileSystem{http.Dir(cfg.staticDir)})
	mux.Handle("GET /static/", http.StripPrefix("/static", fileServer))

	mux.HandleFunc("GET /{$}", homeHandler)
	mux.HandleFunc("GET /bin/view/{id}", binView)
	mux.HandleFunc("GET /bin/create", newBinForm)
	mux.HandleFunc("POST /bin/create", createBin)

	log.Printf("Starting server on %s\n", cfg.port)
	err := http.ListenAndServe(cfg.port, mux)
	log.Fatal(err)
}

type neuteredFileSystem struct {
	fs http.FileSystem
}

// Disable file directory listing (default behaviour for http.Dir())
func (nfs neuteredFileSystem) Open(path string) (http.File, error) {
	f, err := nfs.fs.Open(path)
	if err != nil {
		return nil, err
	}

	s, err := f.Stat()
	if err != nil {
		return nil, err
	}

	if s.IsDir() {
		index := filepath.Join(path, "index.html")
		if _, err := nfs.fs.Open(index); err != nil {
			closeErr := f.Close()
			if closeErr != nil {
				return nil, closeErr
			}

			return nil, err
		}
	}

	return f, nil
}
