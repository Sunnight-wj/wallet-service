package store

import (
	"sync"

	"wallet-service/internal/wallet/model"
)

type MemoryStore struct {
	mu       sync.RWMutex
	accounts map[string]*model.Wallet
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		accounts: make(map[string]*model.Wallet),
	}
}
