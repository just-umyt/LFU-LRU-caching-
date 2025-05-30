package main

import (
	"context"
	"errors"
	"homework_4/internal/controller"
	"homework_4/internal/datasource/cache"
	"homework_4/pkg"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

const (
	port            string = ":8081"
	capacity        int    = 2
	headerTimeOut          = 10 * time.Second
	shutdownTimeOut        = 1 * time.Second
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	mux := http.NewServeMux()

	newLru := pkg.NewLRUCache()
	newLru.Capacity = capacity
	// newLfu := pkg.NewLFUCache()
	// newLfu.Capacity = 3
	newCache := cache.NewClient(newLru)
	cl := controller.NewClient(newCache)

	mux.HandleFunc("GET /cache/get", cl.Get)
	mux.HandleFunc("POST /cache/set", cl.Set)

	server := http.Server{
		Addr:              port,
		Handler:           mux,
		ReadHeaderTimeout: headerTimeOut,
	}

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen and server: %v", err)
		}
	}()

	log.Printf("Listen & serve at port %s", port)
	<-ctx.Done()

	log.Println("shutting down server gracefully...")

	shutdown, cancel := context.WithTimeout(context.Background(), shutdownTimeOut)
	defer cancel()

	if err := server.Shutdown(shutdown); err != nil {
		log.Printf("shutdown: %v\n", err)
	} else {
		log.Println("shutdown succes")
	}
}
