# imp

Imp is an Imperialism 2 saved game editor.

It can change the amount of money and/or resources you have in a saved game.

## Install

You need Go 1.24 or later (install it from https://go.dev/dl). Then, from this
folder:

```sh
go install
```

This puts an `imp` command in `$(go env GOPATH)/bin`, usually `~/go/bin`. It
works on macOS, Linux and Windows.

## Use

Imperialism 2 keeps its saves as `slot0.imp`, `slot1.imp` and so on in its install folder.
Quit to the main menu, or close the game, before editing a save.

Show the money and resources of the nation you are playing:

```sh
imp show slot0.imp
```

Change them. Only the values you name are changed. Flags go before the file
name:

```sh
imp set -money 100000 -coal 50 -iron_ore 80 slot0.imp
imp set -all_resources 99 slot0.imp
imp set -all_resources 99 -horses 10 slot0.imp   # every resource 99, horses 10
```

`imp set` changes the file in place and first copies the original to `slot0.imp.bak`.
If `slot0.imp.bak` already exists it is kept, so however many times you edit a
save, the backup is always the save as it was before imp first changed it. To
start afresh from the current save, delete the `.bak` file. Use `-o new.imp` to
write the changed game to another file instead, or `-no_backup` to skip the
copy.

Run `imp help set` for the full list of resources:
wool, timber, tin, copper, iron_ore, coal, cotton, sugar_cane, tobacco, fur, horses,
fabric, lumber, paper, bronze, cast_iron, steel, refined_sugar, cigars, hats, grain,
fish and livestock.

Reveal the minerals hidden on the map, as if your explorers had prospected
every hill, mountain, swamp and desert (the only tiles explorers can prospect):

```sh
imp reveal slot0.imp
```

Like `imp set`, this backs up the original first and takes `-o` and
`-no_backup`. Load the game afterwards and the minerals show on the map.
If you revealed a save with an older imp that marked every land tile, run it on
the `.bak` copy instead to get rid of the crossed-out pick axes.

Uncover the whole map, land and sea, as if your explorers and ships had been
everywhere:

```sh
imp explore slot0.imp
```

This also backs up the original first and takes `-o` and `-no_backup`.

Compare two saves, such as one from before something happens in the game
and one from after:

```sh
imp diff before.imp after.imp
imp diff slot0.imp.bak slot0.imp   # what imp changed
```

This prints every great power's changes in money and resources, the tiles
whose owner changed, each byte of a tile that changed (naming the nations
whose prospecting or fog of war bit changed), and then every other run of
bytes that changed, part by part, with its offset in hex in each save. It
lines the saves up even where one has bytes the other lacks, so a few
inserted bytes don't make everything after them look changed. It shows at
most 20 changes in each part; `-limit 0` shows them all. Nothing is changed.

Money can be set up to 5,368,710 and each resource up to 32,767. With more
money than that, the game's buttons that raise research spending stop working.

Only the nation you are playing can be edited. Imp finds it on its own; if it
ever cannot, `imp set`, `imp reveal` and `imp explore` take `-country England`
(or France, Sweden, Holland, Portugal or Spain) to name it.

## Develop

The command is `main.go` and the other `.go` files in this folder, with the
save format in `internal/save`. To test and lint it (install golangci-lint from
https://golangci-lint.run):

```sh
go test ./...
golangci-lint run
```

The tests read the example saves in `examples/`. The file format is described in
[`examples/FORMAT.md`](examples/FORMAT.md). To work out more of it, save the
game just before and just after the thing you want to find, and run `imp diff`
on the pair.

The linters are configured in `.golangci.yml`, and CI runs them on every pull
request. `golangci-lint fmt` formats the code.
