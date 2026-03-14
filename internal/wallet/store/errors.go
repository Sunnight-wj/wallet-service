package store

import "errors"

var (
	ErrInvalidWalletID = errors.New("invalid wallet id")
	ErrWalletNotFound  = errors.New("wallet not found")
	ErrInvalidAmount   = errors.New("invalid amount")
	ErrSameWallet      = errors.New("source and destination wallets must differ")
	ErrInsufficient    = errors.New("insufficient balance")
	ErrInvalidNonce    = errors.New("invalid nonce")
	ErrInvalidSig      = errors.New("invalid signature")
	ErrUnauthorized    = errors.New("signature does not match source wallet")
)
