package main

import (
	"fmt"
	"unicode/utf8"
)

// ============================================================================
// TOPIC 04: RUNES (Unicode Code Points)
// Run standalone: `go run ./04-runes` (from 01-data-types)
// ============================================================================

func main() {
	fmt.Println("============================================================")
	fmt.Println("04. RUNES (Unicode Code Points)")
	fmt.Println("============================================================")

	// 1. What is a `rune`?
	// - `rune` is an alias for `int32`, representing 1 Unicode Code Point (written in single quotes `'...'`).
	// - Go strings are UTF-8 encoded (1 to 4 bytes per character: ASCII = 1B, accented = 2-3B, Emoji = 4B).
	var r1 rune = 'A'
	r2 := 'ệ' // Single quotes default to `rune` (int32)
	r3 := '🚀'

	fmt.Printf("  'A'  -> Type: %T | Code: %-6d | Unicode: %U | UTF-8 bytes: %d\n", r1, r1, r1, utf8.RuneLen(r1))
	fmt.Printf("  'ệ'  -> Type: %T | Code: %-6d | Unicode: %U | UTF-8 bytes: %d\n", r2, r2, r2, utf8.RuneLen(r2))
	fmt.Printf("  '🚀' -> Type: %T | Code: %-6d | Unicode: %U | UTF-8 bytes: %d\n", r3, r3, r3, utf8.RuneLen(r3))

	// 2. [Pitfall - len()]: `len(str)` counts BYTES, NOT characters!
	greeting := "Chào 🚀" // 6 characters, 10 UTF-8 bytes
	fmt.Printf("\n  String: %q\n", greeting)
	fmt.Printf("  [len() trap] len(greeting)                    = %d bytes (NOT 6 chars!)\n", len(greeting))
	fmt.Printf("  [Right way]  utf8.RuneCountInString(greeting) = %d runes (characters)\n", utf8.RuneCountInString(greeting))

	// 3. [Iterating UTF-8]: `s[i]` reads raw bytes (corrupts multi-byte chars); `for range` decodes full `rune`s!
	fmt.Print("  [for-range runes]: ")
	for byteIdx, r := range greeting {
		fmt.Printf("[%d:%c] ", byteIdx, r) // Notice byteIdx jumps (0, 1, 2, 4, 5, 6) based on UTF-8 byte width
	}
	fmt.Println()

	// 4. [Safe Substring]: Convert to `[]rune` before slicing multi-byte Unicode text!
	runes := []rune(greeting)
	firstFourChars := string(runes[:4]) // Safely extracts the first 4 characters: "Chào"
	fmt.Printf("  [Safe UTF-8 slice] First 4 chars via []rune: %q\n\n", firstFourChars)
}
