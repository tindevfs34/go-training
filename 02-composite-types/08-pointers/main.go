package main

import "fmt"

// ============================================================================
// TOPIC 08: POINTERS (Basics, With Structs, With Maps & Slices)
// `go run ./08-pointers` (from 02-composite-types)
// ============================================================================

func main() {
	fmt.Println("============================================================")
	fmt.Println("08. POINTERS (Basics, With Structs, With Maps & Slices)")
	fmt.Println("============================================================")

	PointersBasics()
	PointersWithStructs()
	PointersWithMapsAndSlices()
}

// 1. Pointers Basics (`&` address-of, `*` dereference, `nil` check, Escape Analysis)
func PointersBasics() {
	fmt.Println("\n  --- 1. Pointers Basics (`&` address-of, `*` dereference) ---")

	x := 10
	var p *int = &x // `&x` gets memory address of `x`; `p` has type `*int`

	fmt.Printf("  x=%d | address p=%p | value via *p=%d\n", x, p, *p)

	*p = 99 // Mutating `*p` directly updates `x`
	fmt.Printf("  After `*p = 99` -> original x became: %d\n", x)

	// [Trap]: Zero value of a pointer is `nil`; dereferencing `*nilPtr` triggers a runtime panic!
	var nilPtr *int
	if nilPtr == nil {
		fmt.Println("  [Safe check] Always verify `ptr != nil` before dereferencing `*ptr`!")
	}

	// [Go Safety vs C/C++]:
	// 1. NO pointer arithmetic (`p++` is forbidden outside `unsafe`).
	// 2. Escape Analysis: Returning `&local` from a function is 100% SAFE (compiler allocates it on the Heap).
	heapIntPtr := createIntOnHeap(42)
	fmt.Printf("  [Escape Analysis] Safe pointer from function: *heapIntPtr = %d\n", *heapIntPtr)
}

func createIntOnHeap(val int) *int {
	local := val + 1
	return &local // Safe in Go thanks to Escape Analysis
}

// 2. Pointers with Structs
type Wallet struct {
	Owner   string
	Balance int
}

func PointersWithStructs() {
	fmt.Println("\n  --- 2. Pointers with Structs ---")

	w := &Wallet{Owner: "Tin", Balance: 1000}

	// [Auto-Dereferencing]: Go translates `w.Balance` into `(*w).Balance` automatically!
	// (Note: `*w.Balance` would fail to compile because `.` has higher precedence than `*`.)
	w.Balance += 500
	fmt.Printf("  Shorthand `w.Balance` on *Wallet: %+v\n", *w)

	depositByValue(*w, 2000)
	fmt.Printf("  After depositByValue(*w, 2000)  -> Balance = %d (UNCHANGED - mutated a copy)\n", w.Balance)

	depositByPointer(w, 2000)
	fmt.Printf("  After depositByPointer(w, 2000) -> Balance = %d (UPDATED in-place!)\n", w.Balance)

	// [When to use `*Struct`]:
	// 1. Function/method needs to mutate the original struct.
	// 2. Struct is large and passed frequently (copying a pointer costs only 8 bytes).
	// 3. `nil` represents an optional/absent value (e.g., JSON filter `Age *int`).
}

func depositByValue(w Wallet, amount int) {
	w.Balance += amount
}

func depositByPointer(w *Wallet, amount int) {
	if w == nil {
		return
	}
	w.Balance += amount
}

// 3. Pointers with Maps & Slices (Classic Interview & Production Traps!)
func PointersWithMapsAndSlices() {
	fmt.Println("\n  --- 3. Pointers with Maps & Slices ---")

	// 3.1. MAPS: NEVER need `*map[K]V` for CRUD!
	// A `map` variable is already an 8-byte pointer to a runtime hash table (`*runtime.hmap`).
	settings := map[string]string{"theme": "light"}
	updateMapDirectly(settings)
	fmt.Printf("  [Map without pointer] settings after call  : %v (UPDATED!)\n", settings)

	// 3.2. SLICES: Two-Sided Trap! (Passing a slice copies its 24-byte `(ptr, len, cap)` header)
	nums := []int{10, 20, 30}

	// Side 1: Mutating an existing element (`s[0] = 999`) IS visible outside (shared `ptr` backing array)!
	modifySliceElement(nums)
	fmt.Printf("  [Slice - Mutate s[0]] after modifyElement  : %v (Index 0 UPDATED!)\n", nums)

	// Side 2: Calling `append` inside a function is NOT visible outside (updates only local `len`/`ptr` copy)!
	buggyAppendSlice(nums, 40)
	fmt.Printf("  [Slice - Append Trap] after buggyAppend    : %v (40 WAS LOST!)\n", nums)

	// [Idiomatic Fix]: Always return the updated slice `s = fn(s, item)`!
	nums = idiomaticAppendSlice(nums, 40)
	fmt.Printf("  [Slice - Idiomatic]   nums = appendReturn  : %v (RIGHT WAY!)\n", nums)

	// (Rare `*[]int` case: Only when forced to mutate slice header via parameter, e.g. `json.Unmarshal`)
	appendViaSlicePointer(&nums, 50)
	fmt.Printf("  [Slice - *[]int]      appendViaPointer     : %v\n\n", nums)
}

func updateMapDirectly(m map[string]string) {
	m["theme"] = "dark"
	m["lang"] = "vi"
}

func modifySliceElement(s []int) {
	if len(s) > 0 {
		s[0] = 999
	}
}

func buggyAppendSlice(s []int, val int) {
	s = append(s, val) // Updates local slice header only
	_ = s
}

func idiomaticAppendSlice(s []int, val int) []int {
	return append(s, val)
}

func appendViaSlicePointer(s *[]int, val int) {
	*s = append(*s, val)
}

// Mini Training Exercise:
// Write `Swap(a, b *int)` to swap two integer variables in-place via pointers.
