# Kafka Persistence Example 

Demonstrates using Kafka as a resilient storage backend for Kapbit.

## Fault Tolerance & Anti-Zombie Fencing

Kapbit uses its Node ID as a Kafka Transactional ID to provide two 
out-of-the-box guarantees:

- Exactly-Once Semantics: Atomic commits ensure no data loss or duplication 
  during crashes.
- Zombie Fencing: Ensures only the latest instance of a node can commit data, 
  automatically fencing out any "zombie" nodes.

This architecture makes Kapbit resilient in cloud-native environments like 
**Kubernetes**, where pod restarts and migrations are common and must be handled 
safely.

## Prerequisites

- Go 1.24+
- Docker and Docker Compose

## Setup

Start the local Kafka cluster:

```bash
docker-compose up -d
```

This launches a single-node Kafka broker and an initialization container that 
pre-creates the required topics:

- `kapbit.default-bundle.events`: The append-only event log for all workflows.
- `kapbit.default-bundle.checkpoints`: Stores checkpoints.

## Running

```bash
docker-compose up -d
go run .
docker-compose down
```

## Recovery Demo

This example proves that `Kapbit` can resume uncompleted workflows exactly where 
they left off, even if the process is killed mid-execution.

1. Wait for Step 1: Run the app and watch for:
   `---> Step 1 Done (...), you have 5s to Ctrl+c`
2. Interrupt: Press `Ctrl+C` immediately to kill the process before Step 2 
   finishes.
3. Recover: Run `go run .` again.
4. Observe: `Kapbit` restores the state from Kafka. Step 1 is skipped 
   (already persisted), and the workflow resumes directly at Step 2.
