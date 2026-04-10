package main

import (
	"context"
	"fmt"

	wfl "github.com/kapbit/kapbit-go/workflow"
)

func MakeSuccessWorkflow() (wfl.Definition, error) {
	var (
		// Result builder is a function that compiles the final workflow result
		// based on the workflow input, collected execution and compensation outcomes.
		resultBuilder = wfl.ActionFn[wfl.Result](
			func(ctx context.Context, input wfl.Input, progress *wfl.Progress) (
				result wfl.Result, err error,
			) {
				fmt.Printf("[ResultBuilder] Building result from: input=%v, progress=%v\n",
					input, FormatProgress(progress))
				return Float(0.1), nil
			},
		)

		// Step 1 is a simple action that returns a Num outcome.
		step1 = wfl.Step{
			Execute: wfl.ActionFn[wfl.Outcome](
				func(ctx context.Context, input wfl.Input, progress *wfl.Progress) (
					outcome wfl.Outcome, err error,
				) {
					outcome = Num(1)
					fmt.Printf("---> Step 1 Executing: input=%v, outcome=%v, progress=%v\n",
						input, outcome, FormatProgress(progress))
					return outcome, nil
				},
			),
		}

		// Step 2 is a simple action that returns a Num outcome.
		step2 = wfl.Step{
			Execute: wfl.ActionFn[wfl.Outcome](
				func(ctx context.Context, input wfl.Input, progress *wfl.Progress) (
					outcome wfl.Outcome, err error,
				) {
					outcome = Num(2)
					fmt.Printf("---> Step 2 Executing: input=%v, outcome=%v, progress=%v\n",
						input, outcome, FormatProgress(progress))
					return outcome, nil
				},
			),
		}

		// Step 3 is a simple action that returns a Num outcome.
		step3 = wfl.Step{
			Execute: wfl.ActionFn[wfl.Outcome](
				func(ctx context.Context, input wfl.Input, progress *wfl.Progress) (
					outcome wfl.Outcome, err error,
				) {
					outcome = Num(3)
					fmt.Printf("---> Step 3 Executing: input=%v, outcome=%v, progress=%v\n",
						input, outcome, FormatProgress(progress))
					return outcome, nil
				},
			),
		}
	)

	return wfl.NewDefinition("success_workflow", resultBuilder,
		step1,
		step2,
		step3,
	)
}

func FormatProgress(progress *wfl.Progress) string {
	var exec, comp []wfl.Outcome
	progress.ForEachExecution(func(o wfl.Outcome) error {
		exec = append(exec, o)
		return nil
	})
	progress.ForEachCompensation(func(o wfl.Outcome) error {
		comp = append(comp, o)
		return nil
	})
	return fmt.Sprintf("{exec: %v, comp: %v}", exec, comp)
}
