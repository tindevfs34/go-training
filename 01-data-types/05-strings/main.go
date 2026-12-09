package main

import "fmt"

// ============================================================================
// TOPIC 05: STRINGS (Interpreted vs Raw String Literals)
// `go run ./05-strings` (from 01-data-types)
// ============================================================================

func main() {
	fmt.Println("============================================================")
	fmt.Println("05. STRINGS (Interpreted vs Raw String Literals)")
	fmt.Println("============================================================")

	// [Core Rule]: Go strings are IMMUTABLE (read-only byte slices).
	// ERROR:
	// s := "hello"
	// s[0] = 'H' // compile error: cannot assign to s[0]

	// 1. INTERPRETED STRING LITERALS ("..."):
	// - Processes escape sequences (`\n`, `\t`, `\"`, `\\`), single-line only.
	interpretedPath := "C:\\Roadmap\\golang-training\n\t-> Processed \\n (newline) and \\t (tab)"
	fmt.Println("  --- 1. Interpreted String Literal (\"...\") ---")
	fmt.Println(" ", interpretedPath)

	// 2. RAW STRING LITERALS (`...`):
	// - Keeps text 100% as-is (NO escape sequences) and supports multi-line strings.
	// - Best for: Regex, multi-line SQL/JSON templates, and Windows file paths.
	rawWindowsPath := `C:\Roadmap\golang-training\01-data-types (No double \\ needed)`
	rawRegex := `^\d{4}-\d{2}-\d{2}$` // Much cleaner than "^\\d{4}-\\d{2}-\\d{2}$"
	rawQuery := `SELECT id, full_name
  FROM users
  WHERE is_active = true;`

	fmt.Println("\n  --- 2. Raw String Literal (`...`) ---")
	fmt.Println("  Windows Path :", rawWindowsPath)
	fmt.Println("  Regex Pattern:", rawRegex)
	fmt.Printf("  Multi-line SQL:\n  %s\n\n", rawQuery)
}
