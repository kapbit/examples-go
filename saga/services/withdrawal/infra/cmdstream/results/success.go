package results

import "github.com/kapbit/examples-go/saga/ledger/dto"

type Success dto.Success

func (s Success) LastOne() bool {
	return true
}
