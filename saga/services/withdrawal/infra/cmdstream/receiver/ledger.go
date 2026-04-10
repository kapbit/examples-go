package receiver

import (
	"context"

	"github.com/kapbit/examples-go/saga/ledger/dto"
)

type Ledger interface {
	Withdraw(ctx context.Context, input dto.Input) (dto.Success, error)
	UndoWithdraw(ctx context.Context, input dto.Input) (dto.Success, error)
}
