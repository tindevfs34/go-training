package main

import (
	"fmt"
	"slices"
)

// ============================================================================
// TOPIC 02: SLICES (Dynamic Views over Arrays)
// `go run ./02-slices` (from 02-composite-types)
// ============================================================================

func main() {
	fmt.Println("============================================================")
	fmt.Println("02. SLICES (make, Capacity & Growth, Array <-> Slice)")
	fmt.Println("============================================================")

	// Slice Header (24 bytes on 64-bit):
	//   1. `ptr`: Pointer to the first element in the underlying backing array
	//   2. `len`: Current number of accessible elements (`0 <= len <= cap`)
	//   3. `cap`: Maximum capacity from `ptr` to the end of the backing array

	MakeSlice()
	CapacityAndGrowth()
	ArrayToSliceConversion()
	SliceToArrayConversion()
}

// 1. `make([]T, len, cap)` & Pre-allocation Pitfall
func MakeSlice() {
	fmt.Println("\n  --- 1. Initializing Slices with `make([]T, len, cap)` ---")

	// [Trap]: `make([]int, 3)` creates 3 existing zero elements `[0, 0, 0]`; `append` adds AFTER them!
	wrongPrealloc := make([]int, 3) // len=3, cap=3
	wrongPrealloc = append(wrongPrealloc, 10, 20)
	fmt.Printf("  [WRONG] make([]int, 3) + append    -> %v (len=%d, cap=%d - 3 leading zeros!)\n",
		wrongPrealloc, len(wrongPrealloc), cap(wrongPrealloc))

	// [Right]: Use `len=0, cap=N` when pre-allocating memory for `append` (or assign directly via `s[i] = val`).
	rightPrealloc := make([]int, 0, 3) // len=0, cap=3
	rightPrealloc = append(rightPrealloc, 10, 20)
	fmt.Printf("  [RIGHT] make([]int, 0, 3) + append -> %v (len=%d, cap=%d - zero reallocations!)\n",
		rightPrealloc, len(rightPrealloc), cap(rightPrealloc))
}

// 2. Capacity Growth & Shared Backing Array Pitfall
func CapacityAndGrowth() {
	fmt.Println("\n  --- 2. Capacity and Growth ---")

	// When `append` exceeds `cap`, Go allocates a larger backing array (~2x for small slices, ~1.25x for large),
	// copies existing elements over, and points `ptr` to the new array (old array is GC'd if unreferenced).
	var s []int
	for i := 1; i <= 9; i++ {
		prevCap := cap(s)
		s = append(s, i)
		if cap(s) != prevCap {
			fmt.Printf("  Append item #%d -> Capacity grew from %d to %d\n", i, prevCap, cap(s))
		}
	}

	// [Trap - Shared Backing Array]: Sub-slices share memory; appending within remaining `cap` overwrites the parent!
	fmt.Println("\n  --- Shared Backing Array Trap ---")
	parent := []string{"A", "B", "C", "D"}
	sub := parent[1:3] // ["B", "C"] -> len=2, cap=3 (has 1 spare slot overlapping parent[3]!)

	sub = append(sub, "OVERWRITTEN")
	fmt.Printf("  [TRAP]  sub=%v -> parent silently corrupted: %v (\"D\" was overwritten!)\n", sub, parent)

	// [Fix 1]: Copy to an independent backing array via `slices.Clone()` (or `copy()`)
	safeParent := []string{"A", "B", "C", "D"}
	safeSub := slices.Clone(safeParent[1:3])
	safeSub = append(safeSub, "SAFE")
	fmt.Printf("  [FIX 1 - slices.Clone] safeParent unchanged  : %v | safeSub: %v\n", safeParent, safeSub)

	// [Fix 2]: Full Slice Expression `s[low:high:max]` caps capacity (`cap = max - low`) to force reallocation on `append`
	lockedParent := []string{"A", "B", "C", "D"}
	lockedSub := lockedParent[1:3:3] // len=2, cap=2 (no spare capacity left!)
	lockedSub = append(lockedSub, "NEW_ARRAY")
	fmt.Printf("  [FIX 2 - s[1:3:3]]     lockedParent unchanged: %v | lockedSub: %v\n", lockedParent, lockedSub)
}

// 3. Array to Slice Conversion (`arr[:]`, `arr[low:high]`)
func ArrayToSliceConversion() {
	fmt.Println("\n  --- 3. Array to Slice Conversion (`arr[:]`, `arr[low:high]`) ---")

	arr := [5]int{10, 20, 30, 40, 50}
	fullSlice := arr[:]  // Views entire array (len=5, cap=5)
	midSlice := arr[1:4] // Views arr[1..3] (len=3, cap=4) — shares the exact same memory with `arr`!

	// Mutating `midSlice` mutates `arr` (and vice versa) because they share one backing memory block
	midSlice[0] = 999
	fmt.Printf("  fullSlice    : %v\n", fullSlice)
	fmt.Printf("  original arr : %v (arr[1] became 999 due to shared memory with midSlice!)\n", arr)
}

// 4. Slice to Array Conversion (Go 1.17+ & Go 1.20+)
func SliceToArrayConversion() {
	fmt.Println("\n  --- 4. Slice to Array Conversion ---")

	srcSlice := []int{100, 200, 300, 400}

	// Option A (Go 1.20+): `[N]T(slice)` creates an INDEPENDENT array copy
	arrCopy := [3]int(srcSlice)
	arrCopy[0] = -1
	fmt.Printf("  [Slice -> Array Copy]    arrCopy=%v | srcSlice=%v (Independent)\n", arrCopy, srcSlice)

	// Option B (Go 1.17+): `(*[N]T)(slice)` returns an array pointer SHARING memory with the slice
	arrPtr := (*[3]int)(srcSlice)
	arrPtr[0] = 888
	fmt.Printf("  [Slice -> Array Pointer] arrPtr=%v | srcSlice=%v (Shared memory!)\n", *arrPtr, srcSlice)

	// [Runtime Panic Trap]: Converting a slice with `len(slice) < N` panics immediately at runtime!
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  [PANIC TRAP] Converting len=2 slice to [3]int -> Caught panic: %v\n\n", r)
		}
	}()
	shortSlice := []int{1, 2}
	_ = [3]int(shortSlice)
}

// Mini Training Exercise:
// Write `RemoveAtIndex(s []int, idx int) []int` using `append(s[:idx], s[idx+1:]...)`
// and explain how it affects the original backing array.
