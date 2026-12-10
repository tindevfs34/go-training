package main

import (
	"fmt"
	"slices"
	"strconv"
)

// ============================================================================
// TOPIC 06: CONDITIONALS & LOOPS
// Run standalone: `go run ./06-conditionals-and-loops` (from 02-composite-types)
// ============================================================================

func main() {
	fmt.Println("============================================================")
	fmt.Println("06. CONDITIONALS & LOOPS")
	fmt.Println("============================================================")

	Conditionals()
	ForAndForRange()
	IteratingMapsAndStrings()
	BreakContinueAndGoto()
}

// 1. Conditionals (`if`, `if-else`, `switch`)
func Conditionals() {
	fmt.Println("\n  --- 1. Conditionals (`if`, `if-else`, `switch`) ---")

	// `if` with short init statement: `num` and `err` stay scoped inside the `if-else` block
	if num, err := strconv.Atoi("42"); err != nil {
		fmt.Println("  Parse error:", err)
	} else if num%2 == 0 {
		fmt.Printf("  [if-else] %d is even\n", num)
	} else {
		fmt.Printf("  [if-else] %d is odd\n", num)
	}

	// [Go `switch` rules]: Auto-breaks after each `case` (no accidental fallthrough) & supports multi-value cases
	day := "SAT"
	switch day {
	case "MON", "TUE", "WED", "THU", "FRI":
		fmt.Println("  [switch] Weekday")
	case "SAT", "SUN":
		fmt.Println("  [switch] Weekend! (Auto-breaks without writing `break`)")
	default:
		fmt.Println("  [switch] Invalid day")
	}

	// Tagless `switch`: Cleaner replacement for long `if - else if` chains
	score := 86
	switch {
	case score >= 90:
		fmt.Println("  [Tagless switch] Grade: Excellent")
	case score >= 80:
		fmt.Println("  [Tagless switch] Grade: Good")
	default:
		fmt.Println("  [Tagless switch] Grade: Average")
	}
}

// 2. `for loop` & `for range` (`for` is Go's ONLY loop keyword — no `while`!)
type Product struct {
	Name  string
	Price int
}

func ForAndForRange() {
	fmt.Println("\n  --- 2. `for loop` & `for range` Value-Copy Trap ---")

	// Loop forms: `for i := 0; i < n; i++` | `for cond` (while) | `for {}` | `for i := range 4` (Go 1.22+)
	fmt.Print("  [for i := range 4]: ")
	for i := range 4 {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// [Trap - Value Copy]: In `for _, item := range products`, `item` is a COPY of the element!
	products := []Product{
		{Name: "Keyboard", Price: 1000},
		{Name: "Mouse", Price: 500},
	}

	for _, item := range products {
		item.Price += 200 // WRONG: Mutates only the local copy `item`, NOT the slice!
		_ = item
	}
	fmt.Printf("  [WRONG - Mutate copy `item`]   products unchanged: %+v\n", products)

	// [Right]: Mutate elements directly by index `products[i]`
	for i := range products {
		products[i].Price += 200
	}
	fmt.Printf("  [RIGHT - Mutate `products[i]`] products updated  : %+v\n", products)
}

// 3. Iterating Maps & Iterating Strings
func IteratingMapsAndStrings() {
	fmt.Println("\n  --- 3. Iterating Maps (Randomized) & Strings (UTF-8 Runes) ---")

	// [Rule]: Go intentionally randomizes map iteration order -> Sort keys first for deterministic output!
	envPorts := map[string]int{"prod": 80, "dev": 8080, "staging": 8000}

	keys := make([]string, 0, len(envPorts))
	for k := range envPorts {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	fmt.Print("  [Sorted Map Iteration]: ")
	for _, k := range keys {
		fmt.Printf("%s=%d ", k, envPorts[k])
	}
	fmt.Println()

	// [String Iteration]: `for i` reads raw bytes; `for idx, r := range word` decodes full UTF-8 runes!
	word := "Gõ Go"
	fmt.Printf("  [String for-range %q]: ", word)
	for byteIdx, r := range word {
		fmt.Printf("(byte %d -> '%c') ", byteIdx, r) // 'õ' takes 2 UTF-8 bytes, so index jumps from 1 to 3
	}
	fmt.Println()
}

// 4. `break`, `continue` (with Labels) & `goto (discouraged)`
func BreakContinueAndGoto() {
	fmt.Println("\n  --- 4. `break`, `continue` (Labeled) & `goto (discouraged)` ---")

	// Labeled `break`: Cleanly exits multiple nested loops at once (plain `break` exits only the innermost loop)
	grid := [2][3]int{
		{1, 2, 3},
		{4, 99, 6},
	}

SearchLoop:
	for r := 0; r < len(grid); r++ {
		for c := 0; c < len(grid[r]); c++ {
			if grid[r][c] == 2 {
				continue
			}
			if grid[r][c] == 99 {
				fmt.Printf("  [Labeled break] Found target 99 at row=%d, col=%d -> Exited both loops!\n", r, c)
				break SearchLoop
			}
		}
	}

	// `goto` (DISCOURAGED): Jumps to a label in the same function (cannot jump over variable declarations).
	// In real Go code, always prefer early `return`, `defer` cleanup, or labeled `break` instead of `goto`!
	step := 1
	if step == 1 {
		goto SkipLegacyStep
	}
	fmt.Println("  Skipped by goto")

SkipLegacyStep:
	fmt.Println("  [goto - Discouraged] Jumped to SkipLegacyStep (Prefer early return / defer / labeled break!)")
	fmt.Println()
}

// Mini Training Exercise:
// Implement FizzBuzz from 1 to 20 using a Tagless `switch` inside `for i := range 20`.
