package main

import "sync"

type Store struct {
	mu            sync.Mutex
	accounts      map[string]Account
	nextAccountID int
	transfers      map[string]Transfer
	nextTransferID int
}

func newStore() *Store {
	return &Store{
		accounts: make(map[string]Account),
		transfers: make(map[string]Transfer),
	}
}