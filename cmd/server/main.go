package main

import (
	"log"
	"net/http"
	"os"

	"wallet-service/internal/server"
	"wallet-service/internal/wallet/handler"
	"wallet-service/internal/wallet/service"
	"wallet-service/internal/wallet/store"
)

func main() {
	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}

	repo := store.NewMemoryStore()
	svc := service.New(repo)
	h := handler.New(svc)

	server.RegisterRoutes(h)
	log.Printf("wallet service listening on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
