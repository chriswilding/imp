# imp (Go version)

This is a Go port of the Rust editor in the folder above. It does the same
things, takes the same commands and flags, and writes byte-for-byte the same
saves. It uses only the Go standard library.

## Install

You need Go 1.24 or later. From this folder:

```sh
go install ./cmd/imp
```

This puts an `imp` command in `$(go env GOPATH)/bin`, usually `~/go/bin`.
Or build a binary here with `go build ./cmd/imp`.

## Use

The commands are the same as the Rust version's (see the main README):

```sh
imp show slot0.imp
imp set slot0.imp --money 100000 --coal 50 --iron-ore 80
imp set slot0.imp --all-resources 99
imp reveal slot0.imp
imp explore slot0.imp
```

Run `imp COMMAND --help` for every option. Flags can come before or after the
file name.

## Code

- `save/save.go` reads and edits a save: finding the nations, the treasury,
  the warehouse and the map tiles. The comments describe the file format.
- `cmd/imp/main.go` is the command line.

## Develop

```sh
go test ./...
```

The tests read the example saves in `../examples/`.
