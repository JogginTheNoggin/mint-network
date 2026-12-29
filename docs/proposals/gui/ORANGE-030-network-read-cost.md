# ORANGE-030: Make reading the network cheap for a node that follows many series

| Field | Value |
| --- | --- |
| Status | GUI part accepted; Source part built (D229: `poon policy export -network`) |
| Based on | main @ 202151c |
| Area | `refresh` in gui/web/static/network.js (GUI, with a prototype); a short answer from `poon policy export` or another command (Source) |
| Effort | small |
| Decided by | Grey, round 6 Part A: the shared read per tab return is kept; the short answer is passed to Source/Grey |

## Summary

Since #422, #425 and #438 the page reads which network the node policy is on by running `poon policy export` and looking at every series' `params.test`. It runs that:

- when the page opens and when the policy choice in Settings changes;
- after a job that can change the policy (`init`, `policy …`);
- when the tab is shown **and** when it is focused (one return to the tab fires both events, so two reads);
- before every money confirm (Pay, Claim, Bounty Pay, Submit), with the form locked until the answer comes (#438).

`poon policy export` prints the whole policy, so what it costs grows with the series the node follows:

| Followed series | Printed | One read | One return to the tab (two reads) |
| --- | --- | --- | --- |
| 1 | 940 B | 10 ms | not measured |
| 64 | 36.8 KB | 8 to 11 ms | page 5 ms busy, 78 KB moved |
| 1,024 | 586 KB | 78 to 103 ms | page 23 to 28 ms busy, 1.2 MB moved |
| 4,096 | 2.35 MB | 256 to 404 ms | page 82 to 106 ms busy, 5 MB moved |

At 4,096 followed series a money form stays locked for 0.26 to 0.40 s before its confirm opens, and every return to the tab runs poon for 0.6 to 0.8 s and moves about 5 MB. With one series nothing shows.

The proposal has two parts:

1. **GUI, with a prototype:** the second event of a tab return shares the read the first one started. A tab return then makes one read, not two. The money confirm still reads on its own, so GUI-039 and GUI-040 hold.
2. **Source:** a short answer to the one question the page asks, for example `poon policy export -network`, printing `{"network":"test"}`, `"real"` or `"none"`, with Source's own reading of `params.test`. A read then costs about what it costs with one series, whatever the node follows, and the page stops reading `params.test` itself, which fits the rule that the GUI computes nothing.

## Problem

```js
document.addEventListener('visibilitychange', () => { if (!document.hidden) refresh(); });
window.addEventListener('focus', () => refresh());
```

`refresh` keeps only the newest answer, but it does not stop an earlier run: both events run poon, and the first answer is dropped. `/api/run` also buffers the whole output, and the page parses it with `JSON.parse` to read one boolean per series.

How many series a node follows is a setting (a policy can follow thousands of variable series), so this is not a made-up case: R33's measurements used 4,096.

## Measurements

The policies come from a throwaway Go test, not committed: N followed series with distinct ids (`Mints` = `PoolSize` = 1 to N of the worked example), saved with `nodepolicy.Save`. The real `poon policy export` and `poon-gui` at 202151c were used, with poon-gui in Chromium through Playwright.

`poon policy export` on the command line, three runs each: 1 series 10 ms; 64 series 17 to 27 ms (36,826 B); 1,024 series 67 to 85 ms (585,926 B); 4,096 series 345 to 404 ms (2,349,254 B). In the page, `network.refresh()` five times in a row: 8 to 11 ms, 78 to 103 ms and 256 to 363 ms for 64, 1,024 and 4,096 series.

A return to the tab, as a `visibilitychange` and a `focus` event on a quiet page, three seconds after the page settled, with the build before and the prototype:

| Followed series | Policy exports run | Moved over `/api/run` | Page busy |
| --- | --- | --- | --- |
| 64, main | 2 | 78 KB | 5 ms |
| 64, prototype | 1 | 39 KB | 3 ms |
| 1,024, main | 2 | 1,239 KB | 23 ms |
| 1,024, prototype | 1 | 619 KB | 12 ms |
| 4,096, main | 2 | 4,965 KB | 95 ms |
| 4,096, prototype | 1 | 2,482 KB | 48 ms |

The prototype halves the work of every tab return. It does not change what one read costs; that is the Source part.

The other places that run poon on a fixed rhythm did not change: the kit's `refresh` scenario is 62 requests a minute for the Node view, 4 for Getting started, 20 for Peers, the same as in Round 41. Getting started runs `poon doctor` once when it opens: 14 ms with 64 series, 47 to 53 ms with 1,024 and 145 to 167 ms with 4,096 (456 KB).

## Idea

1. **GUI:** `network.js` keeps the promise of a read that a tab event started, and the other tab event uses it while it is under way. A read started by anything else (the money confirm, a policy job, a change of policy choice) is still its own read, so nothing can answer from before it was asked.
2. **Source:** a flag with a short answer. What counts as a test network stays Source's definition; the page then shows what poon says. Until Source has it nothing changes: the page works, and costs more only for a node that follows many series.

## Cost and risk

- **GUI:** 4 lines in `network.js`. `gui/e2e/network.mjs`, `qol.mjs` and `views.mjs` pass.
- **Source:** a flag in one command, and the check it already makes over `params.test`.
- **Risk:** none to consensus. A second tab event that arrives while the first read is under way gets that read's answer. It cannot be older than the event: both events come from the same return to the tab.
- **Compatibility (White):** no API path, flag or stored key changes in the GUI part. The Source flag is new; with the default left as it is, `poon policy export`'s output and every script stay the same. A GUI that passes the new flag needs a poon that knows it: poon-gui runs its own poon code, so the two ship together.

## Prototype

On this branch: gui/web/static/network.js.

## Modularity

Nothing to challenge.

## Consensus

None.
