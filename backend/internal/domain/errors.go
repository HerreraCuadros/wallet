// Package domain contains the wallet business entities and rules.
// It has no dependencies on HTTP, storage or any other infrastructure.
package domain

import "errors"

// Sentinel errors. Callers wrap them with context (fmt.Errorf("%w: ...")) and
// outer layers use errors.Is to decide how to react.
var (
	ErrInvalidInput      = errors.New("invalid input")
	ErrNotFound          = errors.New("account not found")
	ErrInsufficientFunds = errors.New("insufficient funds")
)
