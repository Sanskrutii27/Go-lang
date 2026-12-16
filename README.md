# Learning Go

A step-by-step collection of small Go programs written while learning the language. Each folder covers one concept, from "Hello, Go!" up to structs and pointers. Most examples build on the one before, so the same programs (an investment calculator, a profit calculator and a "Go Bank" CLI) come back with new features as each topic is added.

## Prerequisites

- **Go 1.27+** (every `go.mod` declares `go 1.27.4`). Check with `go version`.

## Running an example

Every example is its own Go module with a single `main` package. To run one, change into its folder and use `go run .`:

```bash
cd "Go essentials/user-inputs"
go run .
```

Some folder names contain spaces, so put the path in quotes.

Notes:
- `Getting started/` has no `go.mod`, so run the file directly: `go run "Getting started/app.go"`.
- The bank examples that read `balance.txt` must be run **from their own folder**, because they open the file by relative path. If the file is missing they stop with a panic.
- `Projects/Notes-taking-app` saves each note as a JSON file in the folder you run it from.
- `working-with-packages/exporting-importing` uses a third-party package. Run `go mod tidy` (or `go get github.com/Pallinder/go-randomdata`) once before running it.

## Repository layout

```
.
├── Getting started/              # Hello world
├── Go essentials/                # Variables, input, formatting, functions, control flow
│   ├── variable-declaration-method-one/
│   ├── variable-declaration-method-two/
│   ├── variable-declaration-method-three/
│   ├── user-inputs/
│   ├── formatting-floats-in-strings/
│   ├── functions/
│   │   ├── Functions-one/
│   │   └── function-two/
│   └── control-structures/
│       ├── if-else-statements/
│       ├── for-loops/
│       ├── infinite-for-loop/
│       ├── switch-case/
│       └── writing-to-files/
├── Projects/                     # Profit calculator exercises and a notes app
│   ├── Profit-Calculator/
│   ├── profit-calculator-functions/
│   ├── profit-calculator-error-handling/
│   └── Notes-taking-app/
│       └── Note/                 # `note` package: Note struct, methods, JSON save
├── working-with-packages/        # Multi-file programs and custom packages
│   ├── splitting-code-files-same-packages/
│   └── exporting-importing/
│       └── fileops/
├── Understanding-pointers/       # Pointers and dereferencing
└── structs-customTypes/          # Structs and pointers to structs
    ├── starting-project/
    ├── defining-struct/
    ├── struct-pointer/
    └── struct-method/
```

## What each example covers

### 1. Getting started

| Folder | Concept |
|---|---|
| `Getting started/` | The smallest Go program: `package main`, `import "fmt"`, `func main()` |

### 2. Go essentials: investment calculator

Each of these computes the future value of an investment (`amount × (1 + rate/100)^years`). Later versions also adjust it for 2.5% inflation.

| Folder | Concept |
|---|---|
| `variable-declaration-method-one/` | `var name type = value`, `math.Pow` |
| `variable-declaration-method-two/` | Declaring several variables at once with `:=` and type inference |
| `variable-declaration-method-three/` | `const`, combining `var` and `:=`, inflation-adjusted value |
| `user-inputs/` | Reading user input with `fmt.Scan(&variable)` |
| `formatting-floats-in-strings/` | `fmt.Sprintf` / `Printf` with `%.1f` to format floats |
| `functions/Functions-one/` | Custom functions, package-level `const`, returning multiple values |
| `functions/function-two/` | Named return values and a bare `return` |

### 3. Go essentials: control structures ("Go Bank" CLI)

A small banking menu: check balance, deposit, withdraw, exit.

| Folder | Concept |
|---|---|
| `if-else-statements/` | `if` / `else if` / `else`, input validation |
| `for-loops/` | Classic `for i := 0; i < n; i++` loop |
| `infinite-for-loop/` | `for { }` with `break` to exit |
| `switch-case/` | `switch` / `case` / `default`; `return` to leave the loop, because `break` only exits the `switch` |
| `writing-to-files/` | Saving the balance with `os.WriteFile` and loading it with `os.ReadFile`, `strconv.ParseFloat`, `errors.New`, `panic` |

### 4. Projects: profit calculator

Takes revenue, expenses and tax rate as input and calculates EBT, profit and the EBT/profit ratio.

| Folder | Concept |
|---|---|
| `Profit-Calculator/` | First version, all in `main` |
| `profit-calculator-functions/` | Logic moved into `textInput` and `calculateFinancials` with named returns |
| `profit-calculator-error-handling/` | Returns `(value, error)` to reject inputs of zero or below; writes results to `results.txt` |

### 5. Working with packages

| Folder | Concept |
|---|---|
| `splitting-code-files-same-packages/` | Splits one `main` package across several files (`communication.go` holds the I/O helpers) |
| `exporting-importing/` | A custom `fileops` package with exported functions (`WriteFloatToFile`, `GetFloatFromFile`), imported via the module path, plus the third-party package `github.com/Pallinder/go-randomdata` |

### 6. Pointers

| Folder | Concept |
|---|---|
| `Understanding-pointers/` | `&` (address-of), `*` (dereference), passing a pointer to a function |

### 7. Structs and custom types

Collects a user's first name, last name and birthdate.

| Folder | Concept |
|---|---|
| `starting-project/` | Starting point: separate variables, no struct yet |
| `defining-struct/` | `type User struct { ... }`, struct literals, exported vs. unexported fields, `time.Now()` |
| `struct-pointer/` | Passing `&user` to a function that takes `*User`; Go dereferences struct fields automatically |
| `struct-method/` | Work in progress: the notes on methods (functions with a receiver) are written, but the code is still the same as `struct-pointer` |

### 8. Projects: notes-taking app

A small CLI that asks for a note title and content, prints the note and saves it as JSON. It brings together structs, methods, custom packages and error handling.

```bash
cd Projects/Notes-taking-app
go run .
```

| File | What it shows |
|---|---|
| `main.go` | Reads whole lines with `bufio.NewReader(os.Stdin).ReadString('\n')` (titles can contain spaces), then calls the `note` package |
| `Note/note.go` | `package note`: a `Note` struct with JSON struct tags, a `NewNote` constructor that returns `(*Note, error)`, and `Display()` / `Save()` methods with pointer receivers |

How it works:
- `NewNote` returns the error `Invalid input.` if the title or content is empty.
- `Save()` turns the title into a file name (lowercase, spaces become `_`) and writes the note with `json.Marshal` and `os.WriteFile`. For example, the title `My First Note` is saved as `my_first_note.json`.
- The saved JSON has the fields `title`, `content` and `created_at`.

The import path is the module path plus the **folder** name: the module is `github.com/notes-taking` and the package is in `Note/`, so `main.go` imports `github.com/notes-taking/Note`. The name used in code (`note.NewNote`) comes from the `package note` line, not from the folder.

## Generated / data files

| File | Produced by |
|---|---|
| `Go essentials/control-structures/writing-to-files/balance.txt` | Stored bank balance |
| `working-with-packages/*/balance.txt` | Stored bank balance for the package examples |
| `Projects/profit-calculator-error-handling/results.txt` | Last calculated EBT / profit / ratio |
| `Projects/Notes-taking-app/<note_title>.json` | One file per saved note |

## Suggested learning order

Getting started → Go essentials (variables → input → formatting → functions → control structures) → Projects → Working with packages → Pointers → Structs → Notes-taking app.
