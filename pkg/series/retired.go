package series

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// retired maps JSON keys that a rename retired to the names that replaced
// them (D233: mint became credit, the old layer credit became weight).
// There is no migration: a file holding a retired key is refused or loses
// the key as before, but the message names the new key instead of
// guessing that a later version wrote the file (RED-151). Each later
// Credit-series step that renames a key adds it here.
var retired = map[string]string{
	"mints":             "credits",
	"mints_released":    "batches",
	"credits_released":  "batches",
	"mint":              "credit",
	"entry_hash_credit": "nothing: every entry hash weighs",
	// The Credit-series definition (step 2, SB 2, D235): a series is a
	// batch chain, so its size is set by batches, not a count of credits.
	"credits":           "max_batches × min_pools_per_batch × pool_size (a series is a batch chain)",
	"supply":            "supply_per_credit",
	"key_algs":          "key_algorithms",
	"max_witness":       "max_witness_size",
	"entry_hash_weight": "nothing: every entry hash weighs",
	"supply_type":       "the batch settings (min/max_pools_per_batch, max_batches, allow_issuer)",
	"part_size":         "min_pools_per_batch and max_pools_per_batch",
	"max_parts":         "max_batches",
	"variable_hash":     "hash",
	"part":              "batch",
	"parts_released":    "batches",
}

// RetiredKey says whether key is a JSON key a rename retired, and gives
// the key that replaced it.
func RetiredKey(key string) (string, bool) {
	n, ok := retired[key]
	return n, ok
}

// RetiredKeys lists the retired keys, sorted.
func RetiredKeys() []string {
	out := make([]string, 0, len(retired))
	for k := range retired {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// RetiredNote is the text for a retired key: an old name from before the
// renames, and its new name.
func RetiredNote(key string) string {
	n, _ := RetiredKey(key)
	return fmt.Sprintf("%q is an old name from before the Credit-series changes (D233, D235); it is now %s", key, quoteKey(n))
}

var unknownField = regexp.MustCompile(`^json: unknown field "(.*)"$`)

// unknownKeyErr is the error for err, an unknown-field error from a
// decoder that refuses unknown fields, in object what ("" or "release: ").
func unknownKeyErr(what string, err error) error {
	if m := unknownField.FindStringSubmatch(err.Error()); m != nil {
		if _, ok := RetiredKey(m[1]); ok {
			return fmt.Errorf("%w: %s%s", ErrUnknownKey, what, RetiredNote(m[1]))
		}
	}
	return fmt.Errorf("%w: %s%v", ErrUnknownKey, what, err)
}

// isUnknownField says err is a decoder's unknown-field error.
func isUnknownField(err error) bool {
	return strings.HasPrefix(err.Error(), "json: unknown field")
}

// quoteKey quotes a key name, and leaves a phrase as it is.
func quoteKey(n string) string {
	if strings.ContainsAny(n, " ×(:") {
		return n
	}
	return fmt.Sprintf("%q", n)
}
