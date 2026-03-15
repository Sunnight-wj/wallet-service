package server

import (
	"net/http"

	"wallet-service/internal/wallet/handler"
)

func RegisterRoutes(h *handler.Handler) {
	http.HandleFunc("/wallets", h.Wallets)
	http.HandleFunc("/wallets/", h.WalletByID)
	http.HandleFunc("/wallets/transfer", h.Transfer)
	http.HandleFunc("/test/wallets/faucet", h.Faucet)
}
