# imp, in Go

A Go version of the Imperialism 2 save editor in the folder above. It reads
and writes saves exactly as the Rust version does, and uses only the
standard library.

## Install

You need Go 1.24 or later. From this folder:

```sh
go install ./cmd/imp
```

This puts `imp` in `$(go env GOPATH)/bin`, usually `~/go/bin`.

## Use

Flags go before the file name, as with any Go command:

```sh
imp show slot0.imp
imp set -money 100000 -coal 50 -iron-ore 80 slot0.imp
imp set -all-resources 99 -horses 10 slot0.imp
imp reveal slot0.imp
imp explore slot0.imp
```

`set`, `reveal` and `explore` change the file in place and first copy the
original to `slot0.imp.bak`. Use `-o new.imp` to write somewhere else, or
`-no-backup` to skip the copy. Run `imp COMMAND -h` for every flag.

## Package

Package `save` (`go doc ./save`) reads and changes saves:

```go
g, err := save.Parse(data)
n, err := g.Player()
n.SetMoney(100_000)
n.SetStock(save.Coal, 50)
m, err := g.Map()
m.Explore(n)
os.WriteFile(path, g.Bytes(), 0o644)
```

## Develop

```sh
go test ./...
```

The tests read the example saves in `../examples/`.
