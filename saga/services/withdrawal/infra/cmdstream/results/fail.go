package results

import "github.com/kapbit/examples-go/saga/ledger/dto"

type Fail dto.Failure

func (f Fail) LastOne() bool {
	return true
}
