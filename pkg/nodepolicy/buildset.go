package nodepolicy

import (
	"fmt"
	"slices"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
)

// BuildChange changes the building choices (D367) by poon policy build,
// through a running node or in node.json (S9-03, D480). Each field that
// is set replaces that choice and the others stay as they are. Rivals ""
// puts the default rule back; For replaces the whole list, and an empty
// list builds for everything followed again.
type BuildChange struct {
	Off             *bool       `json:"off,omitempty"`
	NoCreditEntries *bool       `json:"no_credit_entries,omitempty"`
	NoPoolEntries   *bool       `json:"no_pool_entries,omitempty"`
	Rivals          *string     `json:"rivals,omitempty"`
	For             *[]BuildFor `json:"for,omitempty"`
}

// Empty reports whether c changes nothing.
func (c BuildChange) Empty() bool {
	return c.Off == nil && c.NoCreditEntries == nil && c.NoPoolEntries == nil && c.Rivals == nil && c.For == nil
}

// ChangeBuild applies c to p's building choices, checked whole as a load
// checks them, and refuses a rivals rule this release does not know and a
// section over MaxKeptBytes compacted; on an error p is unchanged. It
// reports whether anything changed.
func (p *Policy) ChangeBuild(c BuildChange) (bool, error) {
	b := p.Build
	b.For = slices.Clone(b.For)
	if c.Off != nil {
		b.Off = *c.Off
	}
	if c.NoCreditEntries != nil {
		b.NoCreditEntries = *c.NoCreditEntries
	}
	if c.NoPoolEntries != nil {
		b.NoPoolEntries = *c.NoPoolEntries
	}
	if c.Rivals != nil {
		// Only a rule this release knows is written, though a load takes
		// a newer release's (W-66, D586).
		if _, err := creditpool.ParseRule(*c.Rivals); err != nil {
			return false, fmt.Errorf("%w: build: rivals %q: it takes transactions, weight or first-seen", ErrInvalid, *c.Rivals)
		}
		b.Rivals = *c.Rivals
		if b.Rivals == string(creditpool.RuleTransactions) {
			b.Rivals = "" // the default, kept as node.json leaves it out
		}
	}
	if c.For != nil {
		b.For = slices.Clone(*c.For)
		if len(b.For) == 0 {
			b.For = nil
		}
	}
	if err := b.validate(); err != nil {
		return false, fmt.Errorf("%w: build: %v", ErrInvalid, err)
	}
	// Never write a section an older release would drop (W-65, D585).
	if err := b.checkSize(); err != nil {
		return false, fmt.Errorf("%w: build: %v", ErrInvalid, err)
	}
	changed := !buildEqual(p.Build, b)
	p.Build = b
	return changed, nil
}

func buildEqual(a, b Build) bool {
	if a.Off != b.Off || a.NoCreditEntries != b.NoCreditEntries || a.NoPoolEntries != b.NoPoolEntries || a.Rivals != b.Rivals || len(a.For) != len(b.For) {
		return false
	}
	for i := range a.For {
		if a.For[i].Series != b.For[i].Series || !slices.Equal(a.For[i].Pools, b.For[i].Pools) || !slices.Equal(a.For[i].Credits, b.For[i].Credits) {
			return false
		}
	}
	return true
}

// BuildView is the building choices with every one spelled out, its
// default included, and the bounds each takes, so a front end shows them
// on a node whose node.json has no build section and offers only what a
// change takes (G9-13).
type BuildView struct {
	Off             bool `json:"off"`
	NoCreditEntries bool `json:"no_credit_entries"`
	NoPoolEntries   bool `json:"no_pool_entries"`
	// Rivals is the rule in use; RivalRules every rule it takes, the
	// default first.
	Rivals     string   `json:"rivals"`
	RivalRules []string `json:"rival_rules"`
	// For lists what the node builds for; empty: everything it follows.
	For []BuildFor `json:"for"`
	// MaxFor bounds For, MaxList each entry's pools and credits.
	MaxFor  int `json:"max_for"`
	MaxList int `json:"max_list"`
}

// BuildView returns p's building choices as a BuildView.
func (p Policy) BuildView() BuildView {
	v := BuildView{Off: p.Build.Off, NoCreditEntries: p.Build.NoCreditEntries, NoPoolEntries: p.Build.NoPoolEntries,
		Rivals: string(p.Build.Rule()), For: slices.Clone(p.Build.For), MaxFor: MaxBuildScopes, MaxList: MaxBuildList}
	for _, r := range creditpool.Rules {
		v.RivalRules = append(v.RivalRules, string(r))
	}
	if v.For == nil {
		v.For = []BuildFor{}
	}
	return v
}
