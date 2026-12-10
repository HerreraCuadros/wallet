package service

import (
	"time"

	"github.com/HerreraCuadros/wallet/internal/domain"
)

// WalletService implements the wallet use cases.
type WalletService struct {
	accounts  AccountRepository
	transfers TransferRepository
}

func NewWalletService(accounts AccountRepository, transfers TransferRepository) *WalletService {
	return &WalletService{accounts: accounts, transfers: transfers}
}

func (s *WalletService) CreateAccount(owner string, initialBalance int64) (domain.Account, error) {
	account, err := domain.NewAccount(owner, initialBalance)
	if err != nil {
		return domain.Account{}, err
	}
	return s.accounts.Create(account), nil
}

func (s *WalletService) GetAccount(id string) (domain.Account, error) {
	return s.accounts.Get(id)
}

// Transfer moves amount cents between two accounts atomically: either the
// source is debited and the destination credited, or nothing changes.
func (s *WalletService) Transfer(fromID, toID string, amount int64) (domain.Transfer, error) {
	transfer, err := domain.NewTransfer(fromID, toID, amount, time.Now().UTC())
	if err != nil {
		return domain.Transfer{}, err
	}

	err = s.accounts.UpdatePair(fromID, toID, func(from, to *domain.Account) error {
		if err := from.Withdraw(amount); err != nil {
			return err
		}
		return to.Deposit(amount)
	})
	if err != nil {
		return domain.Transfer{}, err
	}

	return s.transfers.Create(transfer), nil
}
