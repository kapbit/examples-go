package main

import (
	"context"
	"fmt"
	"time"

	"github.com/kapbit/examples-go/saga/ledger/domain"
	depcmd "github.com/kapbit/examples-go/saga/services/deposit/infra/cmdstream"
	trdto "github.com/kapbit/examples-go/saga/services/transfer/dto"
	trhttp "github.com/kapbit/examples-go/saga/services/transfer/infra/http"
	trkbit "github.com/kapbit/examples-go/saga/services/transfer/infra/kapbit"
	witcmd "github.com/kapbit/examples-go/saga/services/withdrawal/infra/cmdstream"
	evnt "github.com/kapbit/kapbit-go/event"
	evs "github.com/kapbit/kapbit-go/event/store"
	"github.com/kapbit/kapbit-go/repository/mem"
)

const (
	WithdrawalAddr = "localhost:9000"
	DepositAddr    = "localhost:9001"
	TransferAddr   = "localhost:9002"
)

func main() {
	var (
		ctx        = context.Background()
		repository = mem.New(1, 1000)
	)

	// Run withdrawal, deposit and transfer services.
	runServices(ctx, repository)

	// Make 3 transfers, each transfer - one workflow.
	makeTransfers()

	// Consume workflows execution results from the storage (async results).
	printTerminalEvents(ctx, repository)
}

func runServices(ctx context.Context, repository *mem.Repository) {
	runWithdrawalService()
	runDepositService()
	time.Sleep(100 * time.Millisecond)
	runTransferService(ctx, repository)
	time.Sleep(100 * time.Millisecond)
}

func makeTransfers() {
	fmt.Println("--- Simulating Successful Transfer ---")
	makeTransfer("txn-1", "Bob", "Alice", 100)

	fmt.Println("\n--- Simulating Compensating Transfer (Limit Exceeded) ---")
	// Bob has 1900 left, trying to send 1001. Bob's withdrawal succeeds, but
	// Alice's deposit fails because of the >1000 limit, so Bob is compensated.
	makeTransfer("txn-2", "Bob", "Alice", 1001)

	fmt.Println("\n--- Simulating Failing Transfer (Insufficient Funds) ---")
	// Bob still has 1900 left (after the compensation above). Trying to send 2000 fails.
	makeTransfer("txn-3", "Bob", "Alice", 2000)
}

func printTerminalEvents(ctx context.Context, repository *mem.Repository) {
	codec := trkbit.MakeCodec()

	fmt.Println("\n--- Emitted Terminal Events ---")
	var (
		// Checkpoint handler.
		chptFn = func(chpt int64) error { return nil }

		// Event handler. Prints terminal events.
		eventFn = func(offset int64, beforeChpt bool, record evs.EventRecord) error {

			// Workflow result event
			if record.Meta["event_type"] == evs.EventTypeWorkflowResult.Value() {
				event, err := codec.Decode(record)
				if err != nil {
					panic(err)
				}
				resultEvent, ok := event.(evnt.WorkflowResultEvent)
				if !ok {
					panic("not a workflow result event")
				}
				fmt.Printf("Result event: wid: %v, result: %v\n", resultEvent.WorkflowID(),
					resultEvent.Result)
			}

			// In the following example there are only workflow result events.

			// Dead letter event
			if record.Meta["event_type"] == evs.EventTypeDeadLetter.Value() {
				event, err := codec.Decode(record)
				if err != nil {
					panic(err)
				}
				deadLetterEvent, ok := event.(evnt.DeadLetterEvent)
				if !ok {
					panic("not a dead letter event")
				}
				fmt.Printf("Dead letter event: wid: %v\n", deadLetterEvent.WorkflowID())
			}

			// Rejected event
			if record.Meta["event_type"] == evs.EventTypeRejection.Value() {
				event, err := codec.Decode(record)
				if err != nil {
					panic(err)
				}
				rejectedEvent, ok := event.(evnt.WorkflowRejectedEvent)
				if !ok {
					panic("not a rejected event")
				}
				fmt.Printf("Rejected event: wid: %v, reason: %v\n", rejectedEvent.WorkflowID(),
					rejectedEvent.Reason)
			}

			return nil
		}
	)
	for i := 0; i < repository.PartitionCount(); i++ {
		err := repository.ScanPartition(ctx, i, chptFn, eventFn)
		if err != nil {
			panic(fmt.Sprintf("Error scanning partition %d: %v", i, err))
		}
	}
}

func runWithdrawalService() {
	initialAccounts := []domain.Account{
		{ID: "Bob", Balance: 2000},
	}
	go func() {
		server, err := witcmd.MakeServer(WithdrawalAddr, initialAccounts...)
		if err != nil {
			panic(err)
		}
		_ = server.ListenAndServe(WithdrawalAddr)
	}()
}

func runDepositService() {
	initialAccounts := []domain.Account{
		{ID: "Alice", Balance: 500},
	}
	go func() {
		server, err := depcmd.MakeServer(DepositAddr, initialAccounts...)
		if err != nil {
			panic(err)
		}
		_ = server.ListenAndServe(DepositAddr)
	}()
}

func runTransferService(ctx context.Context, repository *mem.Repository) {
	witSender, err := witcmd.MakeSender(WithdrawalAddr)
	if err != nil {
		panic(err)
	}
	depSender, err := depcmd.MakeSender(DepositAddr)
	if err != nil {
		panic(err)
	}

	kbit, err := trkbit.MakeKapbit(ctx, witSender, depSender, repository)
	if err != nil {
		panic(err)
	}

	go func() {
		server := trhttp.MakeServer(TransferAddr, kbit)
		_ = server.ListenAndServe()
	}()
}

func makeTransfer(txnID, from, to string, amount int64) {
	input := trdto.Input{
		TxnID:  txnID,
		From:   from,
		To:     to,
		Amount: amount,
	}
	client := trhttp.MakeClient("http://" + TransferAddr)
	result, err := client.Transfer(input)
	if err != nil {
		fmt.Printf("client error: %v\n", err)
		return
	}
	fmt.Printf("client received result: %v\n", result)
}
