package main

import (
	"fmt"
	"strings"
)

// ============================================================================
// TOPIC 01: METHODS (Methods vs Functions, Value vs Pointer Receivers)
// Run standalone: `go run ./01-methods` (from 03-methods-interfaces)
// ============================================================================

func main() {
	fmt.Println("============================================================")
	fmt.Println("01. METHODS (Methods vs Functions, Value vs Pointer Receivers)")
	fmt.Println("============================================================")

	MethodsVsFunctions()
	ValueVsPointerReceivers()
}

// 1. Methods vs Functions
// - Standalone Function: `Area(rect)` | Method (with Receiver): `rect.Area()`.
// - [Core Rules]:
//   1. Only Methods allow a type to satisfy an Interface.
//   2. Methods can be attached to ANY custom `type` defined in the same package (not just structs!).

type Rectangle struct {
	Width, Height float64
}

func CalculateAreaFunc(r Rectangle) float64 {
	return r.Width * r.Height
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Method attached to a non-struct custom type
type Email string

func (e Email) IsValid() bool {
	return strings.Contains(string(e), "@")
}

func MethodsVsFunctions() {
	fmt.Println("\n  --- 1. Methods vs Functions ---")

	rect := Rectangle{Width: 5, Height: 4}
	fmt.Printf("  Standalone Func    : CalculateAreaFunc(rect) = %.1f\n", CalculateAreaFunc(rect))
	fmt.Printf("  Struct Method      : rect.Area()             = %.1f\n", rect.Area())

	adminEmail := Email("admin@gopher.vn")
	fmt.Printf("  Custom Type Method : %q.IsValid() = %v\n", adminEmail, adminEmail.IsValid())
}

// 2. Value Receivers `(a BankAccount)` vs Pointer Receivers `(a *BankAccount)`
type BankAccount struct {
	Owner   string
	Balance int64
}

// [Value Receiver]: Operates on a VALUE COPY -> Read-only safe; mutations do NOT affect the caller!
func (a BankAccount) Summary() string {
	return fmt.Sprintf("%s: %d VND", a.Owner, a.Balance)
}

func (a BankAccount) BuggyDepositByValue(amount int64) {
	a.Balance += amount // Mutates local copy only -> lost on return!
	_ = a.Balance
}

// [Pointer Receiver]: Operates on `*BankAccount` -> Mutates original struct & avoids copying large structs!
func (a *BankAccount) Deposit(amount int64) {
	// In Go, pointer-receiver methods can even be called safely on a `nil` pointer!
	if a == nil {
		fmt.Println("  [Nil Receiver Guard] Account is nil, skipping deposit safely!")
		return
	}
	a.Balance += amount
}

func ValueVsPointerReceivers() {
	fmt.Println("\n  --- 2. Value Receivers vs Pointer Receivers ---")

	acc := BankAccount{Owner: "Tin", Balance: 1_000_000}

	acc.BuggyDepositByValue(500_000)
	fmt.Printf("  [Value Receiver]   After BuggyDepositByValue : %s (UNCHANGED!)\n", acc.Summary())

	// [Auto-Address Shorthand]: Go automatically rewrites `acc.Deposit(...)` to `(&acc).Deposit(...)`
	acc.Deposit(500_000)
	fmt.Printf("  [Pointer Receiver] After acc.Deposit(500k)   : %s (UPDATED!)\n", acc.Summary())

	var nilAcc *BankAccount
	nilAcc.Deposit(100_000)

	// [Receiver Selection Rules]:
	// 1. Use Pointer Receiver `(t *T)` to mutate state or avoid copying large structs.
	// 2. Use Value Receiver `(t T)` for small, immutable value types (e.g., `time.Time`, `Email`).
	// 3. Consistency: If any method needs a Pointer Receiver, prefer Pointer Receivers for ALL methods on that struct.
	fmt.Println()
}

// Mini Training Exercise:
// Create `type Celsius float64` with `ToFahrenheit() float64` and a `Counter` struct with `Increment()` & `Reset()`.
