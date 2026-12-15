package service_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/HerreraCuadros/wallet/internal/adapter/memory"
	"github.com/HerreraCuadros/wallet/internal/domain"
	"github.com/HerreraCuadros/wallet/internal/service"
)

func newWallet() *service.WalletService {
	return service.NewWalletService(
		memory.NewAccountRepository(),
		memory.NewTransferRepository(),
	)
}

func mustCreateAccount(t *testing.T, w *service.WalletService, owner string, balance int64) domain.Account {
	t.Helper()
	account, err := w.CreateAccount(owner, balance)
	if err != nil {
		t.Fatalf("creating account %q: %v", owner, err)
	}
	return account
}

func mustBalance(t *testing.T, w *service.WalletService, id string) int64 {
	t.Helper()
	account, err := w.GetAccount(id)
	if err != nil {
		t.Fatalf("getting account %s: %v", id, err)
	}
	return account.Balance
}

func TestTransfer_Success(t *testing.T) {
	w := newWallet()
	ana := mustCreateAccount(t, w, "Ana", 10000)
	luis := mustCreateAccount(t, w, "Luis", 500)

	transfer, err := w.Transfer(ana.ID, luis.ID, 2500)
	if err != nil {
		t.Fatalf("transfer failed: %v", err)
	}

	if transfer.ID == "" || transfer.CreatedAt.IsZero() {
		t.Errorf("transfer should have ID and CreatedAt, got %+v", transfer)
	}
	if transfer.FromAccountID != ana.ID || transfer.ToAccountID != luis.ID || transfer.Amount != 2500 {
		t.Errorf("unexpected transfer: %+v", transfer)
	}
	if got := mustBalance(t, w, ana.ID); got != 7500 {
		t.Errorf("source balance = %d, want 7500", got)
	}
	if got := mustBalance(t, w, luis.ID); got != 3000 {
		t.Errorf("destination balance = %d, want 3000", got)
	}
}

func TestTransfer_InsufficientFunds(t *testing.T) {
	w := newWallet()
	ana := mustCreateAccount(t, w, "Ana", 1000)
	luis := mustCreateAccount(t, w, "Luis", 500)

	_, err := w.Transfer(ana.ID, luis.ID, 1001)

	if !errors.Is(err, domain.ErrInsufficientFunds) {
		t.Fatalf("error = %v, want ErrInsufficientFunds", err)
	}
	if got := mustBalance(t, w, ana.ID); got != 1000 {
		t.Errorf("source balance = %d, want 1000 (unchanged)", got)
	}
	if got := mustBalance(t, w, luis.ID); got != 500 {
		t.Errorf("destination balance = %d, want 500 (unchanged)", got)
	}
}

// Many goroutines move money back and forth between accounts. Whatever the
// interleaving, money must be neither created nor destroyed and no account may
// go negative. Run with -race to also catch data races.
func TestTransfer_ConcurrentKeepsTotalMoney(t *testing.T) {
	const (
		accountCount   = 5
		initialBalance = int64(1000)
		goroutines     = 500
		transferAmount = int64(70)
	)

	w := newWallet()
	ids := make([]string, accountCount)
	for i := range ids {
		ids[i] = mustCreateAccount(t, w, "owner", initialBalance).ID
	}

	var wg sync.WaitGroup
	for i := 0; i < goroutines; i++ {
		// offset is in [1, accountCount-1], so destination is never the source.
		offset := 1 + (i/accountCount)%(accountCount-1)
		from := ids[i%accountCount]
		to := ids[(i+offset)%accountCount]

		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := w.Transfer(from, to, transferAmount)
			if err != nil && !errors.Is(err, domain.ErrInsufficientFunds) {
				t.Errorf("unexpected transfer error: %v", err)
			}
		}()
	}
	wg.Wait()

	var total int64
	for _, id := range ids {
		balance := mustBalance(t, w, id)
		if balance < 0 {
			t.Errorf("account %s has negative balance %d", id, balance)
		}
		total += balance
	}
	if want := initialBalance * accountCount; total != want {
		t.Errorf("total money = %d, want %d", total, want)
	}
}
