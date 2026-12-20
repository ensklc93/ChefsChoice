# ChefsChoice

A recipe app that helps you cook with what you already have at home. You pick the ingredients in your kitchen, and the app suggests recipes you can make now, plus recipes where you're missing only one or two ingredients.

The backend is written in Go. A React frontend will follow later.

> **Status:** early development. The app is being built step by step, one small command-line tool at a time. The first milestone (POC) is a command-line ingredient matcher.

## Project structure

```
ChefsChoice/
├── backend/                 Go module (run all go commands from here)
│   ├── go.mod
│   ├── cmd/
│   │   └── units/           command-line tool: unit converter
│   └── internal/
│       └── units/           unit parsing and conversion
└── frontend/                React app (coming later)
```

- `cmd/` holds the command-line tools. Each one is a small `main` package that uses the packages in `internal/`.
- `internal/` holds the logic. Only code inside `backend/` can import it.

## Requirements

- Go 1.27 or newer: <https://go.dev/dl/>

No other dependencies. The backend uses only the Go standard library.

## Getting started

```sh
git clone https://github.com/ensklc93/ChefsChoice.git
cd ChefsChoice/backend
```

All commands below are run from the `backend/` folder.

## Tools

### `units`: recipe unit converter

Converts recipe amounts between units of mass, volume and oven temperature.

**Usage**

```
units convert <amount> <from> <to>
units list
```

**Convert an amount**

```sh
go run ./cmd/units convert 2 cup ml
```

```
2.00 cup = 480.00 ml
```

```sh
go run ./cmd/units convert 180 c f
```

```
180.00 c = 356.00 f
```

- `<amount>` can be a whole or decimal number, such as `2` or `1.5`.
- Mass and volume amounts can't be negative. Temperatures can, for example `-10 c`.
- Unit names are not case-sensitive: `KG`, `kg` and `Kg` all work.
- Results are rounded to 2 decimals.

**List all units**

```sh
go run ./cmd/units list
```

```
mass:          g kg
volume:        ml l tsp tbsp cup
temperature:   c f
```

**Supported units**

| Category | Unit | Name | Value |
|---|---|---|---|
| Mass | `g` | gram | base unit |
| Mass | `kg` | kilogram | 1000 g |
| Volume | `ml` | millilitre | base unit |
| Volume | `l` | litre | 1000 ml |
| Volume | `tsp` | teaspoon | 5 ml |
| Volume | `tbsp` | tablespoon | 15 ml |
| Volume | `cup` | cup (US) | 240 ml |
| Temperature | `c` | degrees Celsius | |
| Temperature | `f` | degrees Fahrenheit | °F = °C × 9/5 + 32 |

You can only convert within one category. Mass to volume, for example, isn't possible.

**Errors**

Errors are printed to stderr, and the tool exits with code `1`:

```
$ go run ./cmd/units convert 1 g ml
error: unit categories are not matching

$ go run ./cmd/units convert 2 oz g
error: unknown unit "oz"

$ go run ./cmd/units convert abc g kg
error: invalid amount "abc"
```

**Build a binary (optional)**

```sh
go build ./cmd/units
./units convert 2 cup ml
```

This creates the binary `units` in the current folder (`units.exe` on Windows).

## Development

Run these from `backend/` before every commit. All three must be clean:

```sh
go test ./...    # all tests pass
go vet ./...     # no warnings
gofmt -l .       # prints nothing
```

Tests are table-driven and live next to the code they test, in `*_test.go` files.

## Roadmap

- [x] Unit converter: mass, volume and oven temperatures (`units`)
- [ ] Ingredient matcher: "make now" and "missing 1–2 ingredients" (POC)
- [ ] REST API and web frontend (Demo)
- [ ] Database with 100 recipes and step-by-step pixel-art instructions (MVP)

## License

Copyright (c) 2026 Enes Kilic. All rights reserved.
The code is public so it can be read and reviewed. It is not open source.
See [LICENSE](LICENSE).