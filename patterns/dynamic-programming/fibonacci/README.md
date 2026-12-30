# Fibonacci — Dynamic Programming

Four approaches, in progression: naive recursion → memoization (top-down) →
tabulation (bottom-up) → space-optimized. Plus fast doubling as an
optimization study.

| Approach | Time | Space |
|---|---|---|
| Naive recursion | O(2^n) | O(n) stack |
| Memoization | O(n) | O(n) |
| Tabulation | O(n) | O(n) |
| Space-optimized | O(n) | O(1) |
| Fast doubling | O(log n) | O(log n) stack |

## Mistakes I made

### int overflow
All versions overflow at n = 93 on a 64-bit `int` (fib(92) is the last value
that fits). `fib(100)` silently wraps to a wrong answer. Fix: use
`math/big.Int`, or document the precondition `n <= 92`.

### Memo sentinel bug
Using `lookup[n] == 0` as "not computed yet" breaks when the correct answer
is 0. Initialize with -1, or track visited separately.

### Negative input
`fibMemo(-5)` panics on `make([]int, -4)`. Guard `n < 0` at the top, or
state the precondition in a comment. Silence isn't a good approach.

### Small Go idiom points
- `make([]int, n+1, n+1)` — the capacity argument is redundant when it
  equals the length; just `make([]int, n+1)`.
- `fib1, fib2` naming is confusing (fib1 was the newer value).
  `prev, curr` reads better:

```go
prev, curr := 0, 1
for i := 2; i <= n; i++ {
    prev, curr = curr, prev+curr
}
return curr
```