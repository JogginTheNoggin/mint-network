package testutil

import (
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// IssuedParams returns the example series with an issuer, the key
// "issuer", whose batches of pools pools each follow from the series and
// each need the issuer's release after batch 0 (SB 4.3, "grows by equal
// batches"), with pools of p credits and at most maxBatches batches.
func IssuedParams(pools, p, maxBatches uint64) series.Params {
	pr := ExampleParams()
	pr.PoolSize, pr.MinPools, pr.MaxPools, pr.MaxBatches = p, pools, pools, maxBatches
	pr.AllowIssuer, pr.Issuer = true, NewKey(ExampleSeries(), "issuer").Address
	return pr
}

// ExplicitParams returns the example series with an issuer, the key
// "issuer", whose batches each name their pool count, from min to max,
// with open and closed claims and rotation allowed (SB 9.1).
func ExplicitParams(minPools, maxPools, p uint64) series.Params {
	pr := ExampleParams()
	pr.PoolSize, pr.MinPools, pr.MaxPools, pr.MaxBatches = p, minPools, maxPools, series.NoLimit
	pr.AllowClosed, pr.AllowIssuer, pr.AllowRotation = true, true, true
	pr.Issuer = NewKey(ExampleSeries(), "issuer").Address
	return pr
}

// IssuerWitness returns the issuer witness on a series issued by the key
// "issuer".
func IssuerWitness(s *series.Series) policy.Witness {
	return policy.SingleKeyWitness(NewKey(s, "issuer").Signer, s.IssuerMessageTID())
}

// Release returns the release of batch k of s, whose batches follow from
// it, signed by the key "issuer".
func Release(s *series.Series, k uint64) series.Release {
	b, err := s.Unsigned(k)
	if err != nil {
		panic(err)
	}
	return SignBatch(s, b, "issuer")
}

// SignBatch returns the release of batch b signed by the key label.
func SignBatch(s *series.Series, b series.Batch, label string) series.Release {
	return series.Release{Batch: b, Witness: policy.SingleKeyMessageWitness(NewKey(s, label).Signer, series.ReleaseMessage(b.ID(s.Hash())))}
}

// OpenChainParams returns an explicit series whose batches each hold 1 or
// 2 pools of 4 credits, all open, with the issuer "issuer" and no
// rotation: one a node can follow before closed claims are checked.
func OpenChainParams() series.Params {
	p := ExplicitParams(1, 2, 4)
	p.AllowClosed, p.AllowRotation = false, false
	return p
}

// ChainReleases returns the issuer's releases of the first n batches of
// the explicit series p, each of pools(k) pools, signed by "issuer".
func ChainReleases(p series.Params, n int, pools func(k uint64) uint64) []series.Release {
	s, err := series.New(p)
	if err != nil {
		panic(err)
	}
	out := make([]series.Release, 0, n)
	for k := uint64(0); k < uint64(n); k++ {
		b, err := s.NextBatch(pools(k), p.Issuer, hash.Zero)
		if err != nil {
			panic(err)
		}
		r := SignBatch(s, b, "issuer")
		if _, err := s.AddRelease(r); err != nil {
			panic(err)
		}
		out = append(out, r)
	}
	return out
}
