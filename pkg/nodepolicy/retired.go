package nodepolicy

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// followUnknown refuses a follow entry in the node.json raw that holds a
// key this release does not know (RED-150). Load cannot keep a key inside
// a list entry, and a follow entry left with fewer keys names more: one
// with only its series follows the whole series. So an entry written with
// a retired name, such as "mints" before the renames (D233), or a
// narrowing key from another release, would load as a wider follow, and
// the next save would make that the file's content. It fails closed
// instead, naming the entry and the key.
func followUnknown(raw []byte) error {
	var top map[string]json.RawMessage
	if json.Unmarshal(raw, &top) != nil {
		return nil // the decoder has already said what is wrong
	}
	pf, ff := jsonFields(reflect.TypeFor[Policy]()), jsonFields(reflect.TypeFor[Follow]())
	for _, k := range sortedKeys(top) {
		v := top[k]
		if _, name, ok := fieldFor(pf, k); !ok || name != "follow" {
			continue
		}
		var entries []json.RawMessage
		if json.Unmarshal(v, &entries) != nil {
			continue
		}
		for i, e := range entries {
			var m map[string]json.RawMessage
			if json.Unmarshal(e, &m) != nil {
				continue
			}
			for _, key := range sortedKeys(m) {
				if _, _, ok := fieldFor(ff, key); ok {
					continue
				}
				if _, old := series.RetiredKey(key); old {
					return fmt.Errorf("%w: follow[%d]: %s; refused rather than read as following more than the entry names", ErrInvalid, i, series.RetiredNote(key))
				}
				return fmt.Errorf("%w: follow[%d]: a key this release does not know, %q; refused rather than read as following more than the entry names (from another version?)", ErrInvalid, i, key)
			}
		}
	}
	return nil
}

// Retired splits paths, dotted setting paths such as follow[0].mints,
// into those whose last key a rename retired, each with its new name, and
// the rest (RED-151), so a warning names an old key as old rather than as
// one a later release wrote.
func Retired(paths []string) (old, other []string) {
	for _, p := range paths {
		key := p
		if i := strings.LastIndexByte(key, '.'); i >= 0 {
			key = key[i+1:]
		}
		key, _, _ = strings.Cut(key, " ") // "x (over 64 KiB)"
		if n, ok := series.RetiredKey(key); ok {
			old = append(old, p+" (now "+n+")")
			continue
		}
		other = append(other, p)
	}
	return old, other
}

var unknownField = regexp.MustCompile(`^json: unknown field "(.*)"$`)

// retiredErr explains a decoder's unknown-field error: for a key a rename
// retired it adds the new name; for any other key it says this release
// does not know it (W-62; worded for any unknown key, removed or later,
// D596, RED-225). A bundle stays format 1 and strict (D582): a new key
// needs no format bump, only this refusal, which names the key.
func retiredErr(err error) error {
	if m := unknownField.FindStringSubmatch(err.Error()); m != nil {
		if _, ok := series.RetiredKey(m[1]); ok {
			return fmt.Errorf("%v: %s", err, series.RetiredNote(m[1]))
		}
		return fmt.Errorf("%v: %s", err, NewerKeyHint)
	}
	return err
}

// NewerKeyHint ends the refusal of a bundle that sets a key this build
// does not know (W-62). It names no cause: the key may be one this
// release removed, one a later release added, or a misspelling (RED-225,
// the lead's ruling under D596; no list of removed keys).
const NewerKeyHint = "a setting this release does not know (from another release, or misspelt): remove it, or export the bundle again without it"
