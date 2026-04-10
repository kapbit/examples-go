package dto

import "fmt"

type Input struct {
	TxnID  string
	AccID  string
	Amount int64
}

func (i Input) Hash() (string, error) {
	return fmt.Sprintf("%s:%s:%d", i.TxnID, i.AccID, i.Amount), nil
}
