# How to choose what your node follows

## Summary

Your node keeps histories only for what it follows: whole series, some
pools, some credits, or every series an issuer publishes. Following less
uses less disk, memory and bandwidth. `poon follow` and `poon unfollow`
change it while the node runs; `poon wallet follow` follows just what
your wallet watches.

## Contents

- [See what is followed](#see-what-is-followed)
- [Follow less](#follow-less)
- [Follow more](#follow-more)
- [Follow only what your wallet needs (light mode)](#follow-only-what-your-wallet-needs-light-mode)
- [Follow another series](#follow-another-series)
- [Follow an issuer](#follow-an-issuer)

## See what is followed

```sh
poon follow
```

With no flags it shows what `node.json` follows and what the running node
follows now. `poon pools -o table` lists every followed pool with its
first and last credit, tip, height and weight.

## Follow less

```sh
poon unfollow -series SERIES_ID -pool 0,1,2
poon unfollow -series SERIES_ID -credit 40
```

A running node applies the change at once. The pools' data stays on disk,
so following them again later replays it quickly.

To follow exactly a set of pools, in one step:

```sh
poon follow -series SERIES_ID -pool 0,7 -replace
```

## Follow more

```sh
poon follow -series SERIES_ID -pool 3
poon follow -series SERIES_ID -credit 100     # the pool that holds credit 100
poon follow -series SERIES_ID               # the whole series
```

A newly followed pool is fetched from peers.

`-no-reload` changes `node.json` only, for the next start. With the node
stopped, `poon follow` always edits `node.json`.

## Follow only what your wallet needs (light mode)

```sh
poon wallet watch -serial 5
poon wallet follow
```

`wallet follow` rewrites the node policy to follow only the pools of the
credits the wallet watches. The node is still a full node for those pools:
it checks everything itself. Run it again after you watch more credits.

## Follow another series

A series is a JSON file of its rules (its issuer or the website publishes
it). Check it, then add it:

```sh
poon series info series.json                # its id, supply and pools
poon init -series series.json -policy other # a new node policy for it
```

or, to add it to the current node policy, add its rules to the `series`
list in `node.json` (as `{"params": ...}`, the file's contents), then
`poon follow -series SERIES_ID`. (`poon init -series series.json -force`
also works, but it rewrites every other setting of the policy too.) To keep one node per series, see
[How to run several nodes](5-how-to-run-several-nodes.md).

A series larger than the node's limits is refused with the setting to
raise; see [`series_ceiling`](6-reference-settings.md#top-level).

## Follow an issuer

Some series are published by an issuer, who signs them. To follow every
series an issuer publishes:

```sh
poon follow -issuer ISSUER_ADDRESS
```

`issuers` in `node.json` says which issuers' series the node accepts
(`"any": true` by default).
