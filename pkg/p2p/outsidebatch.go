package p2p

import (
	"cmp"
	"context"
	"errors"
	"net/http"
	"slices"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/registry"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// Outside batch sources (S7-09, G18.1, D354; NP "Outside batch sources",
// AR 6). Batches travel through the network, and that is the preferred
// way; a node may also read them from the batch file a registry names
// (registry.FetchRegistry, S7-10) and from the batch files an issuer
// publishes (Config.RegistryBatches, Config.IssuerSites, node policy
// batch_sources). Every batch read so is checked in full as one from a
// peer (node.AddReleaseContext), then held and passed on like one, and
// weighed like one: an outside source is never preferred to a heavier
// version from peers, and nothing it says, or fails to say, changes what
// the node takes from peers.

const (
	// outsideTimeout bounds the reading of one registry or batch file,
	// so one slow or stuck location never holds the rest (RED-207).
	outsideTimeout = 30 * time.Second
	// outsideBad is how many releases that do not check one batch file
	// may give before the rest of it is left: its bad data is charged as
	// a peer's is, by reading no more of it this time.
	outsideBad = 8
)

// outsideTimeoutFor is outsideTimeout; tests shorten it.
var outsideTimeoutFor = func() time.Duration { return outsideTimeout }

// batchClient returns the client that reads the batch file at loc: the
// registry client built for loc itself, never the registry's (RED-207),
// so the public-address dialer checks every connection the batch file
// needs, and no redirect is followed.
func (h *Host) batchClient(loc string) (*http.Client, error) {
	c, err := h.registryClient(loc)
	if err != nil {
		return nil, err
	}
	c.CheckRedirect = func(*http.Request, []*http.Request) error { return errNoRedirect }
	return c, nil
}

var errNoRedirect = errors.New("a batch file location may not redirect")

// OutsideResult says what one LoadBatches did.
type OutsideResult struct {
	// Locations is how many batch files were read.
	Locations int
	// Taken is how many releases were checked and taken.
	Taken int
	// Bad is how many releases did not check.
	Bad int
}

// LoadBatches reads every outside batch source node policy turns on and
// takes the batches they list that the node follows and does not hold,
// each checked in full as one from a peer.
func (h *Host) LoadBatches(ctx context.Context) OutsideResult {
	var out OutsideResult
	var locs []string
	if h.cfg.RegistryBatches {
		for _, loc := range h.cfg.Registries {
			if ctx.Err() != nil {
				return out
			}
			client, err := h.registryClient(loc)
			var reg registry.Registry
			if err == nil {
				rctx, cancel := context.WithTimeout(ctx, outsideTimeoutFor())
				reg, err = registry.FetchRegistry(rctx, client, loc)
				cancel()
			}
			switch {
			case err != nil:
				h.log.Warn("registry failed", "location", loc, "err", err)
			case reg.BatchErr != nil:
				h.log.Warn("registry batch file refused", "location", loc, "err", reg.BatchErr)
			case reg.Batches != "":
				locs = append(locs, reg.Batches)
			}
		}
	}
	locs = append(locs, h.cfg.IssuerSites...)
	for _, loc := range locs {
		if ctx.Err() != nil {
			return out
		}
		client, err := h.batchClient(loc)
		var rs []series.Release
		if err == nil {
			rctx, cancel := context.WithTimeout(ctx, outsideTimeoutFor())
			rs, err = registry.FetchBatches(rctx, client, loc)
			cancel()
		}
		if err != nil {
			h.log.Warn("batch file failed", "location", loc, "err", err)
			continue
		}
		out.Locations++
		taken, bad := h.takeOutside(ctx, loc, rs)
		out.Taken += taken
		out.Bad += bad
	}
	return out
}

// takeOutside takes rs, the releases one batch file lists, in order of
// batch number so a chain's batches meet their previous ones, and
// reports how many it took and how many did not check.
func (h *Host) takeOutside(ctx context.Context, loc string, rs []series.Release) (taken, bad int) {
	slices.SortStableFunc(rs, func(a, b series.Release) int {
		if c := a.Batch.Series.Compare(b.Batch.Series); c != 0 {
			return c
		}
		return cmp.Compare(a.Batch.Serial, b.Batch.Serial)
	})
	for _, r := range rs {
		if ctx.Err() != nil || bad >= outsideBad {
			if bad >= outsideBad {
				h.log.Warn("batch file left: too many releases that do not check", "location", loc, "bad", bad)
			}
			return
		}
		s := h.followedGrowing(r.Batch.Series)
		if s == nil {
			continue // not a series this node follows
		}
		if newest, ok := s.Newest(); ok && r.Batch.Serial <= newest && s.Holds(r) {
			continue // held already: no hashing
		}
		res, err := h.n.AddReleaseContext(ctx, r)
		switch {
		case err != nil && ctx.Err() != nil:
			return
		case errors.Is(err, series.ErrRelease):
			bad++
			h.log.Warn("outside batch refused", "location", loc, "series", r.Batch.Series.Short(), "batch", r.Batch.Serial, "err", err)
			continue
		case errors.Is(err, series.ErrBatchWaiting), errors.Is(err, node.ErrRivalWaiting):
			continue // its previous batch is not held: peers bring it
		case err != nil:
			h.log.Warn("outside batch not kept", "location", loc, "series", r.Batch.Series.Short(), "batch", r.Batch.Serial, "err", err)
			continue
		case !res.Added:
			continue
		}
		taken++
		h.log.Info("outside batch kept", "location", loc, "series", r.Batch.Series.Short(), "batch", r.Batch.Serial, "rival", res.Rival)
		if res.Rival {
			h.Announce(r, "")
			if res.Switched && h.cfg.Reload != nil {
				h.log.Info("reloading to run the chain the batch versions selected", "series", r.Batch.Series.Short())
				h.cfg.Reload()
			}
			continue
		}
		h.Released(r, "")
	}
	return
}
