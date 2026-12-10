package main

import "sync"

type Store struct {
	mu            sync.Mutex
	accounts      map[string]Account
	nextAccountID int
}

func newStore() *Store {
	return &Store{
		accounts: make(map[string]Account),
	}
}