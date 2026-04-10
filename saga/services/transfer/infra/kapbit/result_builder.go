package kapbit

import (
	"context"

	"github.com/kapbit/examples-go/saga/services/transfer/dto"
	wfl "github.com/kapbit/kapbit-go/workflow"
)

var BuildResult = func(ctx context.Context, input wfl.Input, progress *wfl.Progress) (
	result wfl.Result, err error,
) {
	result = dto.Result("success")

	// If there are any compensation outcomes, it means the workflow failed at
	// some point.
	// We need to determine the reason for the failure.
	if progress.CompensationLen() > 0 {
		index, outcome, _ := progress.LastExecutionOutcome()
		switch index {
		case 1:
			// Deposit failed.
			result = dto.Result(outcome.(dto.DepositOutcome).Fail().Reason)
		default:
			panic("unexpected index")
		}
	}

	// If there are no compensation outcomes, and execution length < 2, it means
	// the workflow failed at the first step.
	if progress.CompensationLen() == 0 && progress.ExecutionLen() < 2 {
		_, outcome, _ := progress.LastExecutionOutcome()
		// Withdraw failed.
		result = dto.Result(outcome.(dto.WithdrawOutcome).Fail().Reason)
	}

	return
}
