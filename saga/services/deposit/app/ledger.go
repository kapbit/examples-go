package app

import (
	"context"
	"fmt"

	"github.com/kapbit/examples-go/saga/ledger/domain"
	"github.com/kapbit/examples-go/saga/ledger/dto"
	"github.com/ymz-ncnk/idempo-go"

	srlz "github.com/ymz-ncnk/idempo-go/serializer/json"
)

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

func (l Ledger) Deposit(ctx context.Context, input dto.Input) (
	dto.Success, error,
) {
	return l.wrapper.Wrap(ctx, input.TxnID, input, l.doDeposit)
}

func (l Ledger) doDeposit(ctx context.Context,
	repos RepositoryBundle,
	idempotencyKey string,
	input dto.Input,
) (success dto.Success, err error) {
	if input.Amount > 1000 {
		err = dto.Failure{Reason: fmt.Sprintf("can't deposit more than $1000 (acc: %s)", input.AccID)}
		return
	}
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
