package dto

import "github.com/kapbit/examples-go/saga/ledger/dto"

type DepositOutcome struct {
	IsFailure   bool
	FailData    dto.Failure
	SuccessData dto.Success
}

func (o DepositOutcome) Failure() bool {
	return o.IsFailure
}

func (o DepositOutcome) Fail() dto.Failure {
	return o.FailData
}

func (o DepositOutcome) Success() dto.Success {
	return o.SuccessData
}

type WithdrawOutcome struct {
	IsFailure   bool
	FailData    dto.Failure
	SuccessData dto.Success
}

func (o WithdrawOutcome) Failure() bool {
	return o.IsFailure
}

func (o WithdrawOutcome) Fail() dto.Failure {
	return o.FailData
}

func (o WithdrawOutcome) Success() dto.Success {
	return o.SuccessData
}

func NewFailDepositOutcome(fail dto.Failure) DepositOutcome {
	return DepositOutcome{
		IsFailure: true,
		FailData:  fail,
	}
}

func NewSuccessDepositOutcome(success dto.Success) DepositOutcome {
	return DepositOutcome{
		SuccessData: success,
	}
}

func NewFailWithdrawOutcome(fail dto.Failure) WithdrawOutcome {
	return WithdrawOutcome{
		IsFailure: true,
		FailData:  fail,
	}
}

func NewSuccessWithdrawOutcome(success dto.Success) WithdrawOutcome {
	return WithdrawOutcome{
		SuccessData: success,
	}
}
