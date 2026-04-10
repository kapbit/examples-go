# Fund Transfer Example (Saga Pattern)

This example demonstrates a distributed **Saga Pattern** using the
[Kapbit](https://github.com/kapbit) engine. It simulates a bank transfer
involving three independent microservices: Transfer, Withdrawal, and Deposit.

The system is designed for high resilience, employing **idempotency** and 
**circuit breakers** to handle network failures and service outages gracefully.

## Services

1. Transfer Service: The orchestrator. It receives transfer requests
   and executes a `Kapbit` workflow to coordinate the saga.
2. Withdrawal Service: Takes funds out of an account.
3. Deposit Service: Puts funds into an account.

```
                         ------------------
                        | Transfer Service |
                        |      (HTTP)      |
                         ------------------
                            |          |
                            v          v
           --------------------      -----------------
          | Withdrawal Service |    | Deposit Service |
          |    (cmd-stream)    |    |  (cmd-stream)   |
           --------------------      -----------------
```

## The Saga Workflow

The distributed transaction consists of two primary steps with automatic 
compensation logic managed by Kapbit:

1. Withdraw: Deducts funds from the source account. If this step fails 
   (e.g., insufficient funds), the saga terminates immediately.
2. Deposit: Adds funds to the destination account. If this step fails 
   (e.g., account limit exceeded), Kapbit automatically triggers the undo 
   Withdraw action (compensation) to refund the money to the source account.

## Idempotency

All operations in this example are designed to be idempotent to prevent 
duplicate transactions:

- Kapbit ensures that each workflow instance is executed exactly once based on 
  its unique ID.
- The Withdrawal and Deposit services use `idempo-go` to ensure that retried 
  commands (likely in high-load or unstable networks) do not result in 
  double-deductions or duplicate deposits.

## Circuit Breakers

The system employs `circbrk-go` to prevent cascading failures:

- The Transfer Service wraps calls to the Withdrawal and Deposit services with 
  circuit breakers. If a downstream service becomes unavailable, the circuit 
  opens to provide fast failure and prevent resource exhaustion.
- Kapbit has built-in support for circuit breaker when interacting with event 
  storage.

## Technologies Used

- **[kapbit-go](https://github.com/kapbit/kapbit-go)**: Saga orchestration and 
  workflow management.
- **[cmd-stream-go](https://github.com/cmd-stream/cmd-stream-go)**: High-performance
  client-server communication.
- **[idempo-go](https://github.com/ymz-ncnk/idempo-go)**: Idempotency management.
- **[circbrk-go](https://github.com/ymz-ncnk/circbrk-go)**: Circuit breaker 
  implementation.
- **[go-memdb](https://github.com/hashicorp/go-memdb)**: In-memory storage for 
  services and Kapbit events.

## Simulated Scenarios

The `main.go` file simulates the following scenarios:

1. Success: A $100 transfer completes normally.
2. Compensation: A $1001 transfer fails at the Deposit step (due to a 
   $1000 limit), triggering a refund to the source account.
3. Failure: A $2000 transfer fails immediately due to insufficient funds in 
   the source account.

## Running

To run the example:

```bash
go run .
```
