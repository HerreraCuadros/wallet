package domain

import (
	"fmt"
	"time"
)

// Transfer is the record of money moved between two accounts. Amount is in cents.
type Transfer struct {
	ID            string
	FromAccountID string
	ToAccountID   string
	Amount        int64
	CreatedAt     time.Time
}

// NewTransfer builds a transfer that has not been persisted yet (empty ID).
// The repository is responsible for assigning the ID.
func NewTransfer(fromAccountID, toAccountID string, amount int64, createdAt time.Time) (Transfer, error) {
	if fromAccountID == "" || toAccountID == "" {
		return Transfer{}, fmt.Errorf("%w: from_account_id and to_account_id are required", ErrInvalidInput)
	}
	if fromAccountID == toAccountID {
		return Transfer{}, fmt.Errorf("%w: cannot transfer to the same account", ErrInvalidInput)
	}
	if err := validateAmount(amount); err != nil {
		return Transfer{}, err
	}
	return Transfer{
		FromAccountID: fromAccountID,
		ToAccountID:   toAccountID,
		Amount:        amount,
		CreatedAt:     createdAt,
	}, nil
}
