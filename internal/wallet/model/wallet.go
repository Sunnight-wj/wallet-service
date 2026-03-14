package model

type Wallet struct {
	WalletID string `json:"wallet_id"`
	Balance  int64  `json:"balance"`
}

type TransferRequest struct {
	SourceWallet      string `json:"source_wallet"`
	DestinationWallet string `json:"destination_wallet"`
	Amount            int64  `json:"amount"`
}

type TransferResponse struct {
	SourceWallet       string `json:"source_wallet"`
	DestinationWallet  string `json:"destination_wallet"`
	Amount             int64  `json:"amount"`
	SourceBalance      int64  `json:"source_balance"`
	DestinationBalance int64  `json:"destination_balance"`
}
