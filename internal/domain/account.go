package domain

import (
	"fmt"
	"strings"
)

// Account is a wallet account. Balance is expressed in cents.
type Account struct {
	ID      string
	Owner   string
	Balance int64
}

// NewAccount builds an account that has not been persisted yet (empty ID).
// The repository is responsible for assigning the ID.
func NewAccount(owner string, initialBalance int64) (Account, error) {
	if strings.TrimSpace(owner) == "" {
		return Account{}, fmt.Errorf("%w: owner is required", ErrInvalidInput)
	}
	if initialBalance < 0 {
		return Account{}, fmt.Errorf("%w: initial balance cannot be negative", ErrInvalidInput)
	}
	return Account{Owner: owner, Balance: initialBalance}, nil
}

// Withdraw removes amount from the balance. It never lets the balance go negative.
func (a *Account) Withdraw(amount int64) error {
	if err := validateAmount(amount); err != nil {
		return err
	}
	if a.Balance < amount {
		return fmt.Errorf("%w: account %s has %d, needs %d", ErrInsufficientFunds, a.ID, a.Balance, amount)
	}
	a.Balance -= amount
	return nil
}

// Deposit adds amount to the balance.
func (a *Account) Deposit(amount int64) error {
	if err := validateAmount(amount); err != nil {
		return err
	}
	a.Balance += amount
	return nil
}

func validateAmount(amount int64) error {
	if amount <= 0 {
		return fmt.Errorf("%w: amount must be greater than zero", ErrInvalidInput)
	}
	return nil
}
