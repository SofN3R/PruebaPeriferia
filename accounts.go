package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

// Method for create account, POST Method
func (s *Store) handleCreateAccount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "método no permitido",
		})
		return
	}

	decoder := json.NewDecoder(r.Body)

	var request createAccountRequest
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "JSON mal formado",
		})
		return
	}

	// Rechaza contenido adicional después del objeto JSON.
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "JSON mal formado",
		})
		return
	}

	if strings.TrimSpace(request.Owner) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "el propietario no puede estar vacío",
		})
		return
	}

	if request.InitialBalance < 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "el saldo inicial no puede ser negativo",
		})
		return
	}

	s.mu.Lock()
	s.nextAccountID++

	account := Account{
		ID:      fmt.Sprintf("acc_%d", s.nextAccountID),
		Owner:   request.Owner,
		Balance: request.InitialBalance,
	}

	s.accounts[account.ID] = account
	s.mu.Unlock()

	writeJSON(w, http.StatusCreated, account)
}

func (s *Store) handleGetAccount(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "método no permitido",
		})
		return
	}

	id := r.PathValue("id")

	s.mu.Lock()
	account, exists := s.accounts[id]
	s.mu.Unlock()

	if !exists {
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "la cuenta no existe",
		})
		return
	}

	writeJSON(w, http.StatusOK, account)
}