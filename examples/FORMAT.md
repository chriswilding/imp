# Format

The Imperialism 2 saved game file format is a binary file. Every save starts
with the bytes `IBMAa`.

Everything below was checked against the example saves in this folder, and
saves changed by imp were then loaded in the game to confirm it. Only the
first four saves are described in [EXAMPLES.md](EXAMPLES.md); the rest are
before and after pairs, named for what changed between them. The tests in
`internal/save` check it all again on every build.

`imp diff OLD NEW` shows what changed between two saves, using what is
known below to name the bytes it can. It is how to check a pair of saves for
the next finding.

The game does not seem to check saves with a checksum: none was found, and
saves changed by imp load and play normally.

## Nation records

The save holds one record per nation. A record starts with a header:

| Bytes | Meaning |
| --- | --- |
| 1 | Length of the name, `n` |
| `n` | The name, such as `England` |
| 1 | `n` again |
| `n` | The name again |
| 2 | The nation's index, 16 bit little endian (France 0, England 1, Sweden 2, Holland 3, Portugal 4, Spain 5, ...) |
| 2 | `ff ff` |

The nation the human is playing has a space before its name, so its name is
stored as `" England"` with a length of 8.

## Money

Each great power's money is stored as a 32 bit little endian number, 0x52
bytes after the end of its record header. It is the amount the game shows:
$50,800 is stored as 50800.

## Resources

Each great power's resources are a contiguous block of 23 16 bit big endian
numbers.

To find the block, look for these 48 bytes (twelve 32 bit little endian
numbers: 3, 12, 16, 11, 7, 2, 4, 0, 3, 5, 1, 6) in the nation's record. They
appear once in every great power's record. The block starts 0x20C bytes after
the first of them. The distance from the money to the block grows as a game
goes on, so it cannot be used.

An earlier version of these notes found the block 0x4BD bytes before the end of
the record. That only holds early in a game: it fails on `slot0-explored.imp`.

The resource order is:
* wool
* timber
* tin
* copper
* iron ore
* coal
* cotton
* sugar cane
* tobacco
* fur
* horses
* fabric
* lumber
* paper
* bronze
* cast iron
* steel
* refined sugar
* cigars
* hats
* grain
* fish
* livestock

The forum notes this file started from listed livestock before fish; the
example saves show fish comes first.

## Map

The map is 108 tiles wide and 60 tall.

Near the start of the file, at offset 0x2C, is one byte per tile, row by row:
the nation that owns the tile (0 France, 1 England, ... 21 The Pueblo), 255 for
unowned land, or 22 and up for sea zones.

The tiles themselves are 6480 records of 40 bytes, row by row. They start
straight after a length-prefixed name (such as `Irdas`), a byte that is 0 or 1,
and the bytes `05 00 00`. Where that is moves from save to save. In each
record, bytes 21 to 24 are almost always `ff ff ff ff`.

| Byte | Meaning |
| --- | --- |
| 13 | Which nations have prospected the tile: bit 0 France, bit 1 England, bit 2 Sweden, bit 3 Holland, bit 4 Portugal, bit 5 Spain. The Old World's hills and mountains start with 0x7F. |
| 18 | Terrain. 0 is sea. 8, 9, 10 and 11 are the four terrains explorers can prospect: hills, mountains, swamp and desert. 11 is desert and Detroit's mountains are 10; which of 8 and 9 is hills and which swamp is not yet known. |
| 27 | Which nations the tile is still hidden from (drawn black): bit 0 France, bit 1 England, and so on. Exploring clears the nation's bit. |

Checked with `detroit-before-prospecting.imp` and
`detroit-after-prospecting.imp`: when an English explorer found diamonds in
Detroit, the only change to that tile was bit 1 of byte 13. So the mineral is
already in the save before anyone prospects, but where it is stored is not yet
known.

Checked with `cuzco-before-exploring.imp` and `cuzco-after-exploring.imp`:
when an English explorer uncovered tiles next to Cuzco, England's bit (bit 1)
of byte 27 was cleared on them.

## Not yet known

* Whether the game reads resources as signed numbers. Imp writes at most
  32,767 of each resource to be safe.
* Exactly how much money the game can handle. With too much, the buttons that
  raise research spending stop working. Tested in game: up to 5,368,710 works,
  and 6,710,886, 7,158,278, 8,388,607 and 10,000,000 break them. Imp writes at
  most 5,368,710.
* Where a tile's mineral is stored. Setting the prospecting bit does show the
  minerals in the game (checked by Chris); setting it on terrain explorers
  cannot prospect shows a crossed-out pick axe there.
* Whether the marker above means something. It is the same in every save seen
  so far, but if a save ever lacks it, imp stops without changing anything.
