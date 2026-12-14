# Format

The Imperialism 2 saved game file format is a binary file.

The user's money is stored as a 32 bit little endian number.

Resources are a contiguous block of 16 bit big endian numbers.

The resource order is:
* wool
* timber
* Tin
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
* livestock
* fish

> [!WARNING]
> All of the above needs to be verified. Once it has been verified this warning should be removed.
