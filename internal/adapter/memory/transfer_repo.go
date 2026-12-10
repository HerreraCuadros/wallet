package memory

import (
	"fmt"
	"sync"

	"github.com/HerreraCuadros/wallet/internal/domain"
)

// TransferRepository keeps the transfer history in memory.
type TransferRepository struct {
	mu        sync.Mutex
	transfers map[string]domain.Transfer
	lastID    int
}

func NewTransferRepository() *TransferRepository {
	return &TransferRepository{transfers: make(map[string]domain.Transfer)}
}

func (r *TransferRepository) Create(transfer domain.Transfer) domain.Transfer {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.lastID++
	transfer.ID = fmt.Sprintf("trf_%d", r.lastID)
	r.transfers[transfer.ID] = transfer
	return transfer
}
