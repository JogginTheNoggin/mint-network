# pkg/brand

## Summary

The project's name as the software shows and writes it, in one place, so
a later rename is one change here (D192). Nothing in it is consensus: no
hash, id or signature covers these strings.

## API

Constants only, no types: the tool's name and the names the help text,
messages and file names are built from. Strings that must never follow a
rename stay written out where they are used, with a comment pointing
here: the RPC hello proof label (`pkg/rpc`), the protocol's `PoON-`
labels (wallet keys, hashes, snapshots) and every byte form and wire
layout (D76, D186).

## Guarantees

Changing a name here changes only what people read. It never changes an
id, a hash, a signature or a byte on the wire.
