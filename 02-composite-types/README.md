# 02. Composite Types, Control Flow, Functions & Pointers

This module is organized into **8 standalone subfolders** (each with its own `func main()` under a single shared `go.mod`) so every topic can be executed and reviewed independently during training.

## Directory Structure & Quick Run Commands

Open a terminal inside `02-composite-types` and run any topic independently:

| Folder | Topics Covered (Roadmap) | Quick Run Command |
| :--- | :--- | :--- |
| `01-arrays` | Array declarations, fixed length as part of the type, **Value Semantics** (copy on assignment/call), `==` comparison & map keys | `go run ./01-arrays` |
| `02-slices` | Slice Header (`ptr`, `len`, `cap`), `make()`, **Capacity & Growth**, Shared Backing Array trap, **Array ↔ Slice Conversion** | `go run ./02-slices` |
| `03-strings` | Immutable 16-byte header, UTF-8 byte slicing trap, `strings` stdlib helpers, O(N) concatenation via `strings.Builder` | `go run ./03-strings` |
| `04-maps` | Literal vs `make(map, capHint)`, **Comma-ok idiom**, `delete()` & `clear()`, updating structs in maps, `map[T]struct{}` sets | `go run ./04-maps` |
| `05-structs` | Struct basics & comparison, 0-byte `struct{}`, **Struct Tags & JSON** (`omitempty`, `*bool`, `json:"-"`), **Embedding Structs** | `go run ./05-structs` |
| `06-conditionals-and-loops` | **Conditionals** (`if`, `if-else`, `switch`) & **Loops** (`for`, `for range` copy trap, Iterating Maps/Strings, labeled `break`, `goto`) | `go run ./06-conditionals-and-loops` |
| `07-functions` | Basics, Multiple Return, Named Return + `defer`, Variadic (`...T`), Anonymous Functions, Closures, **Call by Value** | `go run ./07-functions` |
| `08-pointers` | **Pointers Basics** (`&`, `*`, Escape Analysis), **Pointers with Structs** (auto-dereferencing), **With Maps & Slices** | `go run ./08-pointers` |

> **Static check across all subfolders:** Run `go vet ./...` from `02-composite-types`.
