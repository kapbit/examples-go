package cmdstream

import (
	"reflect"

	"github.com/kapbit/examples-go/saga/services/withdrawal/infra/cmdstream/cmds"
	"github.com/kapbit/examples-go/saga/services/withdrawal/infra/cmdstream/results"
)

func types() ([]reflect.Type, []reflect.Type) {
	var (
		cmdTypes = []reflect.Type{
			reflect.TypeFor[cmds.WithdrawCmd](),
			reflect.TypeFor[cmds.UndoWithdrawCmd](),
		}
		resultTypes = []reflect.Type{
			reflect.TypeFor[results.Error](),
			reflect.TypeFor[results.Success](),
			reflect.TypeFor[results.Fail](),
		}
	)
	return cmdTypes, resultTypes
}
