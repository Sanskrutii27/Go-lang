# Learning Go

A step-by-step collection of small Go programs written while learning the language. Folders are numbered in learning order, and each sub-folder covers one concept, from "Hello, Go!" up to interfaces, generics, arrays and slices. Most examples build on the one before, so the same programs (an investment calculator, a "Go Bank" CLI, a user/struct example and a notes app) come back with new features as each topic is added.

## Prerequisites

- **Go 1.27+**. Most `go.mod` files declare `go 1.27.4`; the `06-Interfaces` examples declare `go 1.21.2`. Check with `go version`.

## Running an example

Almost every example is its own Go module with a single `main` package. To run one, change into its folder and use `go run .`:

```bash
cd "02-Go essentials/03-user-inputs"
go run .
```

Some folder names contain spaces, so put the path in quotes.

Notes:
- `01-Getting started/` and `05-structs-customTypes/03-struct-constructor/` have no `go.mod`, so run the file directly, e.g. `go run "01-Getting started/app.go"`.
- The bank examples that read `balance.txt` must be run **from their own folder**, because they open the file by relative path. If the file is missing they stop with a panic.
- The notes/todo examples (`Projects/Notes-taking-app`, `06-Interfaces/*`) save JSON files in the folder you run them from.
- `03-working-with-packages/01-exporting-importing` uses a third-party package. Run `go mod tidy` (or `go get github.com/Pallinder/go-randomdata`) once before running it.
- `06-Interfaces/02-finishing-interface-preparations` has only the `note` and `todo` packages, no `main.go`, so it cannot be run on its own.
- `06-Interfaces/04-embedded-interfaces/todo/` contains a stray `main.go` (`package main`) next to `todo.go` (`package todo`). Two packages in one folder fail to build, so remove or move that file before running this example.

## Repository layout

```
.
├── 01-Getting started/                     # Hello world
├── 02-Go essentials/                       # Control flow, formatting, functions, input, variables
│   ├── 01-control-structures/
│   │   ├── if-else-statements/
│   │   ├── for-loops/
│   │   ├── infinite-for-loop/
│   │   ├── switch-case/
│   │   └── writing-to-files/
│   ├── 02-formatting-floats-in-strings/
│   ├── 03-functions/
│   │   ├── Functions-one/
│   │   └── function-two/
│   ├── 03-user-inputs/
│   ├── 04-variable-declaration-method-one/
│   ├── 05-variable-declaration-method-three/
│   └── 06-variable-declaration-method-two/
├── 03-working-with-packages/               # Multi-file programs and custom packages
│   ├── 01-exporting-importing/
│   │   └── fileops/
│   └── 02-splitting-code-files-same-packages/
├── 04-understanding-pointers/              # Pointers and dereferencing
├── 05-structs-customTypes/                 # Structs, methods, constructors, embedding
│   ├── 01-defining-struct/
│   ├── 02-starting-project/
│   ├── 03-struct-constructor/
│   ├── 04-struct-embading/
│   │   └── user/
│   ├── 05-struct-method/
│   ├── 06-struct-packages/
│   │   └── user/
│   └── 07-struct-pointer/
├── 06-Interfaces/                          # Interfaces, `any`, type switches, generics
│   ├── 01-starting-project/
│   ├── 02-finishing-interface-preparations/
│   ├── 03-creating-a-first-interface/
│   ├── 04-embedded-interfaces/
│   ├── 05-special-any-value-interface/
│   ├── 06-working-with-type-switches/
│   ├── 07-extracting-type-information/
│   └── 08-introducing-generics/
│       ├── 01-starting-project/
│       └── 02-understanding-generics/
├── 07-arrays-slices-maps/                  # Arrays and slices
│   ├── 01-working-with-arrays/
│   ├── 02-selecting-parts-with-slices/
│   ├── 03-more-ways-of-selecting/
│   └── 04-diving-deeper-into-slices/
└── Projects/                               # Profit calculator exercises and a notes app
    ├── Profit-Calculator/
    ├── profit-calculator-functions/
    ├── profit-calculator-error-handling/
    └── Notes-taking-app/
        └── Note/                           # `note` package: Note struct, methods, JSON save
```

## What each example covers

### 01. Getting started

| Folder | Concept |
|---|---|
| `01-Getting started/` | The smallest Go program: `package main`, `import "fmt"`, `func main()` |

### 02. Go essentials

#### `01-control-structures/` ("Go Bank" CLI)

A small banking menu: check balance, deposit, withdraw, exit.

| Folder | Concept |
|---|---|
| `if-else-statements/` | `if` / `else if` / `else`, input validation |
| `for-loops/` | Classic `for i := 0; i < n; i++` loop |
| `infinite-for-loop/` | `for { }` with `break` to exit |
| `switch-case/` | `switch` / `case` / `default`; `return` to leave the loop, because `break` only exits the `switch` |
| `writing-to-files/` | Saving the balance with `os.WriteFile` and loading it with `os.ReadFile`, `strconv.ParseFloat`, `errors.New`, `panic` |

#### Investment calculator

Each of these computes the future value of an investment (`amount × (1 + rate/100)^years`). Later versions also adjust it for 2.5% inflation.

