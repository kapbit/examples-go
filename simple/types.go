package main

// Str represents a workflow input.
type Str string

// Num represents an outcome of a step.
type Num int

func (n Num) Failure() bool {
	return n < 0
}

// Float represents a workflow result.
type Float float32
