package main

import (
	"context"
	"fmt"
	"time"

	wfl "github.com/kapbit/kapbit-go/workflow"
)

const Step2Delay = 5 * time.Second

func MakeWorkflow() (wfl.Definition, error) {
	var (
		// Result builder is a function that compiles the final workflow result
		// based on the workflow input, collected execution and compensation outcomes.
		resultBuilder = wfl.ActionFn[wfl.Result](
			func(ctx context.Context, input wfl.Input, progress *wfl.Progress) (
				result wfl.Result, err error,
			) {
				return "result", nil
			},
		)

		// Step 1 is a simple action that returns a string outcome.
		step1 = wfl.Step{
			Execute: wfl.ActionFn[wfl.Outcome](
				func(ctx context.Context, input wfl.Input, progress *wfl.Progress) (
					outcome wfl.Outcome, err error,
				) {
					fmt.Printf("---> Step 1 Done (%v), you have %v to Ctrl+c\n",
						progress.WorkflowID(), Step2Delay)
					return Str("step1 outcome"), nil
				},
			),
		}

		step2 = wfl.Step{
			Execute: wfl.ActionFn[wfl.Outcome](
				func(ctx context.Context, input wfl.Input, progress *wfl.Progress) (
					outcome wfl.Outcome, err error,
				) {
					time.Sleep(Step2Delay)
					fmt.Printf("---> Step 2 Done (%v)\n", progress.WorkflowID())
					return Str("step2 outcome"), nil
				},
			),
		}
	)
	return wfl.NewDefinition("test_workflow", resultBuilder,
		step1,
		step2,
	)
}
