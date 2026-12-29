package nodepolicy_test

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// S7-08 (G17.6, G3.5): series_ceiling reads max_witness_size as a u64. A
// witness ceiling above 2^32 is compared whole, never cut to 32 bits (cut,
// 2^32 + 4096 would read as 4096 and pass a ceiling of 8192): declined
// when over series_ceiling, at either of its bounds, taken at or under it,
// and series_ceiling 0 (the default) declines none.
func TestS708SeriesCeilingReadsU64WitnessSizes(t *testing.T) {
	big := []uint64{1<<32 + 4096, 1 << 33, 1 << 40, series.NoLimit - 1}
	ceilings := []int{nodepolicy.BoundSeriesCeiling.Min, 8192, nodepolicy.BoundSeriesCeiling.Max}
	for _, c := range ceilings {
		pol := nodepolicy.Default()
		pol.SeriesCeiling = c
		for _, m := range big {
			p := testutil.ExampleParams()
			p.MaxWitness = m
			err := pol.DeclinesSeries(p)
			if err == nil {
				t.Fatalf("series_ceiling %d took max_witness_size %d", c, m)
			}
			if !strings.Contains(err.Error(), strconv.FormatUint(m, 10)) {
				t.Fatalf("the reason does not name the whole size %d: %v", m, err)
			}
		}
		for _, m := range []uint64{uint64(c), uint64(c) - 1, 16} {
			p := testutil.ExampleParams()
			p.MaxWitness = m
			if err := pol.DeclinesSeries(p); err != nil {
				t.Fatalf("series_ceiling %d declined max_witness_size %d: %v", c, m, err)
			}
		}
	}
	off := nodepolicy.Default()
	if off.SeriesCeiling != 0 {
		t.Fatalf("series_ceiling defaults to %d; want 0", off.SeriesCeiling)
	}
	for _, m := range append(big, series.NoLimit, 4096) {
		p := testutil.ExampleParams()
		p.MaxWitness = m
		if err := off.DeclinesSeries(p); err != nil {
			t.Fatalf("series_ceiling 0 declined max_witness_size %d: %v", m, err)
		}
	}

	// An import reads the size from the file whole: a series whose
	// ceiling is above 2^32 is declined, one under the ceiling added.
	under := nodepolicy.SeriesInfo{Params: testutil.WithCredits(testutil.ExampleParams(), 16)}
	under.Params.MaxWitness = 4096
	over := nodepolicy.SeriesInfo{Params: testutil.WithCredits(testutil.ExampleParams(), 12)}
	over.Params.MaxWitness = 1<<32 + 4096
	b, err := json.Marshal(nodepolicy.Policy{Series: []nodepolicy.SeriesInfo{under, over}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), `"max_witness_size":4294971392`) {
		t.Fatalf("the size above 2^32 is not written whole: %s", b)
	}
	var file nodepolicy.Policy
	if err := json.Unmarshal(b, &file); err != nil {
		t.Fatal(err)
	}
	local := nodepolicy.Default()
	local.SeriesCeiling = 8192
	res, plan, err := nodepolicy.Merge(local, file, nodepolicy.MergeOptions{})
	if err != nil {
		t.Fatal(err)
	}
	idOver := testutil.MustSeries(over.Params).ID()
	if len(res.Series) != 1 || testutil.MustSeries(res.Series[0].Params).ID() != testutil.MustSeries(under.Params).ID() ||
		len(plan.Declined) != 1 || !strings.Contains(plan.Declined[0], idOver.Short()) {
		t.Fatalf("series %d, declined %v", len(res.Series), plan.Declined)
	}
}
