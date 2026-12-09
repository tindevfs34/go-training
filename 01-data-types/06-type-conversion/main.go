package main

import (
	"fmt"
	"strconv"
)

// ============================================================================
// TOPIC 06: TYPE CONVERSION (Explicit Type Casting)
// Run standalone: `go run ./06-type-conversion` (from 01-data-types)
// ============================================================================

func main() {
	fmt.Println("============================================================")
	fmt.Println("06. TYPE CONVERSION (Explicit Type Casting)")
	fmt.Println("============================================================")

	// [Golden Rule]: Go has NO implicit type conversion (even between `int` and `int64` or `float64`).
	// You must always convert explicitly using `TargetType(value)`.

	// 1. Numeric Conversions & Data Loss Pitfalls
	var i int = 42
	var f float64 = float64(i) + 0.99
	var backToInt int = int(f) // Truncates decimal part (42.99 -> 42, does NOT round!)

	var largeNum int64 = 300           // Binary: 00000001_00101100
	var truncatedInt8 = int8(largeNum) // Keeps only the lowest 8 bits (00101100) -> wraps to 44!

	fmt.Println("  --- 1. Numeric Conversions ---")
	fmt.Printf("  int(%d) -> float64(%.2f) -> int(%d) (Truncated, NOT rounded!)\n", i, f, backToInt)
	fmt.Printf("  [Overflow trap] int64(%d) -> int8 = %d (Silent bit truncation!)\n", largeNum, truncatedInt8)

	// 2. Number <-> String: Always use `strconv` (NEVER use `string(int)`!)
	// `string(rune(65))` looks up Unicode code point 65 ("A"), NOT "65"!
	asciiChar := string(rune(65))
	numToStr := strconv.Itoa(65)                          // int -> string ("65")
	parsedInt, err1 := strconv.Atoi("2026")               // string -> int (2026)
	parsedFloat, err2 := strconv.ParseFloat("3.1415", 64) // string -> float64

	fmt.Println("\n  --- 2. Number <-> String (`strconv`) ---")
	fmt.Printf("  [Unicode trap] string(rune(65)) = %q (ASCII char, NOT \"65\"!)\n", asciiChar)
	fmt.Printf("  [Right way]    Itoa(65) = %q | Atoi(\"2026\") = %d (err=%v) | ParseFloat = %.4f (err=%v)\n",
		numToStr, parsedInt, err1, parsedFloat, err2)

	// 3. String <-> `[]byte` (I/O, JSON, HTTP) & `[]rune` (modifying Unicode characters)
	original := "Go dễ học"
	asBytes := []byte(original) // Copies raw UTF-8 bytes
	asRunes := []rune(original) // Copies Unicode code points (mutable!)
	asRunes[0] = 'g'
	modified := string(asRunes)

	fmt.Println("\n  --- 3. String <-> []byte & []rune ---")
	fmt.Printf("  Original: %q -> len([]byte)=%d, len([]rune)=%d | Modified via []rune: %q\n\n",
		original, len(asBytes), len(asRunes), modified)
}
