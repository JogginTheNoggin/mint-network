package rpc

import (
	"net/http"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
)

// BuildPolicyRequest changes the node's building choices (D367) in
// node.json and applies them with a reload (poon policy build, D480).
type BuildPolicyRequest struct {
	Change nodepolicy.BuildChange `json:"change"`
	// NoReload saves node.json without applying it now.
	NoReload bool `json:"no_reload,omitempty"`
}

// BuildPolicyReply is the building choices after the change, whether
// node.json changed, and whether the node is reloading to apply it.
type BuildPolicyReply struct {
	Build     nodepolicy.BuildView `json:"build"`
	Saved     bool                 `json:"saved"`
	Reloading bool                 `json:"reloading,omitempty"`
}

func (h *Handler) setBuildPolicy(w http.ResponseWriter, r *http.Request) {
	var req BuildPolicyRequest
	if e := decodeBody(r, &req); e != nil {
		writeError(w, e)
		return
	}
	if req.Change.Empty() {
		writeError(w, badRequest("change names no building choice"))
		return
	}
	if !req.NoReload && h.reload == nil {
		writeError(w, &Error{Message: "this node cannot reload; set no_reload and restart it", Code: CodeNotFound, Status: http.StatusNotFound})
		return
	}
	h.policyMu.Lock()
	path := h.policyPath()
	p, err := nodepolicy.Load(path)
	if err != nil {
		h.policyMu.Unlock()
		writeError(w, classify(err))
		return
	}
	changed, err := p.ChangeBuild(req.Change)
	if err != nil {
		h.policyMu.Unlock()
		writeError(w, &Error{Message: err.Error(), Code: CodeInvalid, Status: http.StatusUnprocessableEntity})
		return
	}
	out := BuildPolicyReply{Build: p.BuildView()}
	if changed {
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

// SetBuildPolicy changes the node's building choices and applies them.
func (c *Client) SetBuildPolicy(req BuildPolicyRequest) (BuildPolicyReply, error) {
	var r BuildPolicyReply
	return r, c.do("POST", "/v1/policy/build", req, &r)
}
