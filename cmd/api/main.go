package main

import (
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/Alazar12345/addis-eats-backend/internal/menu"
	"github.com/Alazar12345/addis-eats-backend/internal/order"
)

type config struct {
	addr    string
	origins []string
}

type application struct {
	config  config
	logger  *log.Logger
	dishes  menu.DishReader
	orders  order.OrderStore
	metrics *metricsCollector
}

func main() {
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}

	rawOrigins := os.Getenv("CORS_ORIGINS")
	if rawOrigins == "" {
		rawOrigins = "http://localhost:3000"
	}

	var origins []string
	for _, o := range strings.Split(rawOrigins, ",") {
		if trimmed := strings.TrimSpace(o); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	app := &application{
		config: config{
			addr:    addr,
			origins: origins,
		},
		logger:  logger,
		dishes:  menu.NewMemoryStore(),
		orders:  order.NewMemoryStore(),
		metrics: newMetricsCollector(),
	}

	srv := &http.Server{
		Addr:         app.config.addr,
		Handler:      app.routes(),
		IdleTimeout:  time.Minute,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	logger.Printf("starting server on %s", app.config.addr)
	if err := srv.ListenAndServe(); err != nil {
		logger.Fatal(err)
	}
}