package nodepolicy_test

import (
	"errors"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// RED-156: a series whose pools are larger than pool_ceiling is not
// followed here (never invalid), and a node that raises pool_ceiling
// follows it.
func TestBlue054PoolCeiling(t *testing.T) {
	big := testutil.ExampleParams()
	big.PoolSize = 1 << 21
	big = testutil.WithCredits(big, 1<<21)
	testutil.MustSeries(big)
	info := nodepolicy.SeriesInfo{Params: big}

	p := nodepolicy.Default()
	p.Issuers.Any = true
	p.Series = []nodepolicy.SeriesInfo{info, {Params: testutil.ExampleParams()}}
	acc, ref := p.Accepted()
	if len(acc) != 1 || len(ref) != 1 || ref[0].Index != 0 || !errors.Is(ref[0].Reason, nodepolicy.ErrPoolCeiling) {
		t.Fatalf("default pool_ceiling: accepted %d, refused %+v", len(acc), ref)
	}
	if err := p.DeclinesSeries(big); !errors.Is(err, nodepolicy.ErrPoolCeiling) {
		t.Fatalf("DeclinesSeries: %v", err)
	}
	if err := p.DeclinesSeries(testutil.ExampleParams()); err != nil {
		t.Fatalf("DeclinesSeries of a small series: %v", err)
	}

	p.PoolCeiling = 1 << 22
	if acc, ref := p.Accepted(); len(acc) != 2 || len(ref) != 0 {
		t.Fatalf("raised pool_ceiling: accepted %d, refused %+v", len(acc), ref)
	}
	if err := p.DeclinesSeries(big); err != nil {
		t.Fatalf("DeclinesSeries with a raised pool_ceiling: %v", err)
	}
}
