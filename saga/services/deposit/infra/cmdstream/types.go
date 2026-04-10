package cmdstream

import (
	"reflect"

	"github.com/kapbit/examples-go/saga/services/deposit/infra/cmdstream/cmds"
	"github.com/kapbit/examples-go/saga/services/deposit/infra/cmdstream/results"
)

func types() ([]reflect.Type, []reflect.Type) {
	var (
		cmdTypes = []reflect.Type{
			reflect.TypeFor[cmds.DepositCmd](),
		}
		resultTypes = []reflect.Type{
			reflect.TypeFor[results.Success](),
			reflect.TypeFor[results.Fail](),
		}
	)
	return cmdTypes, resultTypes
}
