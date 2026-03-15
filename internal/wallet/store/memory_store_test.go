package store

import (
	"context"
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"wallet-service/internal/wallet/model"
)

func TestMemoryStoreCreateAndGetWallet(t *testing.T) {
	s := NewMemoryStore()

	created, err := s.CreateWallet(context.Background())
	if err != nil {
		t.Fatalf("CreateWallet() error = %v", err)
	}
	if !common.IsHexAddress(created.WalletID) {
		t.Fatalf("wallet id is not eth address: %s", created.WalletID)
	}
	if created.Balance != 0 {
		t.Fatalf("initial balance = %d, want 0", created.Balance)
	}
	if created.Nonce != 0 {
		t.Fatalf("initial nonce = %d, want 0", created.Nonce)
	}

	got, err := s.GetWallet(context.Background(), created.WalletID)
	if err != nil {
		t.Fatalf("GetWallet() error = %v", err)
	}
	if got.WalletID != created.WalletID {
		t.Fatalf("wallet id = %s, want %s", got.WalletID, created.WalletID)
	}
}

func TestMemoryStoreTransferWithSignature(t *testing.T) {
	s := NewMemoryStore()

	src, err := s.CreateWallet(context.Background())
	if err != nil {
		t.Fatalf("CreateWallet(src) error = %v", err)
	}
	dst, err := s.CreateWallet(context.Background())
	if err != nil {
		t.Fatalf("CreateWallet(dst) error = %v", err)
	}

	if _, err = s.AddBalance(context.Background(), src.WalletID, 1000); err != nil {
		t.Fatalf("AddBalance() error = %v", err)
	}

	req := model.TransferRequest{
		SourceWalletID:      src.WalletID,
		DestinationWalletID: dst.WalletID,
		Amount:              300,
		Nonce:               1,
		Signature:           mustSignTransfer(t, src.PrivateKey, src.WalletID, dst.WalletID, 300, 1),
	}
	res, err := s.Transfer(context.Background(), req)
	if err != nil {
		t.Fatalf("Transfer() error = %v", err)
	}

	if res.SourceBalance != 700 || res.DestinationBalance != 300 || res.SourceNonce != 1 {
		t.Fatalf("unexpected transfer result: %+v", res)
	}
}

func TestMemoryStoreTransferRejectsWrongSigner(t *testing.T) {
	s := NewMemoryStore()

	src, err := s.CreateWallet(context.Background())
	if err != nil {
		t.Fatalf("CreateWallet(src) error = %v", err)
	}
	dst, err := s.CreateWallet(context.Background())
	if err != nil {
		t.Fatalf("CreateWallet(dst) error = %v", err)
	}
	other, err := s.CreateWallet(context.Background())
	if err != nil {
		t.Fatalf("CreateWallet(other) error = %v", err)
	}

	if _, err = s.AddBalance(context.Background(), src.WalletID, 1000); err != nil {
		t.Fatalf("AddBalance() error = %v", err)
	}

	req := model.TransferRequest{
		SourceWalletID:      src.WalletID,
		DestinationWalletID: dst.WalletID,
		Amount:              100,
		Nonce:               1,
		Signature:           mustSignTransfer(t, other.PrivateKey, src.WalletID, dst.WalletID, 100, 1),
	}
	_, err = s.Transfer(context.Background(), req)
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Transfer() error = %v, want %v", err, ErrUnauthorized)
	}
}

func mustSignTransfer(t *testing.T, privateKeyHex, sourceWalletID, destinationWalletID string, amount int64, nonce uint64) string {
	t.Helper()

	privateKey, err := crypto.HexToECDSA(strings.TrimPrefix(privateKeyHex, "0x"))
	if err != nil {
		t.Fatalf("HexToECDSA() error = %v", err)
	}

	sourceKey, err := normalizeWalletID(sourceWalletID)
	if err != nil {
		t.Fatalf("normalizeWalletID(source) error = %v", err)
	}
	destinationKey, err := normalizeWalletID(destinationWalletID)
	if err != nil {
		t.Fatalf("normalizeWalletID(destination) error = %v", err)
	}

	hash := hashTransferPayload(sourceKey, destinationKey, amount, nonce)
	signature, err := crypto.Sign(hash, privateKey)
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}
	return hex.EncodeToString(signature)
}
