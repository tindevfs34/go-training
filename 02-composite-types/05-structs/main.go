package main

import (
	"encoding/json"
	"fmt"
	"unsafe"
)

// ============================================================================
// TOPIC 05: STRUCTS (Basics, Struct Tags & JSON, Embedding Structs)
// `go run ./05-structs` (from 02-composite-types)
// ============================================================================

func main() {
	fmt.Println("============================================================")
	fmt.Println("05. STRUCTS (Basics, Struct Tags & JSON, Embedding Structs)")
	fmt.Println("============================================================")

	StructBasics()
	StructTagsAndJSON()
	EmbeddingStructs()
}

// 1. Struct Basics, Comparison, Anonymous Struct & Empty Struct
type Point struct {
	X int
	Y int
}

func StructBasics() {
	fmt.Println("\n  --- 1. Struct Basics, Comparison & Empty Struct ---")

	// Always initialize with explicit field names so future field additions don't break code
	p1 := Point{X: 10, Y: 20}
	p2 := Point{X: 10, Y: 20}

	// [Rule]: Structs are comparable with `==` ONLY IF all their fields are comparable (no slice/map/func fields)
	fmt.Printf("  p1=%+v | p1 == p2? %v\n", p1, p1 == p2)

	// Anonymous Struct: Great for table-driven unit tests and one-off local payloads
	httpResp := struct {
		StatusCode int
		Message    string
	}{
		StatusCode: 200,
		Message:    "OK",
	}
	fmt.Printf("  Anonymous Struct : %+v\n", httpResp)

	// Empty Struct `struct{}`: Consumes 0 bytes of RAM (ideal for `chan struct{}` signals & map sets)
	var signal struct{}
	fmt.Printf("  Size of struct{} : %d bytes\n", unsafe.Sizeof(signal))
}

// 2. Struct Tags & JSON (`encoding/json`)
type UserProfile struct {
	ID       int    `json:"id"`
	FullName string `json:"full_name"`
	Age      int    `json:"age,omitempty"`       // Omitted when zero value (0, "", false, nil)
	IsActive *bool  `json:"is_active,omitempty"` // [Tip]: Pointer `*bool` preserves `"is_active": false` in JSON!
	Password string `json:"-"`                   // `json:"-"`: Always ignored in both Marshal & Unmarshal

	// [Trap]: Unexported (lowercase) fields are COMPLETELY IGNORED by `encoding/json`!
	// (Adding a json tag to an unexported field will also trigger a `go vet` warning.)
	secretNote string
}

func StructTagsAndJSON() {
	fmt.Println("\n  --- 2. Struct Tags & JSON (Marshal, Unmarshal & Pitfalls) ---")

	activeFalse := false
	user := UserProfile{
		ID:         1,
		FullName:   "Le Huu Tin",
		Age:        0,            // Zero value + `omitempty` -> omitted from JSON
		IsActive:   &activeFalse, // Non-nil `*bool` pointing to `false` -> kept in JSON!
		Password:   "SuperSecret123!",
		secretNote: "internal-only note",
	}

	// Marshal: Go Struct -> JSON (`[]byte`)
	jsonBytes, err := json.MarshalIndent(user, "  ", "  ")
	if err != nil {
		fmt.Println("  Marshal error:", err)
		return
	}
	fmt.Printf("  [Struct -> JSON] (note=%q is unexported & omitted):\n  %s\n", user.secretNote, string(jsonBytes))

	// Unmarshal: JSON (`[]byte`) -> Go Struct (MUST pass a pointer `&decoded`!)
	rawJSON := `{"id": 99, "full_name": "Nguyen Van A", "age": 25}`
	var decoded UserProfile
	if err := json.Unmarshal([]byte(rawJSON), &decoded); err == nil {
		fmt.Printf("  [JSON -> Struct]: ID=%d, FullName=%q, Age=%d\n", decoded.ID, decoded.FullName, decoded.Age)
	}
}

// 3. Embedding Structs (Composition over Inheritance)
// Go has NO class inheritance (`extends`). Instead, anonymous embedded structs
// automatically promote their fields and methods to the outer struct!

type AuditMetadata struct {
	CreatedBy string
	Tag       string
}

func (a AuditMetadata) AuditSummary() string {
	return fmt.Sprintf("Created by %s [Tag=%s]", a.CreatedBy, a.Tag)
}

type Address struct {
	City    string
	Country string
}

type Company struct {
	Name          string
	Tag           string // Same name as `AuditMetadata.Tag` -> demonstrates field shadowing
	Address              // Embedded struct -> promotes `City` and `Country`
	AuditMetadata        // Embedded struct -> promotes `AuditSummary()`
}

func EmbeddingStructs() {
	fmt.Println("\n  --- 3. Embedding Structs (Promoted Fields, Methods & Shadowing) ---")

	comp := Company{
		Name: "Gopher Tech",
		Tag:  "COMPANY-TAG",
		Address: Address{
			City:    "Ho Chi Minh",
			Country: "Vietnam",
		},
		AuditMetadata: AuditMetadata{
			CreatedBy: "admin@gopher.vn",
			Tag:       "AUDIT-TAG",
		},
	}

	// Direct access to promoted fields and methods
	fmt.Printf("  Promoted Field : comp.City = %q (same as comp.Address.City)\n", comp.City)
	fmt.Printf("  Promoted Method: comp.AuditSummary() = %q\n", comp.AuditSummary())

	// [Shadowing]: Outer `Company.Tag` shadows inner `AuditMetadata.Tag` (still accessible via explicit path)
	fmt.Printf("  Field Shadowing: comp.Tag = %q | comp.AuditMetadata.Tag = %q\n\n",
		comp.Tag, comp.AuditMetadata.Tag)
}

// Mini Training Exercise:
// Create `APIResponse` embedding `Pagination{Page, Limit, Total int}` and marshal it to JSON
// so all fields appear flattened at the top JSON level.
