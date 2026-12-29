package vectors

import (
	"encoding/hex"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/testutil"
)

// Batches are the vectors of the Credit-series definition and batch chain
// (SB 2 to 6, D235), in testdata/batches.json: the multi-batch example
// (testutil.MultiBatchParams, the series of SB 9.1) with its three
// batches of SB 9.2 (batch 2 rotates to issuer B), and the default series
// with its implied batch 0.
type Batches struct {
	SeriesEncoding string        `json:"series_encoding"`
	SeriesID       string        `json:"series_id"`
	TestSeriesID   string        `json:"test_series_id"`
	IssuerA        string        `json:"issuer_a"`
	IssuerB        string        `json:"issuer_b"`
	ClaimX         string        `json:"claim_x"`
	ClaimY         string        `json:"claim_y"`
	Batches        []BatchVector `json:"batches"`
	// Pool4ID is pool 4's id, the first pool of batch 1.
	Pool4ID string `json:"pool_4_id"`
	// Default* are the default series (Q3): 32 implied batches of 32
	// pools of 32 credits.
	DefaultEncoding string `json:"default_encoding"`
	DefaultID       string `json:"default_id"`
	DefaultBatch0ID string `json:"default_batch_0_id"`
	DefaultBatch1ID string `json:"default_batch_1_id"`
	DefaultPool0ID  string `json:"default_pool_0_id"`
	DefaultPool32ID string `json:"default_pool_32_id"`
}

// BatchVector is one batch: its byte form, its id, the bytes its release
// signs and the release's byte form.
type BatchVector struct {
	Encoding        string `json:"encoding"`
	ID              string `json:"id"`
	ReleaseMessage  string `json:"release_message"`
	ReleaseEncoding string `json:"release_encoding"`
}

// ComputeBatches builds the batch vectors.
func ComputeBatches() Batches {
	p := testutil.MultiBatchParams()
	s := testutil.MustSeries(p)
	a, b := testutil.NewKey(s, "A").Address, testutil.NewKey(s, "B").Address
	x, y := testutil.NewKey(s, "X").Address, testutil.NewKey(s, "Y").Address
	out := Batches{
		SeriesEncoding: hex.EncodeToString(p.Encode()), SeriesID: s.ID().String(),
		IssuerA: a.String(), IssuerB: b.String(), ClaimX: x.String(), ClaimY: y.String(),
	}
	tp := p
	tp.Test = true
	out.TestSeriesID = testutil.MustSeries(tp).ID().String()
	// The multi-batch example's releases (testutil.MultiBatchSteps): batch
	// 0 of 4 pools closed to X, batch 1 of 2 open pools, batch 2 of 10
	// pools closed to Y, which rotates the issuer to B; A signs all three.
	for _, r := range testutil.MultiBatchReleases() {
		if _, err := s.AddRelease(r); err != nil {
			panic(err)
		}
		id := r.Batch.ID(s.Hash())
		out.Batches = append(out.Batches, BatchVector{
			Encoding: hex.EncodeToString(r.Encode()[:len(r.Encode())-r.Witness.Size()]), ID: id.String(),
			ReleaseMessage: hex.EncodeToString(series.ReleaseMessage(id)), ReleaseEncoding: hex.EncodeToString(r.Encode()),
		})
	}
	out.Pool4ID = s.PoolID(4).String()
	d := testutil.MustSeries(series.Reserve())
	b0, _ := d.BatchID(0)
	b1, _ := d.BatchID(1)
	out.DefaultEncoding, out.DefaultID = hex.EncodeToString(d.Params().Encode()), d.ID().String()
	out.DefaultBatch0ID, out.DefaultBatch1ID = b0.String(), b1.String()
	out.DefaultPool0ID, out.DefaultPool32ID = d.PoolID(0).String(), d.PoolID(32).String()
	return out
}
