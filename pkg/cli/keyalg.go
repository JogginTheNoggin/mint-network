package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// algHelp is the help of every -alg flag that picks a key's algorithm
// (D217).
const algHelp = "the key's algorithm: its id in the series' key options (0, the default, is the first) or its name; -alg list shows the options, -alg info ID one of them; neither makes a key"

// keyOption is one of a series' key options as tools show it: its id is
// its position in the series' allowed algorithms in alphabetical order
// (policy.KeyOptions). The algorithm's number in the bytes is never
// shown, so there is one number to know.
type keyOption struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	QuantumSafe bool   `json:"quantum_safe"`
	PublicKey   int    `json:"public_key_bytes"`
	Signature   int    `json:"signature_bytes"`
}

func keyOptionsOf(s *series.Series) []keyOption {
	var out []keyOption
	for i, a := range policy.KeyOptions(s.Params().KeyAlgs) {
		out = append(out, keyOption{i, a.Name(), policy.IsQuantumSafe(a.ID()), a.PublicKeySize(), a.SignatureSize()})
	}
	return out
}

// algByName looks an algorithm up by name only: tools take no algorithm
// numbers, which a key option's id would be mistaken for (D217).
func algByName(v string) (policy.AlgID, error) {
	if id, ok := policy.Default().AlgByName(v); ok {
		return id, nil
	}
	return 0, fmt.Errorf("unknown key algorithm %q (poon crypto lists them)", v)
}

// pickAlg returns the algorithm -alg names for a key of series s: an id
// in the series' key options, a name the series allows, or, when v is
// empty, option 0. A value the series does not allow is refused, so no
// key is made for it. With s nil (a series not known here) only a name
// is taken.
func pickAlg(v string, s *series.Series) (policy.AlgID, error) {
	v = strings.TrimSpace(v)
	if s == nil {
		if v == "" || isDigits(v) {
			return 0, errors.New("the series is not known here, so it has no key options to pick from; give -alg as a name (poon crypto lists them)")
		}
		return algByName(v)
	}
	opts := policy.KeyOptions(s.Params().KeyAlgs)
	if len(opts) == 0 {
		return 0, fmt.Errorf("series %s allows no key algorithm this build knows", s.ID().Short())
	}
	if v == "" {
		return opts[0].ID(), nil
	}
	if isDigits(v) {
		n, err := strconv.Atoi(v)
		if err != nil || n >= len(opts) {
			return 0, fmt.Errorf("series %s has key options 0 to %d, not %s (-alg list shows them)", s.ID().Short(), len(opts)-1, v)
		}
		return opts[n].ID(), nil
	}
	id, err := algByName(v)
	if err != nil {
		return 0, fmt.Errorf("%w; -alg list shows the series' options", err)
	}
	if !s.AllowsKeyAlg(id) {
		return 0, fmt.Errorf("series %s does not allow %s (-alg list shows its options)", s.ID().Short(), v)
	}
	return id, nil
}

// pickSeedAlg is pickAlg for a seed or key the user gives, which made a
// key under one algorithm already: with no -alg it is taken only when the
// series' option 0 is Ed25519, the one a seed is restored with by default
// everywhere; any other option 0 depends on the series the node policy
// names, so the same seed would give another key and address there, and
// -alg must say which (RED-132).
func pickSeedAlg(v string, s *series.Series) (policy.AlgID, error) {
	id, err := pickAlg(v, s)
	if err != nil || strings.TrimSpace(v) != "" || id == policy.AlgEd25519 {
		return id, err
	}
	return 0, fmt.Errorf("give -alg with the algorithm the key was made with: with none, series %s would use its option 0, %s, and the same seed gives another key and address under each algorithm (-alg list shows the options)", s.ID().Short(), algName(id))
}

