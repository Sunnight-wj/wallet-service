package handler

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"wallet-service/internal/wallet/model"
	"wallet-service/internal/wallet/service"
	"wallet-service/internal/wallet/store"
)

func TestWalletHTTPFlow(t *testing.T) {
	h := newTestHandler()
	mux := newTestMux(h)

	src := createWalletHTTP(t, mux)
	dst := createWalletHTTP(t, mux)

	faucetReq := model.FaucetRequest{
		WalletID: src.WalletID,
		Amount:   1000,
	}
	var srcAfterFaucet model.Wallet
	doJSON(t, mux, http.MethodPost, "/test/wallets/faucet", faucetReq, http.StatusOK, &srcAfterFaucet)
	if srcAfterFaucet.Balance != 1000 {
		t.Fatalf("faucet balance = %d, want 1000", srcAfterFaucet.Balance)
	}

	transferReq := model.TransferRequest{
		SourceWalletID:      src.WalletID,
		DestinationWalletID: dst.WalletID,
		Amount:              250,
		Nonce:               1,
		Signature:           mustSignTransferHTTP(t, src.PrivateKey, src.WalletID, dst.WalletID, 250, 1),
	}
	var transferRes model.TransferResponse
	doJSON(t, mux, http.MethodPost, "/wallets/transfer", transferReq, http.StatusOK, &transferRes)
	if transferRes.SourceBalance != 750 || transferRes.DestinationBalance != 250 || transferRes.SourceNonce != 1 {
		t.Fatalf("unexpected transfer response: %+v", transferRes)
	}

	var srcWallet model.Wallet
	doJSON(t, mux, http.MethodGet, "/wallets/"+src.WalletID, nil, http.StatusOK, &srcWallet)
	if srcWallet.Balance != 750 || srcWallet.Nonce != 1 {
		t.Fatalf("unexpected source wallet state: %+v", srcWallet)
	}

	var dstWallet model.Wallet
	doJSON(t, mux, http.MethodGet, "/wallets/"+dst.WalletID, nil, http.StatusOK, &dstWallet)
	if dstWallet.Balance != 250 || dstWallet.Nonce != 0 {
		t.Fatalf("unexpected destination wallet state: %+v", dstWallet)
	}
}

func newTestHandler() *Handler {
	repo := store.NewMemoryStore()
	svc := service.New(repo)
	return New(svc)
}

func newTestMux(h *Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/wallets", h.Wallets)
	mux.HandleFunc("/wallets/", h.WalletByID)
	mux.HandleFunc("/wallets/transfer", h.Transfer)
	mux.HandleFunc("/test/wallets/faucet", h.Faucet)
	return mux
}

func createWalletHTTP(t *testing.T, mux *http.ServeMux) model.CreateWalletResponse {
	t.Helper()
	var res model.CreateWalletResponse
	doJSON(t, mux, http.MethodPost, "/wallets", nil, http.StatusCreated, &res)
	if !common.IsHexAddress(res.WalletID) {
		t.Fatalf("invalid wallet address: %s", res.WalletID)
	}
	return res
}

func doJSON(t *testing.T, mux *http.ServeMux, method, target string, body any, expectedCode int, out any) {
	t.Helper()

	var reqBody []byte
	var err error
	if body != nil {
		reqBody, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}
	}

	req := httptest.NewRequest(method, target, bytes.NewReader(reqBody))
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rr := httptest.NewRecorder()
	mux.ServeHTTP(rr, req)

	if rr.Code != expectedCode {
		t.Fatalf("%s %s code = %d, want %d, body=%s", method, target, rr.Code, expectedCode, rr.Body.String())
	}

	if out != nil {
		if err = json.Unmarshal(rr.Body.Bytes(), out); err != nil {
			t.Fatalf("json.Unmarshal() error = %v, body=%s", err, rr.Body.String())
		}
	}
}

func mustSignTransferHTTP(t *testing.T, privateKeyHex, sourceWalletID, destinationWalletID string, amount int64, nonce uint64) string {
	t.Helper()

	privateKey, err := crypto.HexToECDSA(strings.TrimPrefix(privateKeyHex, "0x"))
	if err != nil {
		t.Fatalf("HexToECDSA() error = %v", err)
	}

	sourceKey := strings.ToLower(common.HexToAddress(sourceWalletID).Hex())
	destinationKey := strings.ToLower(common.HexToAddress(destinationWalletID).Hex())
	payload := fmt.Sprintf("%s|%s|%d|%d", sourceKey, destinationKey, amount, nonce)
	hash := crypto.Keccak256([]byte(payload))

	signature, err := crypto.Sign(hash, privateKey)
	if err != nil {
		t.Fatalf("Sign() error = %v", err)
	}
	return hex.EncodeToString(signature)
}
