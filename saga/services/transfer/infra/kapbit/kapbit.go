package kapbit

import (
	"context"
	"io"
	"log/slog"
	"reflect"

	sndr "github.com/cmd-stream/cmd-stream-go/sender"
	cdc "github.com/kapbit/codec-go"
	cdcjson "github.com/kapbit/codec-json-go"
	drcvr "github.com/kapbit/examples-go/saga/services/deposit/infra/cmdstream/receiver"
	"github.com/kapbit/examples-go/saga/services/transfer/dto"
	wrcvr "github.com/kapbit/examples-go/saga/services/withdrawal/infra/cmdstream/receiver"
	"github.com/kapbit/kapbit-go"
	evs "github.com/kapbit/kapbit-go/event/store"
	wfl "github.com/kapbit/kapbit-go/workflow"
	"github.com/ymz-ncnk/circbrk-go"
)

var NopLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

func MakeKapbit(ctx context.Context, witSender sndr.Sender[wrcvr.Ledger],
	depSender sndr.Sender[drcvr.Ledger], repository evs.Repository,
) (kbit *kapbit.Kapbit, err error) {
	var (
		witCB         = circbrk.New()
		depCB         = circbrk.New()
		resultBuilder = wfl.ActionFn[wfl.Result](BuildResult)
	)

	// We have only one workflow definition.
	def, err := wfl.NewDefinition("transfer", resultBuilder,
		NewWithdrawStep(witCB, witSender),
		NewDepositStep(depCB, depSender),
	)
	if err != nil {
		return
	}
	defs := []wfl.Definition{def}

	// TODO NodeID option is required.
	return kapbit.New(ctx, defs, MakeCodec(), repository,
		kapbit.WithNodeID("node-1"),
		kapbit.WithLogger(NopLogger),
	)
}

func MakeCodec() cdc.Codec {
	return cdcjson.NewCodec(
		[]reflect.Type{
			reflect.TypeFor[dto.Input](),
		},
		[]reflect.Type{
			reflect.TypeFor[dto.DepositOutcome](),
			reflect.TypeFor[dto.WithdrawOutcome](),
		},
		[]reflect.Type{
			reflect.TypeFor[dto.Result](),
		},
	)
}
