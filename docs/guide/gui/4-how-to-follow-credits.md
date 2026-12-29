# How to follow credits

## Summary

Your node keeps the histories of the series, pools and credits it follows,
and nothing else. By default it follows the built-in series. On **Node**
you can follow more, follow less, or follow only what your wallet needs.

## See what the node follows

On **Node**:

- **Followed series**: each series, with its name when it is built in,
  whether its supply is fixed or can grow, and its pools and credits.
- **Followed pools**: each series with its pending transactions,
  refreshed every few seconds. Each pool's numbers are on **Pools**.
- **What the node follows**: the follow list in the node policy.

## Follow more

1. In **Follow more**, fill in what to add:
   - **Series id**, with **Pools**, **Credits** or **Batches** (each batch
     whole) to follow only some of it;
   - or **Issuer id** to follow every series an issuer signs.
2. Press **Follow**. A running node starts following at once.

Tick **Replace what the series follows with these** to swap the list for
that series instead of adding to it. Tick **Only write the policy (no
reload)** to change the file without touching the running node.

## Follow less

**Follow less** takes the same fields. Press **Unfollow**. The node stops
keeping those histories.

## Follow only what your wallet needs (light mode)

On **Wallet**, **Follow only the watched credits** sets the node to follow
just the pools of the credits the wallet watches. This uses far less disk
and bandwidth, but your node then knows nothing about other pools.

## A series that can grow

Some series release more credits over time, in batches. **Series that
grow** on **Node** shows the batches that exist so far. When a new release appears, give it to
the node with **Add a release** (a file path, or pick the file).

A node can announce at most 4,096 sections (whole series and single
pools) to its peers, and batches followed by number share that budget.
If a batch would pass it, the node does not follow it, and **What the
node follows** names it with the reason. The node still weighs its pools.
To follow it, follow less elsewhere.

## After editing node.json by hand

If you changed the node policy file yourself, **Reload the node policy**
makes the running node apply it. **Followed pools** shows a notice with
**Reload now** when a change is waiting.

In the terminal: [How to follow credits (headless)](../headless/4-how-to-follow-credits.md).
