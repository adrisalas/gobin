package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
)

type config struct {
	port      string
	staticDir string
}

type application struct {
	logger *slog.Logger
	config *config
}

func main() {
	var cfg config
	flag.StringVar(&cfg.port, "port", ":8080", "HTTP network port")
	flag.StringVar(&cfg.staticDir, "staticDir", "./assets/static/", "static folder directory")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level:     slog.LevelInfo,
		AddSource: true,
	}))

	app := &application{
		logger: logger,
		config: &cfg,
	}

	logger.Info("Starting server", slog.String("port", cfg.port))

	err := http.ListenAndServe(cfg.port, app.routes())
	logger.Error(err.Error())
	os.Exit(1)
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
