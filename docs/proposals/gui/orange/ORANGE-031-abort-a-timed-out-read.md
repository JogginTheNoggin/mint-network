# ORANGE-031: Abort a network read that timed out, so it stops holding a connection

| Field | Value |
| --- | --- |
| Status | accepted |
| Based on | main @ e54dd14 |
| Area | `refresh` in gui/web/static/network.js and `run` in gui/web/static/api.js (GUI) |
| Effort | small |
| Decided by | Grey, after round 6: the prototype is kept as built |

## Summary

#445 made a read of the network give up after 10 s, so a poon that never answers `policy export` no longer leaves a money form locked. It gives up on the answer, but the request stays open. The browser allows six connections at a time to poon-gui, so after six such reads the page cannot reach poon at all.

With `poon policy export` held open for good, as a poon that hangs would hold it:

| Returns to the tab (10.5 s apart) | Reads held open | A `poon version` call from the page |
| --- | --- | --- |
| 3 | 4 | 6 ms |
| 6 | 6 | no answer in 30 s |
| 9 | 6 | no answer in 30 s |

With the prototype, which aborts the request at the timeout, none is held after any return and the same call takes 4 to 6 ms every time.

The change is 8 lines: `api.run` takes an optional abort signal, and `refresh` aborts its request when the timer fires. poon-gui already cancels a command when its client goes away (`run` in gui/server/server.go), so the abort also stops the poon run.

## Problem

```js
const wait = new Promise((_, no) => { timer = setTimeout(() => { late = true; no(new Error('timeout')); }, READ_WAIT); });
const r = await Promise.race([api.run(['policy', 'export', ...where.flags()]), wait]).finally(() => clearTimeout(timer));
```

`Promise.race` stops waiting for `api.run`, but the `fetch` behind it goes on. Every read that times out leaves one request open, for as long as poon takes, and the page starts a read on each tab return, each change of Settings' policy choice and each money confirm. ORANGE-010 found the same limit before: each open event stream held one of the six connections, and the page stopped answering after about two minutes.

How likely is a read that never answers? Not often: `poon policy export` reads a file. It could happen with a policy file on a stalled network drive, or a machine that is struggling. The cost when it does is the whole page, not one panel, and the 10 s timer exists for exactly this case.

## Measurements

The proxy is a throwaway Node script, not committed. It sits between Chromium and the real `poon-gui` at e54dd14, forwards everything, and never answers a `POST /api/run` for `policy export`. The page does a tab return (a `visibilitychange` and a `focus` event) every 10.5 s, just past the 10 s timeout, and the script counts the reads held open at the proxy and times a `poon version` call from the page (30 s limit).

| Build | Returns | Reads held | `poon version` |
| --- | --- | --- | --- |
| main | 3, 6, 9 | 4, 6, 6 | 6 ms, no answer, no answer |
| prototype | 3, 6, 9 | 0, 0, 0 | 6 ms, 4 ms, 5 ms |

The held count is 4 after three returns because the page also reads when it opens and when the proxy first answers. The timer itself costs nothing: a read with 4,096 followed series takes 256 to 363 ms with and without it, and the kit's rows did not move (see the Round 6 note in the README).

## Idea

1. `api.run(args, { signal })` passes the signal to `fetch`.
2. `refresh` creates an `AbortController` and aborts it when `READ_WAIT` passes, after setting `late`. The `AbortError` is handled by the catch that is already there.

No other caller changes. A longer-running job (`api.start`) is not a read of this kind and is left as it is.

## Cost and risk

- 8 lines in two files. `gui/e2e/network.mjs`, `qol.mjs` and `views.mjs` pass with the prototype, including the test that holds the read and waits for the timeout.
- **Risk:** none to consensus. After an abort poon-gui cancels the `policy export`, which only reads a file.
- **Compatibility (White):** no API path, flag or stored key changes. `api.run` keeps its old calls.

## Prototype

On this branch: gui/web/static/api.js and gui/web/static/network.js.

## Modularity

Nothing to challenge: the abort lives in `refresh`, beside the timer it belongs to.

## Consensus

None.
