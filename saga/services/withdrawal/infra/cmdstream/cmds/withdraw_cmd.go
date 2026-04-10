package cmds

import (
	"context"
	"time"

	"github.com/cmd-stream/cmd-stream-go/core"
	"github.com/kapbit/examples-go/saga/ledger/dto"
	rcvr "github.com/kapbit/examples-go/saga/services/withdrawal/infra/cmdstream/receiver"
	results "github.com/kapbit/examples-go/saga/services/withdrawal/infra/cmdstream/results"
)

type WithdrawCmd dto.Input

func (c WithdrawCmd) Exec(ctx context.Context, seq core.Seq, at time.Time,
	ledger rcvr.Ledger, proxy core.Proxy,
) (err error) {
	var result core.Result

	success, err := ledger.Withdraw(ctx, dto.Input(c))
	if err != nil {
		if failure, ok := err.(dto.Failure); ok {
			result = results.Fail(failure)
		} else {
			result = results.Error{Msg: err.Error()}
		}
	} else {
		result = results.Success(success)
	}
	_, err = proxy.Send(seq, result)
	return
}
