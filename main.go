package main

import (
	"log"
	"net/http"
)

func main() {
	store := newStore()

	mux := http.NewServeMux()

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "ruta no encontrada",
		})
	})
	mux.HandleFunc("/accounts", store.handleCreateAccount)
	mux.HandleFunc("/accounts/{id}", store.handleGetAccount)
	mux.HandleFunc("/transfers", store.handleCreateTransfer)

	log.Println("Servicio escuchando en :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}