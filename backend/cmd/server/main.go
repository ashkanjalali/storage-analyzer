package main

import (
	"log"
	"net/http"

	"storage-analyzer/internal/api"
)

func main() {
	server := api.New()
	addr := "127.0.0.1:8080"
	log.Printf("Storage Analyzer API listening on http://%s", addr)
	log.Fatal(http.ListenAndServe(addr, server.Handler()))
}
