package nodepolicy

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
)

// W-65, W-66 (D585, D586): what node.json's build section holds that this
// release takes but does not use as written.
//
// A build section over MaxKeptBytes, compacted, is one an older release
// that does not know the section would drop on its next save instead of
// keeping it (unknown.go). poon policy build and POST /v1/policy/build
// refuse to write one (ChangeBuild); a hand-written one loads, the node
// warns at start, and poon doctor names it.
//
// A rivals name this release does not know, when it is well formed, may be
// a newer release's rule: it loads, the node builds by the default rule,
// says so at start, and poon doctor names it. poon policy build and the
// RPC still write only rules this release knows.

// maxRivalsName bounds a rivals name this release does not know.
const maxRivalsName = 32

var rivalsName = regexp.MustCompile(fmt.Sprintf(`^[a-z0-9-]{1,%d}$`, maxRivalsName))

// Size is the length of b's compact JSON encoding, as an older release
// keeping it as an unknown setting measures it.
func (b Build) Size() int {
	raw, err := json.Marshal(b)
	if err != nil {
		return 0
	}
	return len(raw)
}

// checkSize refuses a section an older release would drop.
func (b Build) checkSize() error {
	if n := b.Size(); n > MaxKeptBytes {
		return fmt.Errorf("the section is %d bytes compacted, over %d (%d KiB): an older release would drop it whole on its next save; list fewer series, pools or credits", n, MaxKeptBytes, MaxKeptBytes>>10)
	}
	return nil
}

// UnknownRivals reports whether b names a rivals rule this release does
// not know, and so builds by the default.
func (b Build) UnknownRivals() bool {
	_, err := creditpool.ParseRule(b.Rivals)
	return err != nil
}

// BuildNotes says, one line each, what of p's build section this release
// takes but does not use as written: for the log line at start and poon
// doctor.
func (p Policy) BuildNotes() []string {
	var out []string
	if err := p.Build.checkSize(); err != nil {
		out = append(out, "build: "+err.Error())
	}
	if p.Build.UnknownRivals() {
		out = append(out, fmt.Sprintf("build.rivals %q is not a rule this release knows (a newer poon?); it builds by the default, %s", p.Build.Rivals, creditpool.RuleTransactions))
	}
	return out
}
