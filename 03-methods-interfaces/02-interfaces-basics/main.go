package main

import "fmt"

// ============================================================================
// TOPIC 02: INTERFACES BASICS (Polymorphism, Method Sets & Typed Nil Trap)
// Run standalone: `go run ./02-interfaces-basics` (from 03-methods-interfaces)
// ============================================================================

func main() {
	fmt.Println("============================================================")
	fmt.Println("02. INTERFACES BASICS (Polymorphism, Method Sets & Typed Nil)")
	fmt.Println("============================================================")

	PolymorphismDemo()
	MethodSetPitfall()
	TypedNilInterfacePitfall()
}

// 1. Implicit Implementation (NO `implements` keyword in Go!)
// [Rule]: Any type defining all methods matching `PaymentGateway` satisfies it automatically.

type PaymentGateway interface {
	Pay(amount int64) string
}

// VNPayGateway uses a Value Receiver
type VNPayGateway struct {
	MerchantID string
}

func (v VNPayGateway) Pay(amount int64) string {
	return fmt.Sprintf("[VNPay - %s] Paid %d VND successfully", v.MerchantID, amount)
}

// StripeGateway uses a Pointer Receiver (mutates `TxCount` in-place)
type StripeGateway struct {
	TxCount int
}

func (s *StripeGateway) Pay(amount int64) string {
	s.TxCount++
	return fmt.Sprintf("[Stripe - Tx#%d] Paid %d VND successfully", s.TxCount, amount)
}

// "Accept interfaces, return structs" -> Easy to swap implementations or inject mocks in unit tests!
func ProcessCheckout(gw PaymentGateway, amount int64) {
	fmt.Println(" ", gw.Pay(amount))
}

func PolymorphismDemo() {
	fmt.Println("\n  --- 1. Polymorphism with Interfaces ---")

	vnpay := VNPayGateway{MerchantID: "VN_01"}
	stripe := &StripeGateway{} // Must be a pointer because `Pay` has a pointer receiver!

	ProcessCheckout(vnpay, 250_000)
	ProcessCheckout(stripe, 500_000)
}

// 2. [Trap 1 - Method Sets]: Value `T` vs Pointer `*T` when assigning to an Interface
func MethodSetPitfall() {
	fmt.Println("\n  --- 2. Method Set Trap (Value vs Pointer Receiver) ---")

	// Value Receiver `(v VNPayGateway)` -> BOTH `VNPayGateway` and `*VNPayGateway` satisfy the interface!
	var gw1 PaymentGateway = VNPayGateway{MerchantID: "VALUE_OK"}
	var gw2 PaymentGateway = &VNPayGateway{MerchantID: "PTR_ALSO_OK"}
	fmt.Printf("  Value Receiver   : both gw1 (%T) & gw2 (%T) are valid!\n", gw1, gw2)

	// Pointer Receiver `(s *StripeGateway)` -> ONLY `*StripeGateway` satisfies the interface!
	// COMPILE ERROR:
	// var badGw PaymentGateway = StripeGateway{}
	// -> StripeGateway does not implement PaymentGateway (method Pay has pointer receiver)

	var gw3 PaymentGateway = &StripeGateway{}
	fmt.Printf("  Pointer Receiver : ONLY `%T` is valid (`StripeGateway{}` fails to compile!)\n", gw3)
}

// 3. [Trap 2 - Typed Nil]: Interface `!= nil` even when the underlying pointer is `nil`!
func TypedNilInterfacePitfall() {
	fmt.Println("\n  --- 3. Classic Go Trap: Typed Nil Inside an Interface ---")

	// Under the hood, an interface holds `(Type, Value)` and is `== nil` ONLY when BOTH are `nil`!
	var emptyGw PaymentGateway // (Type = nil, Value = nil) -> truly nil

	var nilStripePtr *StripeGateway = nil
	var buggyGw PaymentGateway = nilStripePtr // (Type = *StripeGateway, Value = nil) -> NOT nil!

	fmt.Printf("  emptyGw == nil? %-5v (Type=%T)\n", emptyGw == nil, emptyGw)
	fmt.Printf("  buggyGw == nil? %-5v (Type=%T, even though nilStripePtr==nil is %v!)\n",
		buggyGw == nil, buggyGw, nilStripePtr == nil)
	fmt.Println("  -> [Golden Rule]: When returning an interface (especially `error`), return literal `nil` directly — NEVER return a typed `nil` struct pointer!")
	fmt.Println()
}

// Mini Training Exercise:
// Define `Notifier` with `Send(to, msg string) error`, then implement it on `EmailNotifier` and `SMSNotifier`.
