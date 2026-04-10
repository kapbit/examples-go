package kapbit

import (
	"context"
	"errors"
	"fmt"

	sndr "github.com/cmd-stream/cmd-stream-go/sender"
	"github.com/kapbit/examples-go/saga/ledger/dto"
	"github.com/kapbit/examples-go/saga/services/withdrawal/infra/cmdstream/cmds"
	"github.com/ymz-ncnk/circbrk-go"

	"github.com/kapbit/examples-go/saga/services/withdrawal/infra/cmdstream/results"

	tdto "github.com/kapbit/examples-go/saga/services/transfer/dto"
	rcvr "github.com/kapbit/examples-go/saga/services/withdrawal/infra/cmdstream/receiver"
	codes "github.com/kapbit/kapbit-go/codes"
	wfl "github.com/kapbit/kapbit-go/workflow"
)

func NewWithdrawStep(cb *circbrk.CircuitBreaker,
	sender sndr.Sender[rcvr.Ledger],
) wfl.Step {
	return wfl.Step{
		Execute:    WithdrawAction{cb, sender},
		Compensate: UndoWithdrawAction{cb, sender},
	}
}

type WithdrawAction struct {
	cb     *circbrk.CircuitBreaker
	sender sndr.Sender[rcvr.Ledger]
}

func (s WithdrawAction) Run(ctx context.Context, input wfl.Input,
	progress *wfl.Progress,
) (outcome wfl.Outcome, err error) {
	if !s.cb.Allow() {
		return nil, codes.NewCircuitBreakerOpenError("withdrawal")
	}

	transfer := input.(tdto.Input)
	cmd := cmds.WithdrawCmd(dto.Input{
		TxnID:  transfer.TxnID,
		AccID:  transfer.From,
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
		outcome = tdto.NewFailWithdrawOutcome(dto.Failure(r))

	case results.Success:
		s.cb.Success()
		outcome = tdto.NewSuccessWithdrawOutcome(dto.Success(r))

	default:
		panic(fmt.Sprintf("unexpected result type %T", result))
	}
	return
}

type UndoWithdrawAction struct {
	cb     *circbrk.CircuitBreaker
	sender sndr.Sender[rcvr.Ledger]
}

func (s UndoWithdrawAction) Run(ctx context.Context, input wfl.Input,
	progress *wfl.Progress,
) (outcome wfl.Outcome, err error) {
	if !s.cb.Allow() {
		return nil, codes.NewCircuitBreakerOpenError("withdrawal")
	}
	transfer := input.(tdto.Input)
	cmd := cmds.UndoWithdrawCmd(dto.Input{
		TxnID:  transfer.TxnID,
		AccID:  transfer.From,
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

	case results.Success:
		s.cb.Success()
		outcome = tdto.NewSuccessWithdrawOutcome(dto.Success(r))

	default:
		panic(fmt.Sprintf("unexpected result type %T", result))
	}
	return
}
