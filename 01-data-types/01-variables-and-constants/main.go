package main

import (
	"encoding/json"
	"fmt"
	"strconv"
	"time"
)

// ============================================================================
// TOPIC 01: VARIABLES & CONSTANTS
// Run standalone: `go run ./01-variables-and-constants` (from 01-data-types)
// ============================================================================

func main() {
	fmt.Println("GOLANG TRAINING - MODULE: VARIABLES & CONSTANTS")
	fmt.Println()

	VarVsShortDecl()
	ZeroValues()
	ConstAndIota()
	ScopeAndShadowing()
}

// ============================================================================
// PACKAGE-LEVEL DECLARATIONS (Package Scope)
// Note: Outside functions, you MUST use `var` or `const`; `:=` is NOT allowed.
// ============================================================================

// Exported (starts with an uppercase letter): accessible from other packages.
const AppVersion = "1.0.0"

// unexported (starts with a lowercase letter): accessible only within the same package.
var defaultEnv = "development"

// Grouping declarations with `var (...)`
var (
	maxRetries = 3
	enableLog  = true
)

// ============================================================================
// PART 1: `var` vs `:=` (Short Variable Declaration)
// ============================================================================

func VarVsShortDecl() {
	fmt.Println("============================================================")
	fmt.Println("1. : `var` vs `:=` (Short Variable Declaration)")
	fmt.Println("============================================================")

	// 1.1. Declaring variables with `var`
	var explicitInt int = 42
	var inferredStr = "Hello Go"
	var zeroFloat float64
	var customUint8 uint8 = 255
	var a, b int = 10, 20

	fmt.Printf("  explicitInt=%d (%T), inferredStr=%q (%T)\n", explicitInt, explicitInt, inferredStr, inferredStr)
	fmt.Printf("  zeroFloat=%v (%T), customUint8=%d (%T), a=%d, b=%d\n", zeroFloat, zeroFloat, customUint8, customUint8, a, b)
	fmt.Printf("  defaultEnv=%q, maxRetries=%d, enableLog=%v\n", defaultEnv, maxRetries, enableLog)

	// 1.2. Short variable declaration with `:=` (ONLY allowed INSIDE functions)
	count := 100
	price := 99.95
	isActive := true
	fmt.Printf("  [:=]  count=%d (%T), price=%.2f (%T), isActive=%v (%T)\n", count, count, price, price, isActive, isActive)

	// 1.3. Redeclaration rule of `:=`
	// `:=` can reuse an ALREADY DECLARED variable (in the same block scope)
	// there is AT LEAST ONE NEW variable on the left-hand side!
	n1, err := strconv.Atoi("123")
	fmt.Printf("  [:= 1st] n1=%d, err=%v\n", n1, err)

	// Valid: `err` already exists in the same scope, but `n2` is new variable.
	n2, err := strconv.Atoi("456")
	fmt.Printf("  [:= 2nd] n2=%d, err=%v (valid because `n2` is a new variable)\n", n2, err)

	// InValid because NO new variables exist on the left-hand side.
	n2, err = strconv.Atoi("789")
	fmt.Printf("  [= assign] n2=%d, err=%v\n", n2, err)

	// ------------------------------------------------------------------------
	// 1.4. COMPILE-TIME ERRORS in Variable Declarations
	// ------------------------------------------------------------------------

	// [Error 1] Unused local variable (package-level `var` can be unused, local variables CANNOT):
	// unusedLocal := "I am never read"
	// -> compile error: declared and not used: unusedLocal

	// [Error 2] Using `:=` when there are NO new variables on the left side:
	// count := 200
	// n2, err := strconv.Atoi("999")
	// -> compile error: no new variables on left side of :=

	// [Error 3] Redeclaring an existing variable in the same scope with `var`:
	// var count int = 200
	// -> compile error: count redeclared in this block

	// [Error 4] Changing the type of an existing variable during `:=` multi-variable redeclaration:
	// n3, err := 10, "not-an-error-type"
	// -> compile error: cannot use "not-an-error-type" (untyped string constant) as error value in assignment

	// [Error 5] Missing both type and initial value, or initializing with untyped `nil`:
	// var missingBoth
	// -> compile error: unexpected newline, expecting type
	// badNil := nil
	// var badVarNil = nil
	// -> compile error: use of untyped nil in variable declaration

	// [Error 6] Assignment count mismatch:
	// var x, y int = 10
	// -> compile error: assignment mismatch: 2 variables but 1 value
}

