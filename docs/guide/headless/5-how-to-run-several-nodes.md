# How to run several nodes

## Summary

Run more than one node, on one machine (for testing, or one per series)
or on several machines (for a home server and a laptop, or a small
network of your own). Each node needs its own node policy, its own
command port and its own peer port, and nodes on one machine need
`allow_local_peers` to find each other.

## Contents

- [Two nodes on one machine](#two-nodes-on-one-machine)
- [Nodes on different machines](#nodes-on-different-machines)
- [A private test network](#a-private-test-network)
- [Your own address registry](#your-own-address-registry)

## Two nodes on one machine

```sh
poon init -policy second -listen 127.0.0.1:7742 -p2p :7743 -peer 127.0.0.1:7733
poon node -policy second                  # in its own terminal
poon peers -policy second -o table        # the first node, connected
```

`init` makes the new policy current, so give the first node's commands
`-policy default` from then on (or `poon policy use default`). A listed
peer such as `127.0.0.1:7733` is always dialled, but a node ignores
loopback and private addresses it only hears about. For nodes on one
machine or one home network to find each other by themselves, set
`"allow_local_peers": true` in each policy's `p2p` section.

For a completely separate data folder instead, use `-root DIR` (or
`POON_HOME`) on every command, or `-dir DIR` to name the data folder
directly.

## Nodes on different machines

On each machine, list the others as peers by an address it can reach:

```sh
poon init -peer 192.168.1.20:7733 -peer 192.168.1.21:7733
```

On a home network these are private addresses, so also set
`"allow_local_peers": true` in `p2p` if you want the nodes to learn of
each other through one another. For machines in different places, see
[How to accept inbound peers](5-how-to-accept-inbound-peers.md).

Each node keeps its own copy of the histories and checks everything; none
trusts another. Your wallet can use any of them: copy `wallet.json` (or
restore the seed) on the machine you pay from.

## A private test network

`poon init -example` follows a tiny test series (8 credits of 100 units in
pools of 4), so grinding takes no time and you can try payments, double
spends and switches safely:

```sh
poon init -policy test-a -example -listen 127.0.0.1:7801 -p2p :7802
poon init -policy test-b -example -listen 127.0.0.1:7811 -p2p :7812 -peer 127.0.0.1:7802
```

Set `allow_local_peers` in both, start both with `poon node -policy
NAME`, and use `-policy NAME` on every command. `poon demo` runs a whole
payment, double spend and recovery with in-process nodes, if you just
want to watch it happen.

## Your own address registry

A registry is a JSON list of node addresses that new nodes read to find
first peers. It can be a file on a web server or a local file:

```sh
poon init -registry https://example.org/poon-peers.json
```

Nodes read it on start and every hour (`p2p.registry_seconds`). The
format is in [the registry module](../../modules/registry.md).
