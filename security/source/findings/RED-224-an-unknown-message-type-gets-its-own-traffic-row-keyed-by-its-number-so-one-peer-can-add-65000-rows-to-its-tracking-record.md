# RED-224: an unknown message type gets its own traffic row, keyed by its number, so one peer can add 65,000 rows to its tracking record

| Field | Value |
| --- | --- |
| Severity | Low. Only for addresses tracked at `detailed` (opt-in: no group uses it by default). No fork and nothing taken or selected changes |
| Label (triage) | **Backlog** (proposed). It is older than this round. CO-02 makes it more relevant: about 40 type numbers move to the unknown path. Grey decides |
| Status | open |
| Fixed by | |
| Found | Source Round 89 Part B, on `main` 646cd55 (while checking CO-02's "removed types answer as unknown" path) |
| Area | `pkg/p2p/peer.go` (`dispatch`: `h.tr.Message(p.key, m.Type.String(), size, now)` runs before the unknown-type return), `pkg/wire/wire.go` (`Type.String` gives `type(N)` for an unknown N), `pkg/tracking/tracking.go` (`Message`: one `TrafficCount` per distinct name in `record.Traffic`, no cap, saved by `Save`) |
| For Black | Node policy only (what the node counts about a peer) |
| Tested | Yes, in the scratchpad (not committed). A Detailed tracker given one message of each type 100 to 65,535 from one address holds 65,436 traffic rows, and the record is 2,606,943 bytes of JSON. Run time 0.1 s |

## What is wrong

`dispatch` counts every message read in the tracker's traffic table under `m.Type.String()` before it decides the type is unknown and ignores it. For an unknown type that name is `type(N)`, so each distinct number gets its own row. A peer can send one frame of each of up to 65,535 numbers, at no cost because unknown types are never an offence. That puts about 2.6 MB in the record of its address, in memory and in the tracking file on every save. Another address (another IPv6 address, or loopback ports when `LoopbackAsOne` is off) gets another 2.6 MB.

This applies only where traffic is counted (the `detailed` template, set per group or address by the operator). After CO-02, 14, 19, 11 to 13, 20 to 28 and 40 to 54 all take this path.

## Suggested fix (Red does not implement)

- Count every type `typeNames` does not know under one name, `unknown`, in `Tracker.Message` (or in `dispatch` before the call). Known types keep their own rows, so the table has at most one row per known type plus one.
- Optionally, count unknown messages and bytes against the request budget so a flood of them costs the peer something. That is a behaviour change, so it would need its own note.

## Test to keep

- A Detailed tracker given one message of each type 0 to 65,535 holds at most `len(typeNames) + 1` traffic rows for that address.

## Resolution

