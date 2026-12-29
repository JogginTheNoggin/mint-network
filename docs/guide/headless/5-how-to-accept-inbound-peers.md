# How to accept inbound peers (router and NAT)

## Summary

A node behind a home router works fine without any of this: it dials
out, and outbound connections carry everything. Taking connections in is
optional and helps the network. Either forward port 7733 in your router
by hand and set `advertise`, or let the node ask the router
(`port_map: auto`). Both tell the network your home's public IP address.

## Contents

- [Do you need this?](#do-you-need-this)
- [Option 1: forward the port by hand](#option-1-forward-the-port-by-hand)
- [Option 2: let the node ask the router](#option-2-let-the-node-ask-the-router)
- [Did it work?](#did-it-work)
- [What it costs in privacy](#what-it-costs-in-privacy)
- [VPNs and private networks](#vpns-and-private-networks)
- [Firewalls](#firewalls)

## Do you need this?

No. Without it your node follows, catches up and forwards like any other
node. What it lacks is inbound connections: other nodes cannot dial it,
so it is never offered to others as a contact. If you run a node on a
server with a public address, or want to help new nodes find peers, set
it up.

## Option 1: forward the port by hand

1. In your router's settings, forward TCP port 7733 to this machine's
   local address.
2. Tell the node the address others should dial:

```sh
poon init -advertise YOUR_PUBLIC_IP:7733      # on a new node
```

or add `"advertise": "YOUR_PUBLIC_IP:7733"` to the `p2p` section of
`node.json` and run `poon reload`. A host name works too, such as
`node.example.org:7733`.

## Option 2: let the node ask the router

```sh
poon init -port-map auto                      # on a new node
```

or add `"port_map": "auto"` to the `p2p` section of `node.json` and run
`poon reload`. The node asks the router by PCP, then NAT-PMP, then UPnP,
and offers the address only after it has dialled it and reached itself.
It renews the mapping every hour or so and removes it when it stops
cleanly. An `advertise` you set by hand always wins.

## Did it work?

```sh
poon doctor -o table          # the port-map line
poon status                   # port_map
```

| Result | Meaning |
| --- | --- |
| `advertised` | it works |
| `unconfirmed` | the router mapped the port but could not loop a connection back to itself (many cannot). If you know it is reachable, set `advertise` |
| `not_public` | your router's own address is private (carrier-grade NAT or a second router). No mapping can reach you; the node stays outbound only |
| `failed` | the router has PCP, NAT-PMP and UPnP off, or no gateway was found. It tries again later; after changing the router, `poon reload` tries at once |
| `skipped` | `advertise` is set, or `p2p.listen` is off |

## What it costs in privacy

An advertised address, by hand or mapped, is passed from peer to peer:

- anyone on the network learns your home's public IP address and that a
  node runs there;
- scanners can find the open port;
- a UPnP mapping the router grants only as permanent stays in the router
  if the node crashes, until its next clean stop or until you remove it.

Leave both off if that matters more to you.

## VPNs and private networks

Peer connections are not encrypted. If the link needs privacy, run the
nodes over a VPN. Inside a private mesh, list the other nodes with
`-peer` by their mesh addresses; addresses learned from other nodes must
be public unless `p2p.allow_local_peers` is on.

## Firewalls

The node listens on TCP 7733 for peers (all interfaces) and on
`127.0.0.1:7732` for your commands (this machine only). Allow 7733 in if
you want inbound peers; never open 7732. To take no inbound connections
at all, set `p2p.listen` to `"off"`.
