# Format

The Imperialism 2 saved game file format is a binary file. Every save starts
with the bytes `IBMAa`.

Everything below was checked against the four example saves described in
[EXAMPLES.md](EXAMPLES.md). The tests in `tests/examples.rs` check it again on
every build.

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

The player's money is stored as a 32 bit little endian number, 0x52 bytes after
the end of the record header. It is the amount the game shows: $50,800 is
stored as 50800.

## Resources

Resources are a contiguous block of 23 16 bit big endian numbers.

To find the block, look for the 12 bytes `ff 0f 00 00 00 00 80 3f 01 00 00 00`
in the player's record, straight after which the next nation's record header
starts. The block starts 0x4BD bytes before the end of those 12 bytes. The
distance from the money to the block is not fixed, so it cannot be used.

Computer nations also have those 12 bytes, but other data follows them and
their records are laid out differently, so this only finds the player's
resources.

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

## Not yet known

* Whether the game reads money and resources as signed numbers. Imp writes at
  most 2,147,483,647 money and 32,767 of each resource to be safe.
* Whether the game checks the save with a checksum. None was found, and the
  edited saves have not yet been loaded in the game.
