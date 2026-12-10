package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestCreateAccount for test the handleCreateAccount function
func TestCreateAccount(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "crea una cuenta válida",
			body:       `{"owner":"Ana","initial_balance":10000}`,
			wantStatus: http.StatusCreated,
		},
		{
			name:       "rechaza JSON mal formado",
			body:       `{"owner":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "rechaza propietario vacío",
			body:       `{"owner":" ","initial_balance":0}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "rechaza saldo negativo",
			body:       `{"owner":"Ana","initial_balance":-1}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "rechaza un segundo objeto JSON",
			body:       `{"owner":"Ana","initial_balance":0} {}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			store := newStore()
			request := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(test.body))
			request.Header.Set("Content-Type", "application/json")
			recorder := httptest.NewRecorder()

			store.handleCreateAccount(recorder, request)

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, se esperaba %d; cuerpo: %s", recorder.Code, test.wantStatus, recorder.Body.String())
			}
			if got := recorder.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("Content-Type = %q, se esperaba application/json", got)
			}

			if test.wantStatus == http.StatusCreated {
				var account Account
				if err := json.Unmarshal(recorder.Body.Bytes(), &account); err != nil {
					t.Fatalf("la respuesta no es una cuenta JSON válida: %v", err)
				}
				if account.ID != "acc_1" || account.Owner != "Ana" || account.Balance != 10000 {
					t.Fatalf("cuenta inesperada: %+v", account)
				}
			}
		})
	}
}

func TestCreateAccountRejectsWrongMethod(t *testing.T) {
	store := newStore()
	request := httptest.NewRequest(http.MethodGet, "/accounts", nil)
	recorder := httptest.NewRecorder()

	store.handleCreateAccount(recorder, request)

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, se esperaba %d", recorder.Code, http.StatusMethodNotAllowed)
	}
}

// TestGetAccount for test the handleGetAccount function
func TestGetAccount(t *testing.T) {
	store := newStore()
	store.accounts["acc_1"] = Account{
		ID:      "acc_1",
		Owner:   "Ana",
		Balance: 10000,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/accounts/{id}", store.handleGetAccount)

	request := httptest.NewRequest(http.MethodGet, "/accounts/acc_1", nil)
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d; se esperaba %d", recorder.Code, http.StatusOK)
	}

	var account Account
	if err := json.NewDecoder(recorder.Body).Decode(&account); err != nil {
		t.Fatalf("no se pudo leer la cuenta de la respuesta: %v", err)
	}

	if account.ID != "acc_1" || account.Owner != "Ana" || account.Balance != 10000 {
		t.Fatalf("cuenta inesperada: %+v", account)
	}
}

func TestGetAccountNotFound(t *testing.T) {
	store := newStore()

	mux := http.NewServeMux()
	mux.HandleFunc("/accounts/{id}", store.handleGetAccount)

	request := httptest.NewRequest(http.MethodGet, "/accounts/acc_999", nil)
	recorder := httptest.NewRecorder()

	mux.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d; se esperaba %d", recorder.Code, http.StatusNotFound)
	}
}