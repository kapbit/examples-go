package main

import (
	"context"
	"fmt"

	wfl "github.com/kapbit/kapbit-go/workflow"
)

func MakeRetryWorkflow() (wfl.Definition, error) {
	var (
		// Counter is used to simulate a transient step action error.
		counter int

		// Result builder is a function that compiles the final workflow result
		// based on the workflow input, collected execution and compensation outcomes.
		resultBuilder = wfl.ActionFn[wfl.Result](
			func(ctx context.Context, input wfl.Input, progress *wfl.Progress) (
				result wfl.Result, err error,
			) {
				fmt.Printf("[ResultBuilder] Building result from: input=%v, progress=%v\n",
					input, FormatProgress(progress))
				return Float(0.3), nil
			},
		)

		// Step action fails 3 times and then succeeds.
		step = wfl.Step{
			Execute: wfl.ActionFn[wfl.Outcome](
				func(ctx context.Context, input wfl.Input, progress *wfl.Progress) (
					outcome wfl.Outcome, err error,
				) {
					if counter < 3 {
						counter++
						err = fmt.Errorf("failed to execute step 1")
						return
					}
					outcome = Num(1)
					fmt.Printf("---> Step 1 Executing: input=%v, outcome=%v, progress=%v\n",
						input, outcome, FormatProgress(progress))
					return outcome, nil
				},
			),
		}
	)

	return wfl.NewDefinition("retry_workflow", resultBuilder, step)
}
