# GUI-041: A money confirm can still name the old network when another read of it starts during the form's own read

| Field | Value |
| --- | --- |
| Severity | low |
| Status | fixed |
| Fixed by | GUI/Blue, round 6 Part C. network.js keeps the newest read's promise (`latest`); a read that a newer one overtook returns that promise, so it answers with the newest read, never the old `known`. `refresh()` still returns a promise, so every caller is unchanged, and the newest read is itself bounded by the 10 s wait. network.mjs gives every export 300 ms, turns the policy to the test node from a shell, fires focus 100 ms into Pay's own read, and expects Pay's confirm to name the test network; on the old code it named the real one. ORANGE-031 (aborting a read at the timeout) is not touched |
| Found on | main @ e54dd14 (#446; the code is from GUI-039's fix, round 3 C, with #445's timeout and #446's `soon`) |
| Component | gui/web/static/network.js (`refresh`: `if (n !== asked) return known;`); views.js (`form`: `await network.refresh()`, then `network.confirmText`) |
| Surface | local (what the user believes a payment spends) |

## Summary

`refresh()` numbers each read. When a read ends and a newer one has
started since, it drops its own answer and returns `known`, which is
the answer from before either read. The newest read's answer isn't
there yet.

A money form calls `await network.refresh()`, then builds its confirm
from `known` (`confirmText`). Say another read starts while the form's
read is running. Those come from:
- the page being shown again or getting focus (`soon`);
- a Settings change;
- a Health check;
- a job with `init` or `policy` in it.

Then the form's read finishes first and is dropped, and the confirm
opens with the old answer. It doesn't wait for the newer read.

That's GUI-039's dangerous case again. A tab that last read "test"
confirms "On the test network: these coins are worth nothing." after
another tab or a shell has made the real network current.

## Reproduction

poon-gui at e54dd14, a fresh `POON_HOME`, Playwright.

1. Tab A: Getting started, Set up a test node. The badge says test.
2. Tab B (`window.open` from tab A): Set up this node. The real network
   is now current. Close tab B.
3. In tab A, make each `poon policy export` take 300 ms, about what
   ORANGE-030 measured for a policy with 4,096 series. Every read gets
   the same delay, so neither is favoured.
4. Open Wallet, fill Pay (`ab12`, 5), and press Pay. 100 ms later the
   page gets focus (a `focus` event, as when switching away and back).
5. The confirm reads "On the test network: these coins are worth
   nothing." The badge turns to "Real network" a moment later.

With the form's read slowed and the focus read fast, the confirm is
right, because the newer answer arrives first. With equal delays, the
older read always finishes first, so the old answer is what the confirm
uses.

## Impact

Getting there needs a second read to start while Pay's own read runs:
- for a normal policy, a few tens of ms;
- 0.3 s for a very large one;
- up to the 10 s timeout if poon hangs.

It also needs the policy to have changed elsewhere since the last read.
The user still sees the command. Rated **low**: the window is narrow,
but the wrong answer points the dangerous way.

## Recommendation

- **GUI/Blue (network.js).** A dropped read should wait for the newest
  read, not return the old answer. Keep the newest read's promise
  (`latest = p`), and when `n !== asked`, return `latest`. A caller then
  always gets an answer at least as new as its own read.
- **Or (views.js).** Use the form's own result:
  - `const net = await network.refresh()`;
  - `network.confirmText(question, net)`, with `confirmText` taking the
    answer as a parameter.

  The confirm then shows the answer of a read that started after Pay
  was pressed, whatever other reads do.
- **e2e (network.mjs).** Give every `policy export` the same delay.
  Press Pay, then fire `focus` during the read, and expect the confirm
  to name the network that is current now.
