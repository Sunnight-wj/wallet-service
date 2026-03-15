package service

import (
	"context"

	"wallet-service/internal/wallet/model"
	"wallet-service/internal/wallet/store"
)

type Service struct {
	repo *store.MemoryStore
}

func New(repo *store.MemoryStore) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateWallet(ctx context.Context) (*model.CreateWalletResponse, error) {
	return s.repo.CreateWallet(ctx)
}

func (s *Service) GetWallet(ctx context.Context, walletID string) (*model.Wallet, error) {
	return s.repo.GetWallet(ctx, walletID)
}

func (s *Service) AddBalance(ctx context.Context, walletID string, amount int64) (*model.Wallet, error) {
	return s.repo.AddBalance(ctx, walletID, amount)
}

func (s *Service) Transfer(ctx context.Context, req model.TransferRequest) (*model.TransferResponse, error) {
	return s.repo.Transfer(ctx, req)
}
