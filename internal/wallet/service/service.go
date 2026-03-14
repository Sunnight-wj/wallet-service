package service

import (

	"wallet-service/internal/wallet/store"
)

type Service struct {
	repo *store.MemoryStore
}

func New(repo *store.MemoryStore) *Service {
	return &Service{repo: repo}
}

