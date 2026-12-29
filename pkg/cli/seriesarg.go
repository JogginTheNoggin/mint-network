package cli

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// Short names for -series (GREEN-069's follow-up, GREEN-070). A series id
// is 64 hex digits, but the tables print it as abcd1234..wxyz and the
// built-in series have names (default, testnet, testnet-quick). Every
// command but init and sim, whose -series is a file (or, for sim, a name), takes any of these for an
// id: a built-in name, the table's short form, or a start of at least 8
// hex digits that names one series the node policy lists. A value that
// names none is passed on as given, so the command's own error stands.

// builtinSeriesIDs maps each built-in series' name to its id.
var builtinSeriesIDs = map[string]string{
	rpc.BuiltinDefault:      series.ReserveID,
	rpc.BuiltinTestnet:      series.TestnetID,
	rpc.BuiltinQuickTestnet: series.QuickTestnetID,
}

// minSeriesPrefix is the fewest hex digits a start of an id may have.
const minSeriesPrefix = 8

// expandSeriesArgs returns args with each -series value written as full
// ids. Commands whose -series is not a series id are left alone.
func expandSeriesArgs(args []string) ([]string, error) {
	if len(args) == 0 || args[0] == "init" || args[0] == "sim" {
		// init's -series is a file; sim's is a name or a file (D223).
		return args, nil
	}
	var known []string // loaded on first need
	loaded := false
	out := append([]string(nil), args...)
	for i := 1; i < len(out); i++ {
		a := out[i]
		if a == "--" {
			break
		}
		name, val, hasVal := strings.Cut(strings.TrimLeft(a, "-"), "=")
		if !strings.HasPrefix(a, "-") || name != "series" {
			continue
		}
		at := i
		if !hasVal {
			if i+1 >= len(out) {
				break
			}
			at, val = i+1, out[i+1]
			i++
		}
		var parts []string
		for _, v := range strings.Split(val, ",") {
			if !loaded {
				known, loaded = policySeriesIDs(args), true
			}
			id, err := expandSeriesID(strings.TrimSpace(v), known)
			if err != nil {
				return nil, err
			}
			parts = append(parts, id)
		}
		joined := strings.Join(parts, ",")
		if at == i && hasVal {
			out[at] = "-series=" + joined
		} else {
			out[at] = joined
		}
	}
	return out, nil
}

// expandSeriesID returns the full id v names, or v as given.
func expandSeriesID(v string, known []string) (string, error) {
	if v == "" || (len(v) == 64 && isHex(v)) {
		return v, nil
	}
	if id, ok := builtinSeriesIDs[strings.ToLower(v)]; ok {
		return id, nil
	}
	head, tail := strings.ToLower(v), ""
	if h, t, ok := strings.Cut(head, ".."); ok {
		head, tail = h, t
	}
	if len(head) < minSeriesPrefix || !isHex(head) || (tail != "" && !isHex(tail)) {
		return v, nil
	}
	candidates := append([]string(nil), known...)
	for _, id := range builtinSeriesIDs {
		candidates = append(candidates, id)
	}
	var match string
	for _, id := range candidates {
		if strings.HasPrefix(id, head) && strings.HasSuffix(id, tail) && id != match {
			if match != "" {
				return "", fmt.Errorf("-series %s names more than one series (%s and %s); give more of the id", v, match[:12], id[:12])
			}
			match = id
		}
	}
	if match == "" {
		return v, nil
	}
	return match, nil
}

// policySeriesIDs lists the ids of the series in the node policy that
// args' -root, -policy and -dir point to (or the defaults), or none when
// it does not load.
func policySeriesIDs(args []string) []string {
	root, name, dir := defaultRoot(), "", ""
	for i := 1; i < len(args); i++ {
		flagName, val, hasVal := strings.Cut(strings.TrimLeft(args[i], "-"), "=")
		if !strings.HasPrefix(args[i], "-") {
			continue
		}
		if !hasVal && i+1 < len(args) && (flagName == "root" || flagName == "policy" || flagName == "dir") {
			val = args[i+1]
		}
		switch flagName {
		case "root":
			root = val
		case "policy":
			name = val
		case "dir":
			dir = val
		}
	}
	w := &where{root: &root, name: &name, dir: &dir}
	p, err := nodepolicy.Load(filepath.Join(w.resolve(), nodepolicy.FileName))
	if err != nil {
		return nil
	}
	var ids []string
	for _, si := range p.Series {
		if s, err := series.New(si.Params); err == nil {
			ids = append(ids, s.ID().String())
		}
	}
	return ids
}

// seriesChoices names the series a -series may pick, for an error that
// asks for one: each built-in one by name, any other by the first 8 hex
// digits of its id, which -series takes (GREEN-070).
func seriesChoices(ids []hash.Hash) string {
	var names []string
	for _, id := range ids {
		if b := rpc.Builtin(id); b != "" {
			names = append(names, b)
		} else {
			names = append(names, id.String()[:minSeriesPrefix])
		}
	}
	return "-series " + strings.Join(names, " or -series ")
}
