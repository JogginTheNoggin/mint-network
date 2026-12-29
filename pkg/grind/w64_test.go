package grind

import (
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
)

// W-64 (D584): nodepolicy refuses a job whose level ParseLevel does not
// read, so its list is ParseLevel's names, no more and no fewer.
func TestW64GrindLevelsAreParseLevelsNames(t *testing.T) {
	for _, l := range nodepolicy.GrindLevels {
		if _, err := ParseLevel(l); err != nil {
			t.Errorf("nodepolicy.GrindLevels has %q, which ParseLevel refuses: %v", l, err)
		}
	}
	for _, l := range []string{"", "pool", "credit", "batch-entry", "Pool-Entry", "TX", "pool-entry ", "transactions"} {
		if _, err := ParseLevel(l); err == nil {
			t.Errorf("ParseLevel reads %q, which nodepolicy.GrindLevels lacks", l)
		}
	}
}
