package main

import (
	"log"
	"net/http"
)

func main() {
	store := newStore()

	mux := http.NewServeMux()
	mux.HandleFunc("/accounts", store.handleCreateAccount)
	mux.HandleFunc("/accounts/{id}", store.handleGetAccount)

	log.Println("Servicio escuchando en :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}