package main

import (
	"errors"
	"fmt"
)

// ============================================================================
// TOPIC 07: FUNCTIONS (7 Core Concepts in Go)
// `go run ./07-functions` (from 02-composite-types)
// ============================================================================

func main() {
	fmt.Println("============================================================")
	fmt.Println("07. FUNCTIONS (7 Core Concepts in Go)")
	fmt.Println("============================================================")

	// 1. Functions Basics & First-Class Citizens (Passing functions as callbacks)
	fmt.Println("\n  --- 1. Functions Basics & Higher-Order Functions ---")
	sumResult := applyOperation(10, 5, add)
	fmt.Printf("  applyOperation(10, 5, add) = %d\n", sumResult)

	// 2. Multiple Return Values (Idiomatic `(result, error)` pattern)
	fmt.Println("\n  --- 2. Multiple Return Values ---")
	if res, err := safeDivide(10, 2); err == nil {
		fmt.Printf("  safeDivide(10, 2) = %.1f (err=nil)\n", res)
	}
	if _, err := safeDivide(10, 0); err != nil { // `_` discards unused return values
		fmt.Printf("  safeDivide(10, 0) -> Caught error: %v\n", err)
	}

	// 3. Named Return Values & `defer`
	// [Note on `defer`]: Runs synchronously on the SAME goroutine right before the function exits
	// (after `return` evaluates). Multiple `defer` calls execute in LIFO (last-in, first-out) order.
	fmt.Println("\n  --- 3. Named Return Values (Combined with `defer`) ---")
	area, perim := rectangleStats(4, 5)
	fmt.Printf("  rectangleStats(4, 5) -> Area=%d, Perimeter=%d\n", area, perim)
	if _, err := parseConfigWithDefer(""); err != nil {
		fmt.Printf("  Named return `err` wrapped by `defer`: %v\n", err)
	}

	// 4. Variadic Functions (`...int`)
	fmt.Println("\n  --- 4. Variadic Functions (`nums ...int`) ---")
	fmt.Printf("  totalSum() with 0 args     = %d\n", totalSum())
	fmt.Printf("  totalSum(1, 2, 3, 4)       = %d\n", totalSum(1, 2, 3, 4))
	existingSlice := []int{10, 20, 30}
	fmt.Printf("  totalSum(existingSlice...) = %d (unpacked slice with `...`)\n", totalSum(existingSlice...))

	// 5. Anonymous Functions & IIFE
	fmt.Println("\n  --- 5. Anonymous Functions ---")
	multiply := func(x, y int) int {
		return x * y
	}
	fmt.Printf("  Assigned to variable: multiply(6, 7) = %d\n", multiply(6, 7))

	// IIFE (Immediately Invoked Function Expression)
	func(topic string) {
		fmt.Printf("  IIFE executed immediately for: %s\n", topic)
	}("Golang Functions")

	// 6. Closures (Captures & retains outer variables even after outer function returns)
	fmt.Println("\n  --- 6. Closures (Isolated Stateful Counters) ---")
	counterA := newCounter(100)
	counterB := newCounter(0)
	fmt.Printf("  counterA: #1=%d, #2=%d | counterB: #1=%d\n",
		counterA(), counterA(), counterB())

	// 7. Call by Value (EVERY argument in Go is passed as a VALUE COPY!)
	fmt.Println("\n  --- 7. Call by Value ---")
	originalPrice := 500
	tryDiscountByValue(originalPrice)
	fmt.Printf("  originalPrice after tryDiscountByValue(500) = %d (UNCHANGED!)\n\n",
		originalPrice)
}

// 1. Consecutive parameters of the same type share one type declaration `(a, b int)`
func add(a, b int) int {
	return a + b
}

func applyOperation(a, b int, op func(int, int) int) int {
	return op(a, b)
}

// 2. Returning `(float64, error)`
func safeDivide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a / b, nil
}

// 3a. Named Return Values: Auto-initialized to zero values.
// [Best Practice]: Only use naked `return` in tiny functions; in longer functions, return explicitly!
func rectangleStats(width, height int) (area int, perimeter int) {
	area = width * height
	perimeter = 2 * (width + height)
	return
}

// 3b. Best real-world use of Named Return: Allows `defer` to inspect & wrap `err` before exiting!
func parseConfigWithDefer(path string) (cfg string, err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("parseConfigWithDefer failed: %w", err)
		}
	}()

	if path == "" {
		return "", errors.New("empty file path")
	}
	return "loaded", nil
}

// 4. Variadic parameter `...int` must be the LAST parameter; inside, `nums` is a `[]int` slice.
func totalSum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// 6. Closure: `current` escapes to the Heap and persists across calls to the returned function.
func newCounter(start int) func() int {
	current := start
	return func() int {
		current++
		return current
	}
}

// 7. Call by Value: `price` is a local copy
func tryDiscountByValue(price int) {
	price = price - 100
	_ = price
}

// Mini Training Exercise:
// Write a closure `NewRateLimiter(maxCalls int) func() bool` returning `true` for the first
// `maxCalls` invocations and `false` thereafter.
