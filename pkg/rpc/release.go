package rpc

import (
	"context"
	"errors"
	"net/http"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/layer"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// ReleaseRequest gives the node a release of a batch of a series that
// grows (D166, D235). The node keeps it in node.json when it is valid and
// newer than the ones kept, and follows the new batch's pools in place, passing the
// release on to its peers (D168), or reloads when it cannot.
type ReleaseRequest struct {
	Release series.Release `json:"release"`
	// NoReload saves node.json without applying it now.
	NoReload bool `json:"no_reload,omitempty"`
}

// ReleaseReply says what the node did with a release.
type ReleaseReply struct {
	nodepolicy.ReleaseAdded
	Saved     bool `json:"saved,omitempty"`
	Reloading bool `json:"reloading,omitempty"`
	// InPlace says the running node took the release with no reload: the
	// batch's pools are followed and the release is passed on (D168).
	InPlace bool `json:"in_place,omitempty"`
}

func (h *Handler) addRelease(w http.ResponseWriter, r *http.Request) {
	var req ReleaseRequest
	if e := decodeBody(r, &req); e != nil {
		writeError(w, e)
		return
	}
	if !req.NoReload && h.reload == nil {
		writeError(w, &Error{Message: "this node cannot reload; set no_reload and restart it", Code: CodeNotFound, Status: http.StatusNotFound})
		return
	}
	refuse := func(err error) {
		status, code := http.StatusUnprocessableEntity, CodeInvalid
		if errors.Is(err, nodepolicy.ErrSeriesNotListed) {
			status, code = http.StatusNotFound, CodeNotFound
		}
		writeError(w, &Error{Message: err.Error(), Code: code, Status: status})
	}
	// Manual import is an outside batch source the node policy may turn
	// off (S7-02, D353); node.json as it is now decides, so turning it off
	// needs no reload. A peer's release never comes this way.
	h.policyMu.Lock()
	cur, err := nodepolicy.Load(h.policyPath())
	h.policyMu.Unlock()
	if err != nil {
		writeError(w, classify(err))
		return
	}
	if err := cur.CheckImport(); err != nil {
		writeError(w, &Error{Message: err.Error(), Code: CodeInvalid, Status: http.StatusUnprocessableEntity})
		return
	}
	// Checking a far implied batch takes its number in hashes the first
	// time, so it is done before policyMu is taken: other policy commands
	// go on meanwhile, and the add below finds the ids already worked out
	// (RED-075).
	if !req.NoReload {
		if _, ok := h.n.Engine().Series(req.Release.Batch.Series); ok {
			h.addReleaseInPlace(r.Context(), w, req.Release, refuse)
			return
		}
	}
	h.policyMu.Lock()
	path := h.policyPath()
	p, err := nodepolicy.Load(path)
	h.policyMu.Unlock()
	if err != nil {
		writeError(w, classify(err))
		return
	}
	if err := p.CheckReleaseContext(r.Context(), req.Release); err != nil {
		refuse(err)
		return
	}
	h.policyMu.Lock()
	p, err = nodepolicy.Load(path)
	if err != nil {
		h.policyMu.Unlock()
		writeError(w, classify(err))
		return
	}
	res, err := p.AddRelease(req.Release)
	if err != nil {
		h.policyMu.Unlock()
		refuse(err)
		return
	}
	out := ReleaseReply{ReleaseAdded: res}
	if res.Added {
		if err := nodepolicy.Save(path, p); err != nil {
			h.policyMu.Unlock()
			writeError(w, classify(err))
			return
		}
		out.Saved, out.Reloading = true, !req.NoReload
	}
	h.policyMu.Unlock()
	writeJSON(w, out)
	if out.Reloading {
		h.reload()
	}
}

// addReleaseInPlace gives the running node r through node.AddRelease,
// which checks it in full, keeps it in node.json and adds it to the
// running series; the host then indexes the batch's pools as on start and
// passes r on. When the host cannot index them so, the node reloads onto
// the saved node.json instead.
func (h *Handler) addReleaseInPlace(ctx context.Context, w http.ResponseWriter, r series.Release, refuse func(error)) {
	res, err := h.n.AddReleaseContext(ctx, r)
	if err != nil {
		if errors.Is(err, series.ErrRelease) || errors.Is(err, series.ErrBatchWaiting) || errors.Is(err, series.ErrOtherVersion) || errors.Is(err, series.ErrOtherChain) || errors.Is(err, node.ErrRivalWaiting) || errors.Is(err, nodepolicy.ErrSeriesNotListed) {
			refuse(err)
			return
		}
		writeError(w, classify(err))
		return
	}
	out := ReleaseReply{ReleaseAdded: res, Saved: res.Added}
	if res.Rival {
		// Another version of the chain, held in the series' batch versions
		// (D266): no pools of the running chain change.
		if res.Added && h.host != nil {
			h.host.Announce(r, "")
		}
		out.Reloading = res.Switched
		writeJSON(w, out)
		if res.Switched {
			h.reload() // the versions selected another chain (D270)
		}
		return
	}
	if res.Added {
		out.InPlace = h.host == nil || h.host.AddPools(r.Batch.Series)
		out.Reloading = !out.InPlace
		if h.host != nil {
			h.host.Announce(r, "")
		}
	}
	writeJSON(w, out)
	if out.Reloading {
		h.reload()
	}
}

// AddRelease gives the running node a release.
func (c *Client) AddRelease(req ReleaseRequest) (ReleaseReply, error) {
	var r ReleaseReply
	return r, c.do("POST", "/v1/batch/release", req, &r)
}

// BatchLayerRequest gives the running node a layer on a batch of an
// explicit series (D270).
type BatchLayerRequest struct {
	Series hash.Hash     `json:"series"`
	Layer  layer.Leveled `json:"layer"`
}

// BatchLayerReply says what the node did with it: counted in the series'
// batch versions and kept in versions.json; switched when the versions now
// select another chain, written to node.json, and the node reloads.
type BatchLayerReply struct {
	node.BatchLayerAdded
	Reloading bool `json:"reloading,omitempty"`
}

func (h *Handler) addBatchLayer(w http.ResponseWriter, r *http.Request) {
	var req BatchLayerRequest
	if e := decodeBody(r, &req); e != nil {
		writeError(w, e)
		return
	}
	res, err := h.n.AddBatchLayer(req.Series, req.Layer)
	if err != nil {
		status, code := http.StatusUnprocessableEntity, CodeInvalid
		if errors.Is(err, nodepolicy.ErrSeriesNotListed) {
			status, code = http.StatusNotFound, CodeNotFound
		}
		writeError(w, &Error{Message: err.Error(), Code: code, Status: status})
		return
	}
	out := BatchLayerReply{BatchLayerAdded: res, Reloading: res.Switched && h.reload != nil}
	writeJSON(w, out)
	if out.Reloading {
		h.reload()
	}
}

// AddBatchLayer gives the running node a batch layer.
func (c *Client) AddBatchLayer(req BatchLayerRequest) (BatchLayerReply, error) {
	var r BatchLayerReply
	return r, c.do("POST", "/v1/batch/layer", req, &r)
}
