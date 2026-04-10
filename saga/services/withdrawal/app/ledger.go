package app

import (
	"context"
	"fmt"

	"github.com/kapbit/examples-go/saga/ledger/domain"
	"github.com/kapbit/examples-go/saga/ledger/dto"
	"github.com/ymz-ncnk/idempo-go"

	srlz "github.com/ymz-ncnk/idempo-go/serializer/json"
)

// Ledger is the application-level service that provides the withdrawal
// and refund operations.
type Ledger struct {
	wrapper idempo.Wrapper[RepositoryBundle, dto.Input,
		dto.Success, dto.Failure]
}

func NewLedger(unitOfWork idempo.UnitOfWork[RepositoryBundle]) Ledger {
	conf := idempo.Config[RepositoryBundle, dto.Success, dto.Failure]{
		UnitOfWork: unitOfWork,
		SuccessSer: srlz.JSONSerializer[dto.Success]{},
		FailureSer: srlz.JSONSerializer[dto.Failure]{},
	}
	return Ledger{
		wrapper: idempo.NewWrapper[RepositoryBundle, dto.Input](conf),
	}
}

func (l Ledger) Withdraw(ctx context.Context, input dto.Input) (
	dto.Success, error,
) {
	return l.wrapper.Wrap(ctx, input.TxnID, input, l.doWithdraw)
}

func (l Ledger) UndoWithdraw(ctx context.Context, input dto.Input) (dto.Success,
	error,
) {
	return l.wrapper.Wrap(ctx, input.TxnID, input, l.undoWithdraw)
}

func (l Ledger) doWithdraw(ctx context.Context, repos RepositoryBundle,
	idempotencyKey string,
	input dto.Input,
) (success dto.Success, err error) {
	acc, err := repos.AccountRepo.Get(input.AccID)
	if err != nil {
		if err == domain.ErrNotFound {
			err = dto.Failure{Reason: fmt.Sprintf("account not found: %s", input.AccID)}
		}
		return
	}
	if acc.Balance < input.Amount {
		err = dto.Failure{Reason: fmt.Sprintf("insufficient funds (acc: %s)", input.AccID)}
		return
	}
	acc.Balance -= input.Amount
	err = repos.AccountRepo.Update(acc)
	return
}

func (l Ledger) undoWithdraw(ctx context.Context, repos RepositoryBundle,
	idempotencyKey string,
	input dto.Input,
) (success dto.Success, err error) {
	acc, err := repos.AccountRepo.Get(input.AccID)
	if err != nil {
		if err == domain.ErrNotFound {
			err = dto.Failure{Reason: fmt.Sprintf("account not found: %s", input.AccID)}
		}
		return
	}
	acc.Balance += input.Amount
	err = repos.AccountRepo.Update(acc)
	return
}
