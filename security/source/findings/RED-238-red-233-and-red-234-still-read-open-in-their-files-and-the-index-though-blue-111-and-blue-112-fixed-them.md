# RED-238: RED-233 and RED-234 still read "open" in their files and the index, though BLUE-111 and BLUE-112 fixed them

| Field | Value |
| --- | --- |
| Severity | Low (records only). No code, no fork. The security record says two fixed findings are open, so a reader of `security/source/findings/README.md` at the milestone's end counts two open findings that are not |
| Label (triage) | **In-round** (proposed), but **after Black confirms CO-13**: any commit to `main` before then restarts the final check (D628), so this waits for the next commit Grey makes after confirmation. Grey decides |
| Status | fixed |
| Fixed by | BLUE-116 (#1138, D629), merged after Black confirmed milestone 2 (#1140) |
| Found | Source Round 106 Part B (milestone 2 full sweep), on `main` 33a435f (D628) |
| Area | `security/source/findings/RED-233-...md` and `RED-234-...md` (table `Status`, `Fixed by`; no `Resolution` section); `security/source/findings/README.md` rows RED-233 and RED-234 (last column) |
| For Black | Nothing: records |
| Tested | By reading, and by running both fixes again on 33a435f. RED-233's scratch PoC (three rival claims of 100 outputs on a claimed credit): `PreverifyTx` about 4.8 ms off the lock, then `TakeTx` 76 to 93 µs under it, refused as already claimed (head acade76 was about 7 ms under the lock). RED-234: `poon -h`, `filter.md` and `poon.md` list only `filter.Kinds`, and `engine.Grind`'s keep fields are gone (D620) |

## What is wrong

- RED-233 was fixed by BLUE-111 (D618, #1106, merged in R101 A). Its file still has `Status: open` and an empty `Fixed by`, with no `Resolution` section, and its README row ends "open".
- RED-234 was fixed by BLUE-112 (D620, #1112). Its file and its README row are the same: open, with no fixer named.
- Every other finding of this milestone (RED-229 to RED-232, RED-235 to RED-237) names its fix. These two were missed when Blue's PRs landed.

## Suggested fix (Red does not implement)

After Black confirms milestone 2, in the next commit to `main`:

- **RED-233:** set `Status: fixed` and `Fixed by: BLUE-111 (D618)`, and add a `Resolution` section (option 2: a claim's witnesses are verified off the lock from `tx.ClaimOwners`; test `engine.TestBlue111RivalClaimIsVerifiedOffTheLock`).
- **RED-234:** set `Status: fixed` and `Fixed by: BLUE-112 (D620)`, and add a `Resolution` section.
- **README:** set both rows' last column to "fixed (BLUE-111)" and "fixed (BLUE-112)".

## Test to keep

- No `README.md` row of a finding whose file says `fixed` reads "open", and the reverse. A small check in `docs_test` could compare each index row's status with its file's `Status` line.
