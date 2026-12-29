# BLUE-116: fixed findings read fixed in their files and the index

| Field | Value |
| --- | --- |
| Fixes | RED-238 (records only) |
| Branch | `claude/project-thread-lvcoq8` (PR against `main`) |
| Base | `main` @ `33a435f` (Source round 106 Part A, CO-13 final check, D628) |
| Decisions | D629 |
| Merge | After Black confirms milestone 2 (CO-13): a commit to `main` before then restarts the final check |

## Summary

1. **RED-233** (BLUE-111, #1106, D618) and **RED-234** (BLUE-112, #1112, D620): `Status: fixed`, `Fixed by` and a `Resolution` section in each file; their index rows read fixed.
2. Found while checking the rest of the index: **RED-235** (BLUE-113, #1119, D622) and **RED-236** (BLUE-114, #1125, D624) read "open" in their files though their index rows say fixed. Both files now read fixed, with the same `Fixed by` as their rows and a `Resolution` section.
3. **RED-122**'s index row linked `RED-122-the-old-poon-...md`, which is not there (the file keeps its pre-rename name); the row now links the file.

No code changes.

## Tests

- `cli.TestBlue116FindingsIndexMatchesItsFiles` (new, Red's "test to keep"): for every row of `security/source/findings/README.md`, the linked file is there; the file's `Status` and the row's last column agree on whether the finding is open; and a finding named in `security/source/fixes/README.md`'s Fixes column reads open in neither. With the records changes reverted it fails 7 times: RED-122's missing file, RED-233 and RED-234 named by BLUE-111 and BLUE-112 but open, and RED-235 and RED-236 open in their files only. GUI's findings use another layout and are left to GUI.
