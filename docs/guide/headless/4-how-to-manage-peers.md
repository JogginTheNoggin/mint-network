# How to manage peers

## Summary

Your node finds and ranks peers by itself. You can give it first peers
or a registry, add, label, remove and dial peers by hand, block or time
out bad ones, and see what the node has recorded about each address.

Needs: a running node (except for `poon init`).

## Contents

- [Give the node somewhere to start](#give-the-node-somewhere-to-start)
- [See your peers](#see-your-peers)
- [Add, label, remove and dial a peer](#add-label-remove-and-dial-a-peer)
- [Block or time out a peer](#block-or-time-out-a-peer)
- [What the node recorded about an address](#what-the-node-recorded-about-an-address)
- [Sharing peer lists and block lists](#sharing-peer-lists-and-block-lists)
- [How the node chooses peers](#how-the-node-chooses-peers)

## Give the node somewhere to start

A new node needs at least one way in. Either name peers or a registry
(a published list of nodes) when you set it up:

```sh
poon init -peer 203.0.113.5:7733 -registry https://example.org/peers.json
```

or, on a node set up already:

```sh
poon peer add 203.0.113.5:7733 -keep          # -keep also lists it in node.json
```

After that, the node asks its peers for more and remembers what it
learns in `peers.json`, so it finds them again after a restart.

## See your peers

```sh
poon peers -o table
```

shows the connected peers and the peer book: every address the node
knows, its category for each scope (`priority`, `backup`,
`candidate`, `unlisted`) and its points. Filter with `-category
priority,backup`, `-label TEXT` or `-addr TEXT`. `poon peers -counts`
gives only the totals, with the peers per release and per feature.
`features` is what your node tells peers it can do, and `claimed_features`
what each peer says it can do, such as `entry-weights` and
`layers-by-arrival`, which help a node catch up on layers faster.

## Add, label, remove and dial a peer

```sh
poon peer add ADDR -label "Sam's node"      # into the book as a candidate
poon peer label ADDR -label "office"
poon peer connect ADDR                       # dial it now
poon peer remove ADDR                        # out of the book and node.json
```

`ADDR` is `host:port`, such as `203.0.113.5:7733` or
`node.example.org:7733`.

## Block or time out a peer

The node does this by itself when a peer sends invalid data or floods
it. To do it by hand:

```sh
poon peer timeout ADDR -seconds 600          # refuse it for 10 minutes
poon peer block ADDR                         # for a day (the default)
poon peer block ADDR -seconds -1             # until you unblock it
poon peer block ADDR -range                  # its whole network range
poon peer unblock ADDR
poon peer clear ADDR -what flags             # forget its offences
poon tracking -blocked                       # every blocked address
poon tracking -timed-out
```

## What the node recorded about an address

```sh
poon tracking -o table                       # every address and its status
poon tracking 203.0.113.5                    # one address: flags, measures, points
poon peer template ADDR -template detailed   # record more about it
```

Templates are `basic`, `standard` and `detailed`. Nothing the tracker
records is sent to other nodes.

## Sharing peer lists and block lists

```sh
poon peers export -out peers.json                         # the whole book, labels and blocks
poon peers export -category priority,backup -out good.json
poon peers export -category blocked -out blocklist.json
poon peers import good.json                               # shows what it would add
poon peers import good.json -apply                        # adds them
poon peers import blocklist.json -blocks -apply           # and takes the blocks
```

An import only adds; it never removes or unblocks anything. Imported
addresses are dialled when the node is short of peers (`poon peer
connect -imported` does it now). An export holds your labels, so read it
before you share it.

## How the node chooses peers

For each scope, the node keeps a few **priority** peers it relies
on and a few **backup** peers ready, and swaps them as their points
change. Points come from what each peer does: answering pings, delivering
new items first, answering requests. It dials addresses it hears about
itself and checks what they follow before relying on them, and limits
how many addresses it takes from one network range. The slots and limits
are in [the settings reference](6-reference-settings.md#p2p-peers).
