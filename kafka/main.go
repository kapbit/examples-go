package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"math/rand/v2"
	"reflect"
	"time"

	codecjson "github.com/kapbit/codec-json-go"
	"github.com/kapbit/kapbit-go"
	wfl "github.com/kapbit/kapbit-go/workflow"
	repo "github.com/kapbit/repo-go"
	repokafka "github.com/kapbit/repo-kafka-go"
)

var NopLogger = slog.New(slog.NewTextHandler(io.Discard, nil))

func main() {
	ctx := context.Background()

	defs, err := makeDefs()
	if err != nil {
		panic(err)
	}

	repository, err := makeRepository(ctx, "node-1")
	if err != nil {
		panic(err)
	}

	// Create a JSON codec to handle serialization of custom types used in workflows.
	codec := codecjson.NewCodec(
		[]reflect.Type{reflect.TypeFor[string]()}, // string type - workflow input.
		[]reflect.Type{reflect.TypeFor[Str]()},    // Str type - step outcome.
		[]reflect.Type{reflect.TypeFor[string]()}, // string type - workflow result.
	)

	// Initialize the Kapbit engine.
	kbit, err := kapbit.New(ctx, defs, codec, repository,
		kapbit.WithLogger(NopLogger),
		kapbit.WithNodeID("node-1"),
	)
	if err != nil {
		panic(err)
	}
	defer kbit.Close()

	result, err := kbit.ExecWorkflow(
		wfl.ID(fmt.Sprintf("workflow-%04d", rand.IntN(10000))),
		wfl.Type("test_workflow"),
		"hello",
	)
	fmt.Printf("test_workflow result: %v\n", result)

	// Wait for the retry worker to finish.
	time.Sleep(100 * time.Millisecond)
}

func makeDefs() ([]wfl.Definition, error) {
	def, err := MakeWorkflow()
	if err != nil {
		return nil, err
	}
	return []wfl.Definition{def}, nil
}

func makeRepository(ctx context.Context, nodeID string) (
	*repo.Repository, error,
) {
	return repokafka.New(ctx,
		repokafka.WithLogger(NopLogger),
		repokafka.WithNodeID(nodeID),
		repokafka.WithBootstrapServers("localhost:9092"),
	)
}