func isDigits(v string) bool {
	if v == "" {
		return false
	}
	for _, c := range v {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

// algQuery answers -alg list and -alg info ID, which print a series' key
// options and make no key. done reports that v was one of them. The id of
// info is in v ("info 1", "info=1", "info:1") or, failing that, the first
// of args.
func algQuery(out io.Writer, v string, args []string, s *series.Series) (done bool, err error) {
	v = strings.TrimSpace(v)
	word, rest, _ := strings.Cut(v, " ")
	if i := strings.IndexAny(v, "=:"); i >= 0 && (word == v) {
		word, rest = v[:i], v[i+1:]
	}
	if word != "list" && word != "info" {
		return false, nil
	}
	if s == nil {
		return true, errors.New("the series is not known here, so it has no key options to list; name a series the node policy knows with -series")
	}
	opts := keyOptionsOf(s)
	if word == "list" {
		if rest != "" {
			return true, errors.New("-alg list takes no id; use -alg info ID")
		}
		return true, writeJSON(out, struct {
			Series  string      `json:"series"`
			Options []keyOption `json:"key_options"`
		}{s.ID().String(), opts})
	}
	rest = strings.TrimSpace(rest)
	if rest == "" && len(args) > 0 {
		rest = args[0]
	}
	if rest == "" {
		return true, errors.New("-alg info needs an id or name: -alg info 1")
	}
	id, err := pickAlg(rest, s)
	if err != nil {
		return true, err
	}
	for _, o := range opts {
		if a, _ := policy.Default().AlgByName(o.Name); a == id {
			return true, writeJSON(out, struct {
				Series string `json:"series"`
				keyOption
			}{s.ID().String(), o})
		}
	}
	return true, fmt.Errorf("no option %s", rest)
}

// keySeries returns the series a key is for: series id when the node
// policy (or the built-in default series) has it; else the policy's only
// series; else, with no series in a readable policy, the built-in
// default series. More than one series and no id is an error, as each
// series numbers its own options. A series id not known here gives nil.
func keySeries(w *where, id string) (*series.Series, error) {
	if w == nil {
		w = defaultWhere()
	}
	s, _, err := keySeriesAll(w, id)
	return s, err
}

// keySeriesAll is keySeries that also returns every series of the node
// policy. Only a node policy that does not exist is no policy: one that
// exists and does not load is an error naming the file, unless id names
// the built-in default series, so a key is never made from the default
// series' options for a node that follows another (RED-133).
func keySeriesAll(w *where, id string) (*series.Series, []*series.Series, error) {
	if w == nil {
		w = defaultWhere()
	}
	def, err := series.New(series.Reserve())
	if err != nil {
		return nil, nil, err
	}
	if id != "" && def.ID().String() == id {
		return def, nil, nil
	}
	var all []*series.Series
	path := filepath.Join(w.resolve(), nodepolicy.FileName)
	p, err := nodepolicy.Load(path)
	switch {
	case err == nil:
		accepted, _ := p.Accepted()
		for _, a := range accepted {
			all = append(all, a.Series)
		}
	case errors.Is(err, fs.ErrNotExist):
	default:
		return nil, nil, fmt.Errorf("the node policy %s does not load, so its series' key options are not known (fix it, or name the built-in default series with -series): %w", path, err)
	}
	if id != "" {
		for _, s := range all {
			if s.ID().String() == id {
				return s, all, nil
			}
		}
		return nil, all, nil
	}
	switch len(all) {
	case 0:
		return def, all, nil
	case 1:
		return all[0], all, nil
	}
	ids := make([]hash.Hash, len(all))
	for i, s := range all {
		ids[i] = s.ID()
	}
	return nil, all, fmt.Errorf("the node policy has %d series, each with its own key options; name one with %s", len(all), seriesChoices(ids))
}

// defaultWhere is the data directory a command with no -root, -policy or
// -dir uses.
func defaultWhere() *where {
	root, name, dir := defaultRoot(), "", ""
	return &where{root: &root, name: &name, dir: &dir}
}

// keySeriesFor is keySeries for a command whose -alg is alg: a name
// needs no series, so more than one series is no error then, when at
// least one of them allows the name; a name none of them allows is
// refused before any key is made (RED-134).
func keySeriesFor(w *where, id, alg string) (*series.Series, error) {
	s, all, err := keySeriesAll(w, id)
	if err == nil || len(all) < 2 || alg == "" || isDigits(alg) || isAlgQuery(alg) {
		return s, err
	}
	a, aerr := algByName(strings.TrimSpace(alg))
	if aerr != nil {
		return nil, aerr
	}
	for _, x := range all {
		if x.AllowsKeyAlg(a) {
			return nil, nil
		}
	}
	return nil, fmt.Errorf("none of the node policy's %d series allows %s; -series ID -alg list shows a series' options", len(all), alg)
}

// isAlgQuery reports whether -alg asks for list or info.
func isAlgQuery(alg string) bool {
	return strings.HasPrefix(alg, "list") || strings.HasPrefix(alg, "info")
}
