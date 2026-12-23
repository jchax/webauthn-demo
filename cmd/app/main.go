package main

import (
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"os"
	"time"
)

type application struct {
	logger        *slog.Logger
	templateCache map[string]*template.Template
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	templateCache, err := loadTemplateCache()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	app := application{
		logger:        logger,
		templateCache: templateCache,
	}
	for k := range app.templateCache {
		fmt.Println(k)
	}

	srv := &http.Server{
		Addr:         ":8000",
		Handler:      app.routes(),
		ErrorLog:     slog.NewLogLogger(logger.Handler(), slog.LevelError),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}
	logger.Info("starting server", "address", ":8000")
	err = srv.ListenAndServe()
	logger.Error(err.Error())
}
