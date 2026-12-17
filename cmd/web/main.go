package main

import (
	"database/sql"
	"flag"
	"log/slog"
	"net/http"
	"os"

	"github.com/adrisalas/gobin/internal/models"
	_ "github.com/jackc/pgx/v5/stdlib"
)

type config struct {
	port      string
	staticDir string
	dsn       string
}

type application struct {
	cfg    *config
	logger *slog.Logger
	bins   *models.BinModel
}

func main() {
	var cfg config
	flag.StringVar(&cfg.port, "port", ":8080", "HTTP network port")
	flag.StringVar(&cfg.staticDir, "staticDir", "./assets/static/", "static folder directory")
	flag.StringVar(&cfg.dsn, "dsn", "postgresql://user:password@localhost:5432/gobin", "PostgreSQL data source name")
	flag.Parse()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level:     slog.LevelInfo,
		AddSource: false,
	}))

	db, err := openDB(cfg.dsn)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer db.Close()

	app := &application{
		logger: logger,
		cfg:    &cfg,
		bins:   &models.BinModel{DB: db},
	}

	logger.Info("Starting server", slog.String("port", cfg.port))

	err = http.ListenAndServe(cfg.port, app.routes())
	logger.Error(err.Error())
	os.Exit(1)
}

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, err
	}

	return db, nil
}
