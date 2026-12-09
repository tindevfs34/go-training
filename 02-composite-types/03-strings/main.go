package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// ============================================================================
// TOPIC 03: STRINGS (Immutable Byte Slices, Slicing & strings.Builder)
// Run standalone: `go run ./03-strings` (from 02-composite-types)
// ============================================================================

func main() {
	fmt.Println("============================================================")
	fmt.Println("03. STRINGS (Immutable Byte Slice, Slicing & strings.Builder)")
	fmt.Println("============================================================")

	// [String Header - 16 bytes]: `(ptr *byte, len int)` — acts like an IMMUTABLE `[]byte`.
	// Passing or slicing a string copies only this 16-byte header (fast, zero content allocation),
	// and direct mutation like `s[0] = 'A'` is forbidden at compile time.

	// 1. Slicing Strings (`s[low:high]`): Slices by BYTE index, NOT character index!
	fmt.Println("\n  --- 1. String Slicing & UTF-8 Byte Trap ---")
	ascii := "Hello, Golang!"
	subAscii := ascii[7:13] // Shares underlying memory -> "Golang"
	fmt.Printf("  ASCII Slicing : %q -> ascii[7:13] = %q\n", ascii, subAscii)

	viet := "Lập trình Go"
	// [Trap]: 'ậ' takes 3 UTF-8 bytes; `viet[0:3]` cuts right through 'ậ' and produces invalid UTF-8!
	brokenSlice := viet[0:3]
	safeSlice := string([]rune(viet)[0:3]) // Safely extracts 3 Unicode characters: "Lập"
	fmt.Printf("  UTF-8 Slicing : byte slice viet[0:3]=%q (valid UTF-8? %v) | via []rune=%q\n",
		brokenSlice, utf8.ValidString(brokenSlice), safeSlice)

	// 2. Common `strings` Standard Library Helpers
	fmt.Println("\n  --- 2. Essential `strings` Package Helpers ---")
	rawInput := "   Go, Gin, GORM, sqlc   "
	cleaned := strings.TrimSpace(rawInput)
	parts := strings.Split(cleaned, ", ")
	joined := strings.Join(parts, " | ")

	fmt.Printf("  TrimSpace      : %q\n", cleaned)
	fmt.Printf("  Split & Join   : %v -> %q\n", parts, joined)
	fmt.Printf("  Contains(\"Gin\"): %v | HasPrefix(\"Go\"): %v | EqualFold(\"go\", \"GO\"): %v\n",
		strings.Contains(cleaned, "Gin"),
		strings.HasPrefix(cleaned, "Go"),
		strings.EqualFold("go", "GO"), // Faster case-insensitive check than ToLower() == ToLower()
	)
	fmt.Printf("  ReplaceAll     : %q\n", strings.ReplaceAll(cleaned, "GORM", "pgx"))

	// 3. High-Performance Concatenation: `+` vs `strings.Builder`
	// [Rule]: Because strings are immutable, `s += word` inside a loop reallocates on every step (O(N^2)).
	// Always use `strings.Builder` in loops to write into an internal buffer in O(N) time!
	fmt.Println("\n  --- 3. Efficient Concatenation with `strings.Builder` ---")
	keywords := []string{"SELECT", "id, email", "FROM", "users", "WHERE", "status = 'ACTIVE'"}

	var builder strings.Builder
	builder.Grow(64) // Optional: pre-allocate estimated byte capacity
	for i, word := range keywords {
		if i > 0 {
			builder.WriteByte(' ')
		}
		builder.WriteString(word)
	}
	query := builder.String() // Zero-copy conversion to `string`
	fmt.Printf("  Built string   : %q (len=%d bytes)\n\n", query, len(query))
}

// Mini Training Exercise:
// Write `ReverseUTF8(s string) string` to properly reverse `"Xin chào 🚀"` into `"🚀 oàhc niX"`.
