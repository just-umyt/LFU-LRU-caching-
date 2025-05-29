package main

import (
	"context"
	"homework_4/internal/controller"
	"homework_4/internal/datasource/cache"
	"homework_4/pkg"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// TODO: net/http handler get and set
	mux := http.NewServeMux()

	newLru := pkg.NewLRUCache()
	// newLfu := pkg.NewLFUCache()
	newCache := cache.NewClient(newLru)
	cl := controller.NewClient(newCache)

	mux.HandleFunc("GET /cache/get", cl.Get)
	mux.HandleFunc("POST /cache/set", cl.Set)

	server := http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	go func() {
		log.Fatal(server.ListenAndServe())
	}()

	log.Printf("Listen & serve at port %s", ":8080")
	<-ctx.Done()

	log.Println("shutting down server gracefully")

	shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdown); err != nil {
		log.Println(err)
	}
}