// ============================================================================
// PART 2: ZERO VALUES
// ============================================================================

type ZeroValueShowcase struct {
	IntVal       int
	FloatVal     float64
	BoolVal      bool
	StringVal    string
	ArrayVal     [2]int
	PointerVal   *int
	SliceVal     []string
	MapVal       map[string]int
	ChanVal      chan int
	FuncVal      func()
	InterfaceVal any
}

func ZeroValues() {
	fmt.Println("============================================================")
	fmt.Println("2. : ZERO VALUES")
	fmt.Println("============================================================")

	var s ZeroValueShowcase

	fmt.Println("  --- Zero Values in a Struct ---")
	fmt.Printf("  int       : %v\n", s.IntVal)
	fmt.Printf("  float64   : %v\n", s.FloatVal)
	fmt.Printf("  bool      : %v\n", s.BoolVal)
	fmt.Printf("  string    : %q (empty string, NOT nil)\n", s.StringVal)
	fmt.Printf("  [2]int    : %v (every array element gets its zero value)\n", s.ArrayVal)
	fmt.Printf("  *int      : %v (== nil: %v)\n", s.PointerVal, s.PointerVal == nil)
	fmt.Printf("  []string  : %v (== nil: %v, len=%d, cap=%d)\n", s.SliceVal, s.SliceVal == nil, len(s.SliceVal), cap(s.SliceVal))
	fmt.Printf("  map       : %v (== nil: %v, len=%d)\n", s.MapVal, s.MapVal == nil, len(s.MapVal))
	fmt.Printf("  chan      : %v (== nil: %v)\n", s.ChanVal, s.ChanVal == nil)
	fmt.Printf("  func()    : %p (== nil: %v)\n", s.FuncVal, s.FuncVal == nil)
	fmt.Printf("  any       : %v (== nil: %v)\n", s.InterfaceVal, s.InterfaceVal == nil)

	var nilSlice []int
	nilSlice = append(nilSlice, 10, 20) // `append` works safely even on a `nil` slice!
	fmt.Println("  Safely append to nil slice:", nilSlice)

	// Difference between `nil slice` and `empty slice` when returning JSON API responses
	var sliceNil []string    // Zero value -> nil
	sliceEmpty := []string{} // Initialized empty slice -> NOT nil
	jsonNil, _ := json.Marshal(sliceNil)
	jsonEmpty, _ := json.Marshal(sliceEmpty)
	fmt.Println("\n  --- JSON Pitfall: nil slice vs empty slice ---")
	fmt.Printf("  var s []string    -> s == nil: %-5v | JSON: %s\n", sliceNil == nil, string(jsonNil))
	fmt.Printf("  s := []string{}   -> s == nil: %-5v | JSON: %s\n", sliceEmpty == nil, string(jsonEmpty))

	// Reading vs. Writing on a `nil map`
	fmt.Println("\n  --- Panic Pitfall: Reading vs. Writing on a nil map ---")
	var nilMap map[string]int
	val, exists := nilMap["golang"] // READING from a nil map is SAFE; returns the value type's zero value (0)
	fmt.Printf("  Read from nilMap[\"golang\"]: val=%d, exists=%v (Safe)\n", val, exists)

	// WRITING to a nil map causes an immediate runtime PANIC!
	safeWriteToNilMap(nilMap)
	fmt.Println()
}

func safeWriteToNilMap(m map[string]int) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("  Ghi vào nilMap[\"golang\"] = 1 -> BẮT ĐƯỢC PANIC: %v (Phải dùng make(map[string]int) trước khi ghi!)\n", r)
		}
	}()
	m["golang"] = 1 // This will cause a runtime panic!
}

// ============================================================================
// PART 3: `const` AND `iota`
// ============================================================================

const (
	UntypedTimeout     = 5
	TypedTimeout   int = 5

	HugeNumber   = 1 << 100
	ScaledNumber = HugeNumber >> 99
)

type OrderStatus int

const (
	OrderStatusUnspecified OrderStatus = iota // 0
	OrderStatusPending                        // 1
	OrderStatusPaid                           // 2
	OrderStatusShipped                        // 3
	OrderStatusCancelled                      // 4
)

