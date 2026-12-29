# ORANGE-034: The Node view's follow list reads every followed pool

| Field | Value |
| --- | --- |
| Status | triaged GUI R25 A (GUI Grey): backlog; P1 passed to the Source lead as a Source cost, P2 is GUI backlog GB-24 and waits on P1 |
| Based on | main @ d8c858f (GUI R24 Part A, #1150); milestone start ebccacb |
| Area | Source: `poon follow` with no change (pkg/cli/view.go `followCmd`, `rpc.FollowReply`). GUI: the Node view's "What the node follows" panel (`gui/web/static/views/node.js`, `followView`) |
| Effort | small (Source P1), small (GUI P2) |
| Labels | backlog (Source first); found in the GUI Credit-series only milestone's last round; not a regression (CO-12d halved it: the base printed 112.5 MB) |
| Decided by | GUI Grey, then the Source lead for P1 (a Source cost, as ORANGE-017, 021, 029, 030 and 033) |

## Summary

With ORANGE-033 answered by CO-12d (D621), the Node view's 5 s refresh
and `poon doctor` are small at any number of followed series. What is
left is one read each time the Node view opens: the "What the node
follows" panel runs plain `poon follow`, which prints the follow rules
and then one row for every followed pool. A test series follows 1,024
pools, so at 256 followed series (262,144 pools) it prints 49.9 MB and
takes 1.6 s, and its `poon` run peaks at 310 MB inside poon-gui. The
panel draws only the rules and a count ("262144 pools followed"), and
draws the pools only when that fold is opened; the Pools view already
pages the same pools 500 at a time (`poon pools -limit`, GC-04).

Proposed: let `poon follow` print the rules and a per-series count (or
take `-limit`, as `poon pools` does) so the Node view's opening read is
a few KB (P1, Source), then let the panel use it and link its pools to
the Pools view (P2, GUI). Nothing the node follows, and nothing the
panel shows on opening, changes.

## Measurements

Cloud container, 4 cores; each build on a home made by its own `poon
init` with N test series (`series new -testnet`), its node running.
Times from `t.py` (wall time, printed bytes, the `poon` run's peak RSS).

| Read at 256 followed series | Time | Prints | Peak of the `poon` run |
| --- | --- | --- | --- |
| `poon follow` (Node view, once per opening) | 1,638 to 1,664 ms | 49.9 MB (256 rules, 262,144 pool rows) | 310 to 320 MB |
| `poon follow` on the base ebccacb (each pool row also had tip, height, weight and counts) | 3,127 to 3,970 ms | 112.5 MB | 715 to 782 MB |
| `poon series followed` (Node view and Pools screen) | 17 ms | 267 KB | 20 MB |
| `poon status` (Node view, every 5 s) | 10 to 19 ms | 30 KB | 17 MB |
| `poon doctor -o json` (Health check, Getting started) | 22 to 31 ms | 1.5 KB | 21 MB |

The Node view held open for 30 s at 256 series (`nodeview.mjs`, two runs
alternately): poon-gui uses 1.9 to 2.5 CPU-s and peaks at 480 to 538 MB,
against 25 to 27 MB on the start page and the Pools screen. The 5 s
`status` refresh is 6 runs of 30 KB, so nearly all of the peak is the one
`follow` read: its output is held by the job, sent to the page, parsed,
and kept in the page as the raw fold.

## Proposal

- **P1 (Source).** `poon follow` with no change prints the follow rules
  and, per series, how many pools it follows (or takes `-limit N` and says
  how many it left out, as `poon pools` does since D506). The full list
  stays one flag or one `poon pools` away. White: the `follow` JSON is a
  printed shape the GUI reads (`followView`), so it changes only as an
  added field or flag.
- **P2 (GUI, after P1).** The panel asks for the short form, shows the
  count as now, and opens the pools on the Pools view (already the credit
  path, 500 rows at a time) instead of drawing 262,144 rows in a fold.

A GUI-only choice without P1 is to make the panel run when it is opened
(`start: false`, as the old Each pool panel did). That changes what the
Node view shows on opening, so it is GUI Grey's call, not this proposal's.

## Not changed

No consensus, wire or stored form. No node behaviour: what is followed,
announced and kept is the same. At one followed series `poon follow` is a
few KB and nothing changes for a person following the default series.
