package cmdstream

import (
	cmdstream "github.com/cmd-stream/cmd-stream-go"
	csrv "github.com/cmd-stream/cmd-stream-go/core/srv"
	srv "github.com/cmd-stream/cmd-stream-go/server"
	cdcjson "github.com/cmd-stream/codec-json-go"
	"github.com/hashicorp/go-memdb"
	"github.com/kapbit/examples-go/saga/ledger/domain"
	infra "github.com/kapbit/examples-go/saga/ledger/infra/memdb"
	"github.com/kapbit/examples-go/saga/services/withdrawal/app"
	rcvr "github.com/kapbit/examples-go/saga/services/withdrawal/infra/cmdstream/receiver"
	uow "github.com/ymz-ncnk/idempo-go/uow/memdb"
)

func MakeServer(addr string, initialAccounts ...domain.Account) (*csrv.Server,
	error,
) {
	var (
		ledger  = makeLedger(initialAccounts...)
		codec   = cdcjson.NewServerCodec[rcvr.Ledger](types())
		invoker = srv.NewInvoker[rcvr.Ledger](ledger)
	)
	return cmdstream.NewServerWithInvoker(invoker, codec)
}

func makeLedger(initialAccounts ...domain.Account) app.Ledger {
	db, err := infra.NewMemDB()
	if err != nil {
		panic(err)
	}
	txn := db.Txn(true)
	for _, acc := range initialAccounts {
		if err := txn.Insert(infra.AccountsTableName, acc); err != nil {
			panic(err)
		}
	}
	txn.Commit()

	var (
		factory = func(tx *memdb.Txn) app.RepositoryBundle {
			bundle := app.NewRepositoryBundle(uow.NewIdempotencyStore(tx))
			bundle.AccountRepo = infra.NewAccountRepository(tx)
			return bundle
		}
		unitOfWork = uow.NewUnitOfWork(db, factory)
	)
	return app.NewLedger(unitOfWork)
}
