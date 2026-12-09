package main

import "fmt"

// ============================================================================
// TOPIC 03: BOOLEAN (Logic Type: True / False)
// Run standalone: `go run ./03-booleans` (from 01-data-types)
// ============================================================================

func main() {
	fmt.Println("============================================================")
	fmt.Println("03. BOOLEAN")
	fmt.Println("============================================================")

	var defaultBool bool
	isAdmin := true
	hasToken := false

	fmt.Printf("  Zero value=%v | AND (&&)=%v | OR (||)=%v | NOT (!)=%v\n",
		defaultBool, isAdmin && hasToken, isAdmin || hasToken, !hasToken)

	// Short-circuit evaluation:
	// - `A && B`: If `A` is `false`, Go stops immediately and NEVER evaluates `B`.
	// - `A || B`: If `A` is `true`, Go stops immediately and NEVER evaluates `B`.
	// Real-world usage: Guard against nil pointer dereference (`if user != nil && user.Active`)
	expensiveCheck := func() bool {
		fmt.Println("  [This will NEVER be printed due to short-circuiting!]")
		return true
	}
	if false && expensiveCheck() {
		fmt.Println("  Unreachable branch")
	}
	fmt.Println("  [Short-circuit] `false && expensiveCheck()` skipped calling expensiveCheck()")

	// KEY DIFFERENCE FROM JS / PYTHON / C:
	// Go has NO "Truthy / Falsy" concept! You cannot pass `0`, `1`, `""`, or pointers into `if`,
	// nor can you convert numbers with `bool(1)`!
	// ERROR
	// count := 1
	// if count { ... }      // compile error: non-bool count (variable of type int) used as if condition
	// b := bool(1)          // compile error: cannot convert 1 (untyped int constant) to type bool
	count := 1
	isPositive := count > 0 // PASSED
	fmt.Printf("  [No Truthy/Falsy] Must compare explicitly `count > 0`: %v\n\n", isPositive)
}
