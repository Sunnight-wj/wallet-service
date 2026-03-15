package model

type Wallet struct {
	WalletID string `json:"wallet_id"`
	Balance  int64  `json:"balance"`
	Nonce    uint64 `json:"nonce"`
}

// CreateWalletResponse returns generated key material for demo usage.
// In production systems private keys should not be returned by server.
type CreateWalletResponse struct {
	WalletID   string `json:"wallet_id"`
	Balance    int64  `json:"balance"`
	Nonce      uint64 `json:"nonce"`
	PublicKey  string `json:"public_key"`
	PrivateKey string `json:"private_key"`
}

type TransferRequest struct {
	SourceWalletID      string `json:"source_wallet_id"`
	DestinationWalletID string `json:"destination_wallet_id"`
	Amount              int64  `json:"amount"`
	Nonce               uint64 `json:"nonce"`
	Signature           string `json:"signature"`
}

type FaucetRequest struct {
	WalletID string `json:"wallet_id"`
	Amount   int64  `json:"amount"`
}

type TransferResponse struct {
	SourceWalletID      string `json:"source_wallet_id"`
	DestinationWalletID string `json:"destination_wallet_id"`
	Amount              int64  `json:"amount"`
	SourceBalance       int64  `json:"source_balance"`
	DestinationBalance  int64  `json:"destination_balance"`
	SourceNonce         uint64 `json:"source_nonce"`
}
