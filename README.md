# Kapbit Examples

This repository contains a collection of examples using the [Kapbit](https://github.com/kapbit) 
workflow engine in Go. They demonstrate various patterns, from simple 
in-memory workflows to complex distributed Saga patterns.

## 1. [Simple](./simple)

A minimal example of Kapbit in action. It demonstrates:
- Basic workflow definition and execution.
- Using an **In-Memory** repository for quick testing.

## 2. [Saga (Microservices)](./saga)

A comprehensive implementation of the **Saga Pattern** in a microservices 
architecture. The system ensures consistency through end-to-end **idempotency** 
and protects against cascading failures by wrapping distributed calls with 
**circuit breakers**.

## 3. [Kafka](./kafka)
Illustrates how to use Kapbit with **Kafka** as the underlying storage with
several partitions.

## Prerequisites

- [Go](https://go.dev/doc/install) 1.22 or later.
- (Optional) [Kafka](https://kafka.apache.org/quickstart) for the Kafka example.

## Running the Examples

Each example is a standalone application.

```bash
# Run the simple example
go run ./simple

# Run the saga example
go run ./saga

# Run the kafka example
docker-compose -f kafka/docker-compose.yaml up -d
go run ./kafka
docker-compose -f kafka/docker-compose.yaml down
```
