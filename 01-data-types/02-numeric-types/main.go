package main

import (
	"fmt"
	"math"
)

// ============================================================================
// TOPIC 02: NUMERIC TYPES
// `go run ./02-numeric-types` (from 01-data-types)
// ============================================================================
func main() {
	Integers()
	Floats()
	ExtraLiteralsAndComplex() // Rarely used — comment out anytime during training
}

// 1. INTEGERS (Core daily usage & pitfalls)
func Integers() {
	fmt.Println("=== 1. INTEGERS (Core Usage & Pitfalls) ===")

	// [Rule of thumb]:
	// - Default to `int` for counters, loops, quantities.
	// - Use `int64` for large DB IDs, Unix timestamps (ms), and money (cents/VND).
	// - Use `byte` (alias of `uint8`) for raw binary, files, JSON/HTTP payloads.
	count := 10
	var balanceVND int64 = 15_000_000 // `_` improves readability without changing value
	var b byte = 255
	var u8 uint8 = 255
	fmt.Printf("  Type choices     : count=%d (%T) | balance=%d (%T) | byte==uint8? %v\n",
		count, count, balanceVND, balanceVND, b == u8)

	// [Pitfall 1 - Integer division]: `int / int` truncates decimals (`3 / 4 == 0`) -> Cast to `float64` first!
	done, total := 3, 4
	fmt.Printf("  Int division     : (3/4)*100 = %d%% (WRONG) | float64(3)/4*100 = %.1f%% (RIGHT)\n",
		(done/total)*100, float64(done)/float64(total)*100)

	// [Pitfall 2 - uint underflow]: `0 - 1` on unsigned int wraps around to MAX value silently!
	var stock uint8 = 0
	fmt.Printf("  uint underflow   : uint8(0) - 1 = %d (Avoid `uint` for business quantities!)\n", stock-1)
}

// 2. FLOATS (Precision & IEEE-754 special values)
func Floats() {
	fmt.Println("\n=== 2. FLOATS (Default to float64) ===")

	// [Pitfall 3 - Float precision]: `0.1 + 0.2 != 0.3` at runtime -> Never use `==` directly or store money in float!
	x, y := 0.1, 0.2
	sum := x + y
	isEqual := math.Abs(sum-0.3) < 1e-9
	fmt.Printf("  Float `==` trap  : 0.1+0.2 = %.17f | (== 0.3)? %v | epsilon check? %v\n",
		sum, sum == 0.3, isEqual)

	// [Pitfall 4 - Divide float by 0.0]: Does NOT panic like `int`; produces `+Inf` / `NaN` (`NaN == NaN` is always false!).
	zero := 0.0
	inf, nan := 1.0/zero, zero/zero
	fmt.Printf("  Float div by 0.0 : 1/0 = %v (IsInf=%v) | 0/0 = %v (NaN==NaN? %v, IsNaN=%v)\n",
		inf, math.IsInf(inf, 1), nan, nan == nan, math.IsNaN(nan))
}

// 3. EXTRA (Rarely used in backend/CRUD — quick reference only)
func ExtraLiteralsAndComplex() {
	fmt.Println("\n=== 3. EXTRA (Base Literals & Complex Numbers) ===")

	// Base literals (`0o644` / `0o755` are common in Linux file permissions) & `complex128`
	bin, oct, hex := 0b1010, 0o755, 0xFF
	c := 3 + 4i
	fmt.Printf("  Base literals    : 0b1010=%d | 0o755=%d | 0xFF=%d\n", bin, oct, hex)
	fmt.Printf("  Complex number   : c=%v (%T) -> real=%.1f, imag=%.1f\n", c, c, real(c), imag(c))
}
