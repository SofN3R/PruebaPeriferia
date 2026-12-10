package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func (s *Store) handleCreateTransfer(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{
			"error": "método no permitido",
		})
		return
	}

	decoder := json.NewDecoder(r.Body)

	var request createTransferRequest
	if err := decoder.Decode(&request); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "JSON mal formado",
		})
		return
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "JSON mal formado",
		})
		return
	}

	if request.Amount <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "el monto debe ser mayor que cero",
		})
		return
	}

	if request.FromAccountID == request.ToAccountID {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "no se puede transferir a la misma cuenta",
		})
		return
	}

	s.mu.Lock()

	fromAccount, exists := s.accounts[request.FromAccountID]
	if !exists {
		s.mu.Unlock()
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "la cuenta de origen no existe",
		})
		return
	}

	toAccount, exists := s.accounts[request.ToAccountID]
	if !exists {
		s.mu.Unlock()
		writeJSON(w, http.StatusNotFound, map[string]string{
			"error": "la cuenta de destino no existe",
		})
		return
	}

	if fromAccount.Balance < request.Amount {
		s.mu.Unlock()
		writeJSON(w, http.StatusUnprocessableEntity, map[string]string{
			"error": "fondos insuficientes",
		})
		return
	}

	fromAccount.Balance -= request.Amount
	toAccount.Balance += request.Amount

	s.nextTransferID++
	transfer := Transfer{
		ID:            fmt.Sprintf("trf_%d", s.nextTransferID),
		FromAccountID: fromAccount.ID,
		ToAccountID:   toAccount.ID,
		Amount:        request.Amount,
		CreatedAt:     time.Now().UTC().Format(time.RFC3339),
	}

	s.accounts[fromAccount.ID] = fromAccount
	s.accounts[toAccount.ID] = toAccount
	s.transfers[transfer.ID] = transfer

	s.mu.Unlock()

	writeJSON(w, http.StatusCreated, transfer)
}