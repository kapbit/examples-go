package kapbit

import (
	"context"
	"errors"
	"fmt"

	sndr "github.com/cmd-stream/cmd-stream-go/sender"
	"github.com/kapbit/examples-go/saga/ledger/dto"
	"github.com/kapbit/examples-go/saga/services/deposit/infra/cmdstream/cmds"
	"github.com/ymz-ncnk/circbrk-go"

	"github.com/kapbit/examples-go/saga/services/deposit/infra/cmdstream/results"

	rcvr "github.com/kapbit/examples-go/saga/services/deposit/infra/cmdstream/receiver"
	tdto "github.com/kapbit/examples-go/saga/services/transfer/dto"
	codes "github.com/kapbit/kapbit-go/codes"
	wfl "github.com/kapbit/kapbit-go/workflow"
)

func NewDepositStep(cb *circbrk.CircuitBreaker,
	sender sndr.Sender[rcvr.Ledger],
) wfl.Step {
	return wfl.Step{
		Execute: DepositAction{cb, sender},
	}
}

type DepositAction struct {
	cb     *circbrk.CircuitBreaker
	sender sndr.Sender[rcvr.Ledger]
}

func (s DepositAction) Run(ctx context.Context, input wfl.Input,
	progress *wfl.Progress,
) (outcome wfl.Outcome, err error) {
	if !s.cb.Allow() {
		return nil, codes.NewCircuitBreakerOpenError("deposit")
	}
	transfer := input.(tdto.Input)
	cmd := cmds.DepositCmd(dto.Input{
		TxnID:  transfer.TxnID,
		AccID:  transfer.To,
		Amount: transfer.Amount,
	})
	result, err := s.sender.Send(ctx, cmd)
	if err != nil {
		s.cb.Fail()
		return
	}
	switch r := result.(type) {
	case results.Error:
		s.cb.Fail()
		err = errors.New(r.Msg)

	case results.Fail:
		s.cb.Success()
		outcome = tdto.NewFailDepositOutcome(dto.Failure(r))

	case results.Success:
		s.cb.Success()
		outcome = tdto.NewSuccessDepositOutcome(dto.Success(r))

	default:
		panic(fmt.Sprintf("unexpected result type %T", result))
	}

	return
}
