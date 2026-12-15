package http

import (
	"net/http"

	"github.com/HerreraCuadros/wallet/internal/domain"
)

// WalletService is the inbound port this adapter drives. It is declared here,
// on the consumer side, so the adapter depends only on what it uses.
type WalletService interface {
	CreateAccount(owner string, initialBalance int64) (domain.Account, error)
	GetAccount(id string) (domain.Account, error)
	Transfer(fromID, toID string, amount int64) (domain.Transfer, error)
}

// NewRouter registers the API routes.
func NewRouter(wallet WalletService) http.Handler {
	h := NewHandler(wallet)

	mux := http.NewServeMux()
	mux.HandleFunc("POST /accounts", h.createAccount)
	mux.HandleFunc("GET /accounts/{id}", h.getAccount)
	mux.HandleFunc("POST /transfers", h.createTransfer)
	mux.HandleFunc("/", h.notFound) // keep unknown routes answering JSON
	return mux
}
