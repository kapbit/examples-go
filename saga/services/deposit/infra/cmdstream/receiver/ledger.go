package receiver

import (
	"context"

	"github.com/kapbit/examples-go/saga/ledger/dto"
)

type Ledger interface {
	Deposit(ctx context.Context, input dto.Input) (dto.Success, error)
}
