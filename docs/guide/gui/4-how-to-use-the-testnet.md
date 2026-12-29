# How to use the testnet

## Summary

The testnet is a network for trying everything with coins that are
worth nothing. It runs the same software and the same rules as the real
network, but its series is marked as a test series, so nothing done
there can ever count on the real network. Alpha releases run on it.

A test node has its own node policy, named `testnet`, and its own ports
(7734 on this machine, 7735 for peers), so it can run beside a real node
on the same machine.

## 1. Set up a test node

The quick way:

1. Open **Getting started**.
2. Press **Set up a test node**.
3. If a real node is already set up on this machine, it stays the one
   the screens show, and the step offers **Use the test node in these
   screens**. Press it to switch. **Settings**, **Node policy**,
   switches back: empty for the real node, `testnet` for the test node.
4. Press **Start the node**.

With every option (peers, registries, ports):

1. Open **Node**, **Write a node policy**.
2. Tick **A test node**. To also follow the quick test series, tick
   **Also follow the quick test series**: it has low floors and every key
   type, so a laptop claims and pays in seconds.
3. To reach other test nodes, fill in **Peers** with `host:7735`.
4. Press **Write policy**.

**Replace the settings of an existing policy** keeps a copy of the old
settings beside the new ones, and the reply says what they held. A test
node never replaces a real node's settings.

**Health check** on **Node** names the network a node policy is for.

## 2. Claim and pay test coins

Everything works as it does on the real network: see
[How to claim a credit](5-how-to-claim-a-credit.md),
[How to receive](3-how-to-receive.md) and [How to send](3-how-to-send.md).

- The testnet's floors are the real network's, so building an entry and
  adding layers take as long as they would there. On the quick test
  series each step takes a second or so.
- **Layer tries** on **Pools and payments** take `auto`: enough tries for
  about a 98% chance of a layer at the series' floor.
- When the test node follows two series, the **Series** fields take a
  name, `testnet` or `testnet-quick`, or the first 8 or more digits of a
  series' id.
- **Key algorithm** fields suggest the series' key types, each with its
  number and whether it is quantum-safe. With none chosen, a new key
  takes the first. A seed you give needs the type it was made with when
  that first type is not `ed25519`, as on the quick test series.

## 3. Try your own series

**Series and keys**, **New series parameters**: tick **A test series**.
The rules you fill in are used, and the rest take the quick test
series' values. Save it as a file, then give it to **Write a node
policy** with **A test node** ticked: a test node follows only test
series.

The headless guide's page has the same steps as commands:
[How to use the testnet](../headless/4-how-to-use-the-testnet.md).