| Folder | Concept |
|---|---|
| `02-formatting-floats-in-strings/` | `fmt.Sprintf` / `Printf` with `%.1f` to format floats |
| `03-functions/Functions-one/` | Custom functions, package-level `const`, returning multiple values |
| `03-functions/function-two/` | Named return values and a bare `return` |
| `03-user-inputs/` | Reading user input with `fmt.Scan(&variable)` |
| `04-variable-declaration-method-one/` | `var name type = value`, `math.Pow` |
| `05-variable-declaration-method-three/` | `const`, combining `var` and `:=`, inflation-adjusted value |
| `06-variable-declaration-method-two/` | Declaring several variables at once with `:=` and type inference |

> The folder numbers here don't follow the order the concepts build on. To learn from simplest to most complex, go: variable declaration one → two → three → user inputs → formatting floats → functions → control structures.

### 03. Working with packages

| Folder | Concept |
|---|---|
| `01-exporting-importing/` | A custom `fileops` package with exported functions (`WriteFloatToFile`, `GetFloatFromFile`), imported via the module path, plus the third-party package `github.com/Pallinder/go-randomdata` |
| `02-splitting-code-files-same-packages/` | Splits one `main` package across several files (`communication.go` holds the I/O helpers) |

### 04. Pointers

| Folder | Concept |
|---|---|
| `04-understanding-pointers/` | `&` (address-of), `*` (dereference), passing a pointer to a function |

### 05. Structs and custom types

Collects a user's first name, last name and birthdate.

| Folder | Concept |
|---|---|
| `01-defining-struct/` | `type User struct { ... }`, struct literals, exported vs. unexported fields, `time.Now()` |
| `02-starting-project/` | Starting point: separate variables, no struct yet |
| `03-struct-constructor/` | A `newUser(...) (*user, error)` constructor that validates input and returns a pointer |
| `04-struct-embading/` | Struct embedding: `Admin` embeds `User`, so it gets `User`'s methods; `NewAdmin` constructor |
| `05-struct-method/` | Methods (functions with a receiver): `outputUserDetails()` and `clearUserDetails()` with pointer receivers so they can change the struct |
| `06-struct-packages/` | Moves the struct into its own `user` package: exported `User`, `NewUser`, `OutputUserDetails`, `ClearUserName`, with unexported fields |
| `07-struct-pointer/` | Passing `&user` to a function that takes `*User`; Go dereferences struct fields automatically |

> To learn from simplest to most complex, go: starting project → defining struct → struct pointer → struct method → struct constructor → struct packages → struct embedding.

### 06. Interfaces and generics

Builds on the notes app, adding a `todo` package next to `note`. Both have `Display()` and `Save()` methods.

| Folder | Concept |
|---|---|
| `01-starting-project/` | Notes app with a `note` package (`note.New`, `Display`, `Save`) |
| `02-finishing-interface-preparations/` | Adds a `todo` package (`Todo` struct saved to `todo.json`); packages only |
| `03-creating-a-first-interface/` | `type saver interface { Save() error }` and a `saveData(data saver)` function that works for both notes and todos |
| `04-embedded-interfaces/` | Combining interfaces: `outputtable` embeds `displayer` and `saver` |
| `05-special-any-value-interface/` | `interface{}` (`any`) parameter that accepts values of any type |
| `06-working-with-type-switches/` | `switch value.(type)` to branch on the dynamic type |
| `07-extracting-type-information/` | Type assertions with the comma-ok form: `v, ok := value.(int)` |
| `08-introducing-generics/01-starting-project/` | An `add` function written with `interface{}` and type assertions (the problem generics solve) |
| `08-introducing-generics/02-understanding-generics/` | Generic function `add[T int \| string \| float64](a, b T) T` |

### 07. Arrays, slices and maps

Uses a list of product names and prices.

| Folder | Concept |
|---|---|
| `01-working-with-arrays/` | Fixed-size arrays `[4]float64{...}`, setting and reading elements by index |
| `02-selecting-parts-with-slices/` | Slicing an array: `prices[1:3]` (start included, end excluded) |
| `03-more-ways-of-selecting/` | Omitting bounds (`prices[:3]`) and slicing a slice |
| `04-diving-deeper-into-slices/` | Work in progress: placeholder `main` only |

### Projects: profit calculator

Takes revenue, expenses and tax rate as input and calculates EBT, profit and the EBT/profit ratio.

| Folder | Concept |
|---|---|
| `Profit-Calculator/` | First version, all in `main` |
| `profit-calculator-functions/` | Logic moved into `textInput` and `calculateFinancials` with named returns |
| `profit-calculator-error-handling/` | Returns `(value, error)` to reject inputs of zero or below; writes results to `results.txt` |

### Projects: notes-taking app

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
| `02-Go essentials/01-control-structures/writing-to-files/balance.txt` | Stored bank balance |
| `03-working-with-packages/*/balance.txt` | Stored bank balance for the package examples |
| `Projects/profit-calculator-error-handling/results.txt` | Last calculated EBT / profit / ratio |
| `Projects/Notes-taking-app/<note_title>.json` | One file per saved note |
| `06-Interfaces/*/<note_title>.json`, `todo.json` | Notes and todos saved by the interface examples |

## Suggested learning order

01 Getting started → 02 Go essentials → Projects: profit calculator → 03 Working with packages → 04 Pointers → 05 Structs → Projects: notes-taking app → 06 Interfaces and generics → 07 Arrays and slices.