func (s OrderStatus) String() string {
	switch s {
	case OrderStatusPending:
		return "PENDING"
	case OrderStatusPaid:
		return "PAID"
	case OrderStatusShipped:
		return "SHIPPED"
	case OrderStatusCancelled:
		return "CANCELLED"
	default:
		return "UNSPECIFIED"
	}
}

type Permission uint8

const (
	PermRead    Permission = 1 << iota // 1 << 0 = 1 (001)
	PermWrite                          // 1 << 1 = 2 (010)
	PermExecute                        // 1 << 2 = 4 (100)
)

const (
	_  = iota
	KB = 1 << (10 * iota) // 1 << (10 * 1) = 1024
	MB                    // 1 << (10 * 2) = 1,048,576
	GB                    // 1 << (10 * 3) = 1,073,741,824
)

func ConstAndIota() {
	fmt.Println("============================================================")
	fmt.Println("3. : `const` AND `iota`")
	fmt.Println("============================================================")

	d1 := UntypedTimeout * time.Second
	d2 := time.Duration(TypedTimeout) * time.Second
	var f64 float64 = UntypedTimeout
	fmt.Printf("  [Untyped vs Typed] d1=%v, d2=%v, f64=%.1f\n", d1, d2, f64)

	var uninitializedStatus OrderStatus
	activeStatus := OrderStatusPaid
	fmt.Printf("  [Enum iota] Uninitialized: %s (%d) | Assigned: %s (%d)\n",
		uninitializedStatus, uninitializedStatus, activeStatus, activeStatus)

	// Bitmask flags with iota
	userPerm := PermRead | PermWrite
	hasWrite := (userPerm & PermWrite) != 0
	hasExec := (userPerm & PermExecute) != 0
	fmt.Printf("  [Bitmask iota] userPerm=%03b | Has Write? %v | Has Execute? %v\n",
		userPerm, hasWrite, hasExec)
	fmt.Printf("  [ByteSize iota] 1 KB = %d bytes | 1 MB = %d bytes | 1 GB = %d bytes\n\n", KB, MB, GB)
}

// ============================================================================
// PART 4: SCOPE AND SHADOWING
// ============================================================================

var globalConfig = "package-level-config"

func ScopeAndShadowing() {
	fmt.Println("============================================================")
	fmt.Println("4. : SCOPE AND VARIABLE SHADOWING")
	fmt.Println("============================================================")

	// 4.1. Block scope inside `if` / `for` / `switch` statements
	// `length` only exists within this `if ... else` block and disappears outside it
	if length := len(globalConfig); length > 10 {
		fmt.Printf("  [If-Block Scope] globalConfig=%q is %d characters long\n", globalConfig, length)
	}

	// 4.2. Shadowing a package-level variable with a local variable
	fmt.Printf("  [Before shadowing] globalConfig = %q\n", globalConfig)
	{
		// Inner block: a new `globalConfig` shadows the outer package-level variable
		globalConfig := "inner-block-config"
		fmt.Printf("  [Inside inner block] globalConfig (shadowed) = %q\n", globalConfig)
	}
	fmt.Printf("  [Outside inner block] original globalConfig remains unchanged = %q\n", globalConfig)

	// 4.3. CLASSIC REAL-WORLD SHADOWING PITFALL (Misusing `:=` inside an `if` block)
	fmt.Println("\n  --- Classic Pitfall: Using `:=` inside `if` leaves outer variable unupdated ---")
	port := 8080
	useCustomPort := true

	if useCustomPort {
		// SUBTLE BUG: Because `err` is new, the compiler allows `:=`.
		// However, `:=` inside a nested block CREATES A NEW local `port` instead of updating the outer `port`!
		port, err := strconv.Atoi("9090")
		if err == nil {
			fmt.Printf("  [WRONG - Inside if]  local port (newly created) = %d\n", port)
		}
	}
	fmt.Printf("  [WRONG - Outside if] outer port is STILL = %d (Bug: value 9090 was lost!)\n", port)

	// 4.4. PROPER FIX (Pre-declare `var err error` and use assignment `=`)
	fmt.Println("\n  --- Proper Fix: Pre-declare `var err error` and use `=` ---")
	var err error
	if useCustomPort {
		port, err = strconv.Atoi("9090") // Using `=` directly updates the outer `port` variable!
		if err != nil {
			fmt.Println("  Failed to parse port:", err)
		}
	}
	fmt.Printf("  [RIGHT - Outside if] outer port WAS UPDATED = %d\n\n", port)
}
