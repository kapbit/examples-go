package app

import (
	"github.com/ymz-ncnk/idempo-go"

	"github.com/kapbit/examples-go/saga/ledger/domain"
)

// RepositoryBundle groups all repositories needed by a UnitOfWork.
// It provides access to the domain repositories (like AccountRepo)
// and the Idempotency store required by the idempo.Wrapper.
type RepositoryBundle struct {
	AccountRepo      domain.AccountRepository
	idempotencyStore idempo.Store
}

// NewRepositoryBundle creates a RepositoryBundle containing the
// Idempotency store. Other repositories (e.g., AccountRepo) can
// be added after creation.
func NewRepositoryBundle(idempotencyStore idempo.Store) RepositoryBundle {
	return RepositoryBundle{
		idempotencyStore: idempotencyStore,
	}
}

func (b RepositoryBundle) IdempotencyStore() idempo.Store {
	return b.idempotencyStore
}
