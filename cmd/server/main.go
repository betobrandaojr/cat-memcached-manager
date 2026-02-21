package main

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/betobrandaojr/cat-memcached-manager/internal/api"
	"github.com/betobrandaojr/cat-memcached-manager/internal/config"
)

func main() {
	// Load configuration
	cfg := config.Load()

	app := api.NewApp(cfg)

	addr := fmt.Sprintf("127.0.0.1:%s", cfg.Port)

	srv := &http.Server{
		Handler:      app.Router,
		Addr:         addr,
		WriteTimeout: 15 * time.Second,
		ReadTimeout:  15 * time.Second,
	}

	log.Printf("Server executing on http://%s", addr)
	log.Fatal(srv.ListenAndServe())
}
