package main

import "fmt"

// ============================================================================
// TOPIC 01: ARRAYS (Fixed-size & Value Type Semantics)
// `go run ./01-arrays` (from 02-composite-types)
// ============================================================================

func main() {
	fmt.Println("============================================================")
	fmt.Println("01. ARRAYS (Fixed Size & Value Semantics)")
	fmt.Println("============================================================")

	// 1. Array Declarations
	var zeroArr [3]int                       // Zero values: [0 0 0]
	fixedArr := [3]string{"Go", "Rust", "C"} // Fixed length with initial values
	autoSizeArr := [...]int{10, 20, 30, 40}  // `[...]`: Compiler counts elements at compile-time (len=4)
	sparseArr := [5]int{1: 100, 4: 500}      // Index-specific initialization: [0 100 0 0 500]

	fmt.Println("  --- 1. Array Declarations ---")
	fmt.Printf("  zeroArr     : %v (len=%d)\n", zeroArr, len(zeroArr))
	fmt.Printf("  fixedArr    : %v (%T)\n", fixedArr, fixedArr)
	fmt.Printf("  autoSizeArr : %v (%T)\n", autoSizeArr, autoSizeArr)
	fmt.Printf("  sparseArr   : %v\n", sparseArr)

	// 2. [Core Rule - Size is part of the type]:
	// `[3]int` and `[4]int` are COMPLETELY DIFFERENT types; size must be a compile-time constant.
	// COMPILE ERROR:
	// var a3 [3]int
	// var a4 [4]int
	// a3 = a4 // compile error: cannot use a4 (variable of type [4]int) as [3]int value in assignment

	// 3. [Core Rule - Value Type]:
	// Unlike C/JS, Go arrays are VALUE TYPES. Assigning or passing an array COPIES all elements!
	fmt.Println("\n  --- 2. Value Semantics (Assigning & Passing Copies the Array) ---")
	original := [3]int{1, 2, 3}
	copied := original // Creates a completely independent copy
	copied[0] = 999

	tryModifyArrayByValue(original) // Passes a copy -> `original` remains unchanged
	fmt.Printf("  original (after value copy & call) : %v (UNCHANGED!)\n", original)
	fmt.Printf("  copied   (modified index 0)        : %v\n", copied)

	// Pass a pointer `*[3]int` to mutate the original array (or avoid copying large arrays)
	modifyArrayByPointer(&original)
	fmt.Printf("  original (after pointer *[3]int)   : %v (UPDATED!)\n", original)

	// 4. [Array Advantage over Slice]: Comparable with `==` and usable as a `map` key!
	// (e.g., `[32]byte` SHA-256 hashes — slices CANNOT use `==` or act as map keys)
	fmt.Println("\n  --- 3. Comparing with `==` & Using Array as Map Key ---")
	hash1 := [4]byte{0xAA, 0xBB, 0xCC, 0xDD}
	hash2 := [4]byte{0xAA, 0xBB, 0xCC, 0xDD}
	cache := map[[4]byte]string{
		hash1: "cached-document.pdf",
	}
	fmt.Printf("  hash1 == hash2? %v | Map lookup by array key: %q\n", hash1 == hash2, cache[hash2])

	// 5. 2D Array (Fixed-size matrix)
	matrix := [2][3]int{
		{1, 2, 3},
		{4, 5, 6},
	}
	fmt.Printf("  2D Matrix [2][3]int: %v\n", matrix)
}

func tryModifyArrayByValue(arr [3]int) {
	arr[0] = 888 // Modifies only the local copy
}

func modifyArrayByPointer(arr *[3]int) {
	arr[0] = 777 // Go auto-dereferences `arr[0]` (shorthand for `(*arr)[0]`)
}

// Mini Training Exercise:
// Write `ReverseArray(arr *[5]int)` to reverse elements in-place without allocating a second array.
