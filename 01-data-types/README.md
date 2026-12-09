# 01. Data Types, Variables & Constants

This module is organized into **6 standalone subfolders** (each with its own `func main()` under a single shared `go.mod`) so every topic can be executed and reviewed independently during training.

## Directory Structure & Quick Run Commands

Open a terminal inside `01-data-types` and run any topic independently:

| Folder | Topics Covered (Roadmap) | Quick Run Command |
| :--- | :--- | :--- |
| `01-variables-and-constants` | `var` vs `:=` (with compile-time errors), **Zero Values**, **`const` & `iota`** (Untyped const, Enum, Bitmask), **Scope & Shadowing** | `go run ./01-variables-and-constants` |
| `02-numeric-types` | **Integers** (Signed/Unsigned, integer division & `uint` underflow pitfalls), **Floats** (`epsilon`, `+Inf`, `NaN`), Base literals & **Complex Numbers** | `go run ./02-numeric-types` |
| `03-booleans` | `bool` type, logical operators (`&&`, `||`, `!`), **Short-circuit evaluation**, Go's **No Truthy/Falsy** rule | `go run ./03-booleans` |
| `04-runes` | `rune` (`int32` Unicode Code Point) vs UTF-8 (1–4 bytes), `len()` byte-count trap, `for range` decoding & safe slicing via `[]rune` | `go run ./04-runes` |
| `05-strings` | String immutability, **Interpreted String Literals** (`"..."`) vs **Raw String Literals** (`` `...` `` for Regex, SQL, Windows paths) | `go run ./05-strings` |
| `06-type-conversion` | Explicit casting `T(v)`, truncation & bit-overflow pitfalls, Number ↔ String via `strconv`, `string` ↔ `[]byte` & `[]rune` | `go run ./06-type-conversion` |

> **Static check across all subfolders:** Run `go vet ./...` from `01-data-types`.
