package main

import (
	"github.com/Alazar12345/addis-eats-backend/internal/menu"
	"github.com/Alazar12345/addis-eats-backend/internal/order"
	"log"
	"net/http"
	"os"
	"time"
)

type application struct {
	logger *log.Logger
	dishes menu.DishReader
	orders order.OrderStore
}

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)
	menuStore := menu.NewMemoryStore()
	orderStore := order.NewMemoryStore()
	app := &application{
		logger: logger,
		dishes: menuStore,
		orders: orderStore, // Satisfies DishReader interface implicitly
	}

	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	srv := &http.Server{
		Addr:         addr,
		Handler:      app.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	logger.Printf("starting server on %s", addr)
	logger.Fatal(srv.ListenAndServe())
}
