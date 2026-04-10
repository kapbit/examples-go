package main

// Str is a simple string step outcome.
type Str string

func (s Str) Failure() bool {
	return false
}
