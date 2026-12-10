package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestCreateTransferSuccess(t *testing.T) {
	store := newTransferTestStore(10000, 500)
	requestBody := `{"from_account_id":"acc_1","to_account_id":"acc_2","amount":2500}`
	response := sendTransferRequest(t, store, requestBody)

	if response.Code != http.StatusCreated {
		t.Fatalf("status = %d; se esperaba %d; respuesta: %s", response.Code, http.StatusCreated, response.Body.String())
	}

	var transfer Transfer
	if err := json.NewDecoder(response.Body).Decode(&transfer); err != nil {
		t.Fatalf("no se pudo leer la transferencia de la respuesta: %v", err)
	}

	if transfer.ID != "trf_1" ||
		transfer.FromAccountID != "acc_1" ||
		transfer.ToAccountID != "acc_2" ||
		transfer.Amount != 2500 {
		t.Fatalf("transferencia inesperada: %+v", transfer)
	}
	if _, err := time.Parse(time.RFC3339, transfer.CreatedAt); err != nil {
		t.Fatalf("created_at no es una fecha RFC3339 válida: %q", transfer.CreatedAt)
	}

	store.mu.Lock()
	fromBalance := store.accounts["acc_1"].Balance
	toBalance := store.accounts["acc_2"].Balance
	store.mu.Unlock()

	if fromBalance != 7500 || toBalance != 3000 {
		t.Fatalf("saldos inesperados después de transferir: origen=%d destino=%d", fromBalance, toBalance)
	}
}

func TestCreateTransferInsufficientFunds(t *testing.T) {
	store := newTransferTestStore(1000, 500)
	requestBody := `{"from_account_id":"acc_1","to_account_id":"acc_2","amount":1500}`
	response := sendTransferRequest(t, store, requestBody)

	if response.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d; se esperaba %d; respuesta: %s", response.Code, http.StatusUnprocessableEntity, response.Body.String())
	}

	store.mu.Lock()
	fromBalance := store.accounts["acc_1"].Balance
	toBalance := store.accounts["acc_2"].Balance
	transferCount := len(store.transfers)
	store.mu.Unlock()

	if fromBalance != 1000 || toBalance != 500 || transferCount != 0 {
		t.Fatalf("la transferencia fallida alteró el estado: origen=%d destino=%d transferencias=%d", fromBalance, toBalance, transferCount)
	}
}

func TestCreateTransferConcurrentPreservesTotal(t *testing.T) {
	const (
		initialFromBalance = int64(10000)
		initialToBalance   = int64(2000)
		transferAmount     = int64(1)
		transferCount      = 1000
	)

	store := newTransferTestStore(initialFromBalance, initialToBalance)
	requestBody := `{"from_account_id":"acc_1","to_account_id":"acc_2","amount":1}`
	statuses := make(chan int, transferCount)

	var waitGroup sync.WaitGroup
	waitGroup.Add(transferCount)

	for range transferCount {
		go func() {
			defer waitGroup.Done()

			request := httptest.NewRequest(http.MethodPost, "/transfers", strings.NewReader(requestBody))
			request.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()
			store.handleCreateTransfer(recorder, request)
			statuses <- recorder.Code
		}()
	}

	waitGroup.Wait()
	close(statuses)

	for status := range statuses {
		if status != http.StatusCreated {
			t.Errorf("status de transferencia concurrente = %d; se esperaba %d", status, http.StatusCreated)
		}
	}

	store.mu.Lock()
	fromBalance := store.accounts["acc_1"].Balance
	toBalance := store.accounts["acc_2"].Balance
	transferRecords := len(store.transfers)
	store.mu.Unlock()

	initialTotal := initialFromBalance + initialToBalance
	finalTotal := fromBalance + toBalance
	if fromBalance < 0 || finalTotal != initialTotal {
		t.Fatalf("el total cambió: origen=%d destino=%d total inicial=%d total final=%d", fromBalance, toBalance, initialTotal, finalTotal)
	}
	if transferRecords != transferCount {
		t.Fatalf("hay %d registros; se esperaban %d", transferRecords, transferCount)
	}
}

func newTransferTestStore(fromBalance, toBalance int64) *Store {
	store := newStore()
	store.accounts["acc_1"] = Account{ID: "acc_1", Owner: "Ana", Balance: fromBalance}
	store.accounts["acc_2"] = Account{ID: "acc_2", Owner: "Luis", Balance: toBalance}
	return store
}

func sendTransferRequest(t *testing.T, store *Store, body string) *httptest.ResponseRecorder {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/transfers", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	store.handleCreateTransfer(recorder, request)
	return recorder
}
