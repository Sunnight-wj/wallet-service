package store

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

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

func (s *MemoryStore) CreateWallet(ctx context.Context) (*model.CreateWalletResponse, error) {
	_ = ctx

	s.mu.Lock()
	defer s.mu.Unlock()

	privateKey, err := crypto.GenerateKey()
	if err != nil {
		return nil, err
	}
	address := crypto.PubkeyToAddress(privateKey.PublicKey)
	mapKey := strings.ToLower(address.Hex())

	wallet := &model.Wallet{
		WalletID: address.Hex(),
		Balance:  0,
		Nonce:    0,
	}
	s.accounts[mapKey] = wallet

	return &model.CreateWalletResponse{
		WalletID:   wallet.WalletID,
		Balance:    wallet.Balance,
		Nonce:      wallet.Nonce,
		PublicKey:  hex.EncodeToString(crypto.FromECDSAPub(&privateKey.PublicKey)),
		PrivateKey: hex.EncodeToString(crypto.FromECDSA(privateKey)),
	}, nil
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

	sourceID, err := normalizeWalletID(req.SourceWalletID)
	if err != nil {
		return nil, err
	}
	destinationID, err := normalizeWalletID(req.DestinationWalletID)
	if err != nil {
		return nil, err
	}
	if req.Amount <= 0 {
		return nil, ErrInvalidAmount
	}
	if sourceID == destinationID {
		return nil, ErrSameWallet
	}
	if req.Signature == "" {
		return nil, ErrInvalidSig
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
	if req.Nonce != source.Nonce+1 {
		return nil, ErrInvalidNonce
	}

	signHash := hashTransferPayload(sourceID, destinationID, req.Amount, req.Nonce)
	signature, err := decodeSignature(req.Signature)
	if err != nil {
		return nil, ErrInvalidSig
	}

	recoveredPubKey, err := crypto.SigToPub(signHash, signature)
	if err != nil {
		return nil, ErrInvalidSig
	}
	recoveredAddr := strings.ToLower(crypto.PubkeyToAddress(*recoveredPubKey).Hex())
	if recoveredAddr != sourceID {
		return nil, ErrUnauthorized
	}

	if source.Balance < req.Amount {
		return nil, ErrInsufficient
	}

	source.Balance -= req.Amount
	destination.Balance += req.Amount
	source.Nonce = req.Nonce

	return &model.TransferResponse{
		SourceWalletID:      source.WalletID,
		DestinationWalletID: destination.WalletID,
		Amount:              req.Amount,
		SourceBalance:       source.Balance,
		DestinationBalance:  destination.Balance,
		SourceNonce:         source.Nonce,
	}, nil
}

func cloneWallet(wallet *model.Wallet) *model.Wallet {
	return &model.Wallet{
		WalletID: wallet.WalletID,
		Balance:  wallet.Balance,
		Nonce:    wallet.Nonce,
	}
}

func normalizeWalletID(walletID string) (string, error) {
	if walletID == "" || !common.IsHexAddress(walletID) {
		return "", ErrInvalidWalletID
	}
	return strings.ToLower(common.HexToAddress(walletID).Hex()), nil
}

func hashTransferPayload(sourceWalletID, destinationWalletID string, amount int64, nonce uint64) []byte {
	payload := fmt.Sprintf("%s|%s|%d|%d", sourceWalletID, destinationWalletID, amount, nonce)
	return crypto.Keccak256([]byte(payload))
}

func decodeSignature(signatureHex string) ([]byte, error) {
	signatureHex = strings.TrimPrefix(signatureHex, "0x")
	signature, err := hex.DecodeString(signatureHex)
	if err != nil {
		return nil, err
	}
	if len(signature) != 65 {
		return nil, ErrInvalidSig
	}

	if signature[64] >= 27 {
		signature[64] -= 27
	}
	if signature[64] > 1 {
		return nil, ErrInvalidSig
	}
	return signature, nil
}
