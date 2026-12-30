package main

import (
	"strconv"
	"testing"
)

func TestFibonacciImplementations(t *testing.T) {
	tests := []struct {
		name string
		fib  func(int) int
	}{
		{name: "recursive", fib: fib},
		{name: "memoized", fib: fibMemo},
		{name: "tabulation", fib: fibTabulation},
		{name: "space optimized", fib: fibSpaceOpt},
		{name: "fast doubling", fib: fibFast},
	}

	inputs := []struct {
		n        int
		expected int
	}{
		{n: 0, expected: 0},
		{n: 1, expected: 1},
		{n: 2, expected: 1},
		{n: 10, expected: 55},
		{n: 20, expected: 6765},
	}

	for _, implementation := range tests {
		t.Run(implementation.name, func(t *testing.T) {
			for _, input := range inputs {
				t.Run(strconv.Itoa(input.n), func(t *testing.T) {
					if got := implementation.fib(input.n); got != input.expected {
						t.Errorf("fib(%d) = %d, want %d", input.n, got, input.expected)
					}
				})
			}
		})
	}
}

func TestFibFastLargestRepresentable(t *testing.T) {
	n := 46
	expected := int64(1836311903)
	if strconv.IntSize == 64 {
		n = 92
		expected = 7540113804746346429
	}

	if got := fibFast(n); int64(got) != expected {
		t.Errorf("fibFast(%d) = %d, want %d", n, got, expected)
	}
}

func TestFibMemoHelper(t *testing.T) {
	lookup := make([]int, 11)

	if got := fibMemoHelper(10, lookup); got != 55 {
		t.Fatalf("fibMemoHelper(10) = %d, want 55", got)
	}
	if got := lookup[10]; got != 55 {
		t.Errorf("lookup[10] = %d, want cached value 55", got)
	}
}
