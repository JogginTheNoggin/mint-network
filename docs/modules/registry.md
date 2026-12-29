# pkg/registry

## Summary

Reads address registries: public lists of node addresses for credit
policies, where a node with no connections finds its first candidates (the
design's "Address Registries"). The design leaves the format open; this
package defines a provisional one (decision D44). Everything read is a
candidate only: the node checks each address with a follow request before
peering with it.

## Format

```json
{
  "format": 1,
  "nodes": [
    {"addr": "203.0.113.5:7733", "follows": ["<issuer hex>/<series hex>/*/*"]}
  ]
}
```

`follows` uses the text form of `wire.Section`: issuer, series id, pool id
and serial, hashes in full hex, `*` for a wildcard from the right. Entries
with a bad address or no readable section are skipped. A document is at
most 1 MiB.

## Batch file (S7-10, D353)

The address format above is unchanged. A registry may name a separate,
optional batch file in a `batches` key, relative to its own location or
absolute:

```json
{"format": 1, "batches": "batches.json", "nodes": [...]}
```

A reader that does not know the key (a node from before D353) still reads
every address. The batch file lists issuer releases in the JSON form
`poon batch sign` prints:

```json
{"format": 1, "releases": [{"...": "..."}]}
```

Batches are read only from the batch file, never from the registry
document. A release that does not decode is skipped. A batch file is at
most 4 MiB, and at most 4,096 releases are read from it. A registry read
over http or https may name only an http or https batch file, so a
registry on the web never makes a node open a local file; one read from a
file may name a path relative to its own folder. Everything read is
unchecked: a node checks each release in full, as one from a peer, before
it takes it (S7-09, node policy `batch_sources.registry`).

A file location (a file registry, a batch file it names, an issuer site)
must be a regular file: it is opened without blocking and checked on the
opened file, so a FIFO or device is refused at once (`ErrNotRegular`,
RED-207). The batch file's format number is `BatchFormat`, which moves
separately from the registry's `Format` (W-60). `Fetch` never looks at
`batches`, and `FetchRegistry` reports a location it refuses in
`Registry.BatchErr` while keeping every entry (W-59, D354).

## API

- `Fetch(ctx, client, location)`: an http or https URL, or a file path
  (with or without `file://`). The client decides where it may connect:
  the node's (`p2p`, `registryClient`) refuses an address that is not
  public, after name resolution and on every redirect, unless the policy
  allows local peers (RED-043, D150).
- `Parse(data)`, `Encode(entries)` (for publishing a registry),
  `ErrFormat`.
- `FetchRegistry(ctx, client, location)`: the entries and the batch file
  location, resolved by `Resolve(location, ref)` (`ErrBatchLocation` for
  one a registry may not name). `FetchBatches`, `ParseBatches`,
  `EncodeBatches` and `EncodeWithBatches` read and write the batch file.

## Not yet decided

The design leaves open whether registries are signed by their maintainer
and how the default list of registry locations is updated. There is no
default list yet: there is no project registry until release (milestone
8), so a node finds first peers only from its node policy's `peers` and
`registries`.

## Types

Every exported type, with the first sentence of its doc comment (step 9, S9-18, D453). When a type is added, renamed or removed, change its row here.

| Type | What it is |
| --- | --- |
| `Entry` | Entry is one listed node. |
| `Registry` | Registry is a registry document read in full: its entries, and the location of its batch file, resolved against the registry's own, or "" when it names none or names one this node will not open. |
