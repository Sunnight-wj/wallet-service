package model

type Wallet struct {
	WalletID string `json:"wallet_id"`
	Balance  int64  `json:"balance"`
}
