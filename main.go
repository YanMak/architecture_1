package main

import (
	"lesson/adapters/inbound/httpapi"
	"lesson/adapters/outbound/repo/memory"
	"lesson/app"
	"log"
	"net/http"
)

func main() {
	repo := memory.New()
	uc := app.NewUseCases(repo)

	srv := httpapi.NewServer(uc)

	log.Println("HTTP listening on :8080")
	if err := http.ListenAndServe(":8080", srv); err != nil {
		log.Fatal(err)
	}
}
