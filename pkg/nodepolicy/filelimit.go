package nodepolicy

import "fmt"

// FileRoom is the open files a node needs besides its pool item logs:
// peer connections, the RPC, the peer book and the tracker (ORANGE-037).
const FileRoom = 256

// FileLimit compares the open file limit with what a node may need: one
// pool item log per batch version it holds, and FileRoom more
// (ORANGE-037, D172; one log per batch version since CO-12d, D621, D622).
type FileLimit struct {
	// Known is false where the limit cannot be read.
	Known bool   `json:"known"`
	Soft  uint64 `json:"soft"`
	// Need is the pool item logs plus FileRoom.
	Need uint64 `json:"need"`
	Low  bool   `json:"low"`
}

// CheckFileLimit compares this process's soft open file limit, as Go
// raised it at start, with logs, the pool item logs, plus FileRoom.
func CheckFileLimit(logs uint64) FileLimit {
	soft, ok := openFileLimit()
	if !ok {
		return FileLimit{}
	}
	need := addSat(logs, FileRoom) // saturating (RED-205)
	return FileLimit{Known: true, Soft: soft, Need: need, Low: soft < need}
}

// String says what is wrong and how to fix it, for a low limit.
func (f FileLimit) String() string {
	return fmt.Sprintf("the open file limit is %d and the node may need %d (one pool item log per batch version it holds, and %d for peers and the node's own files); once it runs out, logs of more batch versions and new peer connections fail with \"too many open files\"", f.Soft, f.Need, FileRoom)
}
