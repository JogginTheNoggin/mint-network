# pkg/plain

## Summary

Decides which text may reach a terminal as it is (RED-053, RED-061,
D158). Every check of text from a file or a peer uses it, so a label, a
setting and a table cell refuse and escape the same characters.

## API

No types. `Unsafe(r)` reports a rune that must not reach a terminal as
it is (control and format characters, line and paragraph separators, and
the replacement for bytes that were not UTF-8; an ASCII fast path,
ORANGE-036). `Text(s)` reports whether a string is
UTF-8 with none. `Safe(s)` returns the string with each unsafe rune as its
Go escape, and bytes that are not UTF-8 as `\x` escapes.

## Guarantees

The same characters are refused or escaped everywhere text from outside
is shown. Tests: `plain_test.go`, and `orange036_test.go`, which checks
the ASCII fast path against the Unicode tables.
