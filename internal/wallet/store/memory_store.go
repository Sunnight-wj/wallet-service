package store

import (
	"context"
	"sync"

	"github.com/google/uuid"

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

func (s *MemoryStore) CreateWallet(ctx context.Context) (*model.Wallet, error) {
	_ = ctx

	wallet := &model.Wallet{
		WalletID: uuid.NewString(),
		Balance:  0,
	}

	s.mu.Lock()
	s.accounts[wallet.WalletID] = wallet
	s.mu.Unlock()

	return cloneWallet(wallet), nil
}

func (s *MemoryStore) GetWallet(ctx context.Context, walletID string) (*model.Wallet, error) {
	_ = ctx
	normalizedID, err := normalizeWalletID(walletID)
	if err != nil {
		return nil, err
	}

	s.mu.RLock()
	wallet, ok := s.accounts[normalizedID]
	s.mu.RUnlock()

	if !ok {
		return nil, ErrWalletNotFound
	}
	return cloneWallet(wallet), nil
}

func (s *MemoryStore) Transfer(ctx context.Context, req model.TransferRequest) (*model.TransferResponse, error) {
	_ = ctx

	sourceID, err := normalizeWalletID(req.SourceWallet)
	if err != nil {
		return nil, err
	}
	destinationID, err := normalizeWalletID(req.DestinationWallet)
	if err != nil {
		return nil, err
	}
	if req.Amount <= 0 {
		return nil, ErrInvalidAmount
	}
	if sourceID == destinationID {
		return nil, ErrSameWallet
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	source, ok := s.accounts[sourceID]
	if !ok {
		return nil, ErrWalletNotFound
	}
	destination, ok := s.accounts[destinationID]
	if !ok {
		return nil, ErrWalletNotFound
	}
	if source.Balance < req.Amount {
		return nil, ErrInsufficient
	}

	source.Balance -= req.Amount
	destination.Balance += req.Amount

	return &model.TransferResponse{
		SourceWallet:       source.WalletID,
		DestinationWallet:  destination.WalletID,
		Amount:             req.Amount,
		SourceBalance:      source.Balance,
		DestinationBalance: destination.Balance,
	}, nil
}

func cloneWallet(wallet *model.Wallet) *model.Wallet {
	return &model.Wallet{
		WalletID: wallet.WalletID,
		Balance:  wallet.Balance,
	}
}

func normalizeWalletID(walletID string) (string, error) {
	if walletID == "" {
		return "", ErrInvalidWalletID
	}

	parsed, err := uuid.Parse(walletID)
	if err != nil || parsed.Version() != 4 {
		return "", ErrInvalidWalletID
	}
	return parsed.String(), nil
}
