# Simple Kapbit Example

A minimal, single-process introduction to **Kapbit**. It demonstrates core saga 
orchestration concepts using simple console-printing workflow steps.

## Scenarios

The example runs three distinct scenarios:

1.  Success Workflow: A 3nd-step process where every step completes 
    successfully.
2.  Compensate Workflow: A 3nd-step process that fails at the third step, 
    triggering automatic compensation (rollback) for the first two steps.
3.  Retry Workflow: A single-step process that fails with a transient error. 
    Kapbit automatically retries the operation until it eventually succeeds.

## Key Concepts

- **Progress**: Every workflow step outcome is recorded in a `Progress` object, 
  ensuring the engine knows exactly what has finished and what needs 
  compensation.
- **Result Builder**: A dedicated function that compiles the final workflow 
  result based on the collected execution and compensation outcomes.

## Running

```bash
go run .
```