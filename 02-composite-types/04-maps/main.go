package main

import (
	"fmt"
	"maps"
)

// ============================================================================
// TOPIC 04: MAPS (Hash Tables with Average O(1) Lookup)
// `go run ./04-maps` (from 02-composite-types)
// ============================================================================

type Account struct {
	Owner   string
	Balance int
}

func main() {
	fmt.Println("============================================================")
	fmt.Println("04. MAPS (make, Comma-ok Idiom, CRUD & Pitfalls)")
	fmt.Println("============================================================")

	// 1. Initialization & Key Constraints
	// [Rule]: Map keys MUST be comparable with `==` (int, string, pointer, array, comparable struct).
	// Slices, maps, and funcs CANNOT be map keys (`compile error: invalid map key type`).
	fmt.Println("\n  --- 1. Initializing Maps (Literal vs make) ---")

	scores := map[string]int{
		"An":   95,
		"Binh": 80,
		"Chi":  0, // Present in map with a score of 0
	}

	// Pass an initial capacity hint `make(map[K]V, N)` when size is known to avoid repeated rehashing
	userRoles := make(map[int]string, 10)
	userRoles[101] = "ADMIN"

	fmt.Printf("  scores=%v | userRoles=%v\n", scores, userRoles)

	// 2. [Trap - Zero Value vs Missing Key]: Always use the "Comma-ok" idiom (`val, ok := m[key]`)
	fmt.Println("\n  --- 2. Comma-ok Idiom (`val, ok := m[key]`) ---")
	chiScore, chiExists := scores["Chi"]
	dungScore, dungExists := scores["Dung"]
	fmt.Printf("  Lookup \"Chi\" : score=%d, exists=%v (Key exists with value 0)\n", chiScore, chiExists)
	fmt.Printf("  Lookup \"Dung\": score=%d, exists=%v (Missing key returns zero value 0)\n", dungScore, dungExists)

	if score, ok := scores["An"]; ok {
		fmt.Printf("  [Idiomatic if] Found An's score: %d\n", score)
	}

	// 3. Deleting Entries with `delete()` & `clear()` (Go 1.21+)
	fmt.Println("\n  --- 3. Deleting with `delete()` & `clear()` ---")
	delete(scores, "Binh")
	delete(scores, "NonExistent")      // No-op: safe on missing keys and even on `nil` maps
	clonedScores := maps.Clone(scores) // Shallow copy via standard `maps` package
	clear(clonedScores)                // Removes all entries while keeping allocated buckets (len=0)
	fmt.Printf("  After delete(\"Binh\"): %v | After clear(clonedScores): %v (len=%d)\n",
		scores, clonedScores, len(clonedScores))

	// 4. [Trap - Mutating Structs in a Map]: Map elements are NOT addressable (buckets move on rehash),
	// so `accounts["acc_1"].Balance += 50` fails to compile!
	fmt.Println("\n  --- 4. Updating Struct Values Inside a Map ---")
	accounts := map[string]Account{
		"acc_1": {Owner: "Tin", Balance: 100},
	}

	// COMPILE ERROR:
	// accounts["acc_1"].Balance += 50 // cannot assign to struct field accounts["acc_1"].Balance in map

	// [Fix 1]: Read copy -> modify -> reassign back to map
	acc := accounts["acc_1"]
	acc.Balance += 50
	accounts["acc_1"] = acc

	// [Fix 2]: Store struct pointers `map[string]*Account` for direct in-place mutation
	ptrAccounts := map[string]*Account{
		"acc_2": {Owner: "Lan", Balance: 200},
	}
	ptrAccounts["acc_2"].Balance += 50

	fmt.Printf("  Fix 1 (map[string]Account) : %+v\n", accounts["acc_1"])
	fmt.Printf("  Fix 2 (map[string]*Account): %+v\n", *ptrAccounts["acc_2"])

	// 5. Zero-Byte Set Pattern: `map[T]struct{}` (`struct{}` costs 0 bytes vs 1 byte for `bool`)
	visited := map[string]struct{}{
		"192.168.1.1": {},
	}
	if _, seen := visited["192.168.1.1"]; seen {
		fmt.Println("\n  --- 5. Memory-Optimal Set with `map[string]struct{}` ---")
		fmt.Println("  IP 192.168.1.1 visited! (`struct{}` value uses 0 bytes)")
	}

	// [Concurrency Warning]: Built-in maps are NOT goroutine-safe! Concurrent read+write triggers an
	// unrecoverable `fatal error: concurrent map read and map write` -> Guard with `sync.RWMutex`.
	fmt.Println()
}

// Mini Training Exercise:
// Write `WordCount(text string) map[string]int` to count the frequency of each word in a sentence.
