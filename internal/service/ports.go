// Package service holds the application use cases and the ports (interfaces)
// it needs from the outside world. Adapters implement those ports.
package service

import "github.com/HerreraCuadros/wallet/internal/domain"

// AccountRepository is the outbound port for account persistence.
type AccountRepository interface {
	// Create stores a new account and returns it with its assigned ID.
	Create(account domain.Account) domain.Account

	// Get returns the account or domain.ErrNotFound.
	Get(id string) (domain.Account, error)

	// UpdatePair runs update atomically over two distinct accounts. If either
	// account does not exist it returns domain.ErrNotFound; if update returns
	// an error nothing is persisted. fromID and toID must be different.
	UpdatePair(fromID, toID string, update func(from, to *domain.Account) error) error
}

// TransferRepository is the outbound port for transfer persistence.
type TransferRepository interface {
	// Create stores a new transfer and returns it with its assigned ID.
	Create(transfer domain.Transfer) domain.Transfer
}
