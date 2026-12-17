# imp

Imp is an Imperialism 2 saved game editor.

It can change the amount of money and/or resources you have in a saved game.

There are two versions that do the same things: one in Rust and one in Go.
See [The Go version](#the-go-version) below for the Go one.

## Install

You need Rust (install it from https://rustup.rs). Then, from this folder:

```sh
cargo install --path .
```

This puts an `imp` command in `~/.cargo/bin`. It works on macOS, Linux and Windows.

## Use

Imperialism 2 keeps its saves as `slot0.imp`, `slot1.imp` and so on in its install folder.
Quit to the main menu, or close the game, before editing a save.

Show the money and resources of the nation you are playing:

```sh
imp show slot0.imp
```

Change them. Only the values you name are changed:

```sh
imp set slot0.imp --money 100000 --coal 50 --iron-ore 80
imp set slot0.imp --all-resources 99
imp set slot0.imp --all-resources 99 --horses 10   # every resource 99, horses 10
```

`imp set` changes the file in place and first copies the original to `slot0.imp.bak`.
Use `--output new.imp` to write the changed game to another file instead,
or `--no-backup` to skip the copy.

Run `imp set --help` for the full list of resources:
wool, timber, tin, copper, iron-ore, coal, cotton, sugar-cane, tobacco, fur, horses,
fabric, lumber, paper, bronze, cast-iron, steel, refined-sugar, cigars, hats, grain,
fish and livestock.

Reveal the minerals hidden on the map, as if your explorers had prospected
every hill, mountain, swamp and desert (the only tiles explorers can prospect):

```sh
imp reveal slot0.imp
```

Like `imp set`, this backs up the original first and takes `--output` and
`--no-backup`. Load the game afterwards and the minerals show on the map.
If you revealed a save with an older imp that marked every land tile, run it on
the `.bak` copy instead to get rid of the crossed-out pick axes.

Uncover the whole map, land and sea, as if your explorers and ships had been
everywhere:

```sh
imp explore slot0.imp
```

This also backs up the original first and takes `--output` and `--no-backup`.

Money can be set up to 5,368,710 and each resource up to 32,767. With more
money than that, the game's buttons that raise research spending stop working.

Only the nation you are playing can be edited. Imp finds it on its own; if it
ever cannot, name it with `--country England` (or France, Sweden, Holland,
Portugal or Spain).

## Develop

```sh
cargo test
```

The tests read the example saves in `examples/`. The file format is described in
[`examples/FORMAT.md`](examples/FORMAT.md).

## The Go version

The Go version is `main.go` and the other `.go` files in this folder, with the
save format in `internal/save`. It writes exactly the same saves as the Rust
version. You need Go 1.24 or later. From this folder:

```sh
go install
```

This puts `imp` in `$(go env GOPATH)/bin`, usually `~/go/bin`.

Its flags use single dashes and underscores, and go before the file name:

```sh
imp show slot0.imp
imp set -money 100000 -coal 50 -iron_ore 80 slot0.imp
imp set -all_resources 99 -horses 10 slot0.imp
imp reveal slot0.imp
imp explore slot0.imp
```

Use `-o new.imp` to write the changed game to another file, or `-no_backup` to
skip the `.bak` copy. Run `imp help set` for every flag.

To test and lint it (install golangci-lint from https://golangci-lint.run):

```sh
go test ./...
golangci-lint run
```

The linters are configured in `.golangci.yml`, and CI runs them on every pull
request. `golangci-lint fmt` formats the code.
