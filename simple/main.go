package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"reflect"

	"github.com/kapbit/kapbit-go"
	"github.com/kapbit/kapbit-go/repository/mem"
	wfl "github.com/kapbit/kapbit-go/workflow"

	cdcjson "github.com/kapbit/codec-json-go"
)

const (
	Partitions       = 1
	PayloadSizeLimit = 1000
)

var NopLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

func main() {
	var (
		ctx = context.Background()
		// Initialize the in-memory repository with 1 partition.
		repository = mem.New(Partitions, PayloadSizeLimit)
	)

	// All workflow definitions.
	defs, err := makeDefs()
	if err != nil {
		panic(err)
	}

	// Create a JSON codec to handle serialization of custom types used in workflows.
	codec := cdcjson.NewCodec(
		[]reflect.Type{reflect.TypeFor[Str]()},   // Str type - workflow input.
		[]reflect.Type{reflect.TypeFor[Num]()},   // Num type - step outcome.
		[]reflect.Type{reflect.TypeFor[Float]()}, // Float type - workflow result.
	)

	// Initialize the Kapbit engine.
	kbit, err := kapbit.New(ctx, defs, codec, repository,
		kapbit.WithNodeID("node-1"),
		kapbit.WithLogger(NopLogger), // Silence internal logs for this example.
	)
	if err != nil {
		panic(err)
	}
	defer kbit.Close()

	// Scenario 1: A workflow where all steps succeed.
	runSuccess(kbit)
	fmt.Println("")

	// Scenario 2: A workflow that returns a failure outcome at Step 3 and
	// triggers compensation for successfully completed previous steps.
	runCompensate(kbit)
	fmt.Println("")

	// Scenario 3: A workflow that fails with a transient error and is
	// automatically scheduled for retry.
	runRetry(kbit)
}

func runSuccess(kbit *kapbit.Kapbit) {
	fmt.Println("--- Executing Success Workflow ---")

	result, err := kbit.ExecWorkflow(
		"workflow-1",
		wfl.Type("success_workflow"),
		Str("hello"),
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("success_workflow result: %v\n", result)
}

func runCompensate(kbit *kapbit.Kapbit) {
	// Note: If a compensation action returns a failure outcome, the workflow
	// will be terminated with a dead-letter event.
	// Note: Compensation action in a step is not required and could be omitted.
	fmt.Println("--- Executing Compensate Workflow ---")
	result, err := kbit.ExecWorkflow(
		"workflow-2",
		wfl.Type("compensate_workflow"),
		Str("hello"),
	)
	if err != nil {
		panic(err)
	}
	fmt.Printf("compensate_workflow result: %v\n", result)
}

func runRetry(kbit *kapbit.Kapbit) {
	// Note: If you are interested in a result of a failed workflow - it can be
	// consumed from the storage (after the workflow is completed).
	fmt.Println("--- Executing Retry Workflow ---")
	result, err := kbit.ExecWorkflow(
		"workflow-3",
		wfl.Type("retry_workflow"),
		Str("hello"),
	)
	if err != nil {
		fmt.Printf("retry_workflow result: <none> (error: %v)\n", err)
	} else {
		fmt.Printf("retry_workflow result: %v\n", result)
	}
	_ = result
}

func makeDefs() ([]wfl.Definition, error) {
	def1, err := MakeSuccessWorkflow()
	if err != nil {
		return nil, err
	}
	def2, err := MakeCompensateWorkflow()
	if err != nil {
		return nil, err
	}
	def3, err := MakeRetryWorkflow()
	if err != nil {
		return nil, err
	}
	return []wfl.Definition{def1, def2, def3}, nil
}
