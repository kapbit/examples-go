package dto

type Failure struct {
	Reason string
}

func (e Failure) Error() string {
	return e.Reason
}

func (e Failure) IdempotentFailure() {}
