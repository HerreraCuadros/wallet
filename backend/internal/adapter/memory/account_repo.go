// Package memory contains in-memory implementations of the repository ports.
package memory

import (
	"fmt"
	"sync"

	"github.com/HerreraCuadros/wallet/internal/domain"
)

// AccountRepository keeps accounts in a map guarded by a single mutex.
//
// Accounts are stored and returned by value, so no pointer ever escapes the
// lock and readers can never race with writers.
type AccountRepository struct {
	mu       sync.Mutex
	accounts map[string]domain.Account
	lastID   int
}

func NewAccountRepository() *AccountRepository {
	return &AccountRepository{accounts: make(map[string]domain.Account)}
}

func (r *AccountRepository) Create(account domain.Account) domain.Account {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.lastID++
	account.ID = fmt.Sprintf("acc_%d", r.lastID)
	r.accounts[account.ID] = account
	return account
}

func (r *AccountRepository) Get(id string) (domain.Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.find(id)
}

// UpdatePair applies update to copies of both accounts and commits them only
// if update succeeds. Holding one lock for the whole operation makes it atomic
// and, since there is a single lock, deadlock-free.
func (r *AccountRepository) UpdatePair(fromID, toID string, update func(from, to *domain.Account) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	from, err := r.find(fromID)
	if err != nil {
		return err
	}
	to, err := r.find(toID)
	if err != nil {
		return err
	}

	if err := update(&from, &to); err != nil {
		return err
	}

	r.accounts[from.ID] = from
	r.accounts[to.ID] = to
	return nil
}

// find must be called with r.mu held.
func (r *AccountRepository) find(id string) (domain.Account, error) {
	account, ok := r.accounts[id]
	if !ok {
		return domain.Account{}, fmt.Errorf("%w: %s", domain.ErrNotFound, id)
	}
	return account, nil
}
