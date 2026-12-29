package node

import (
	"context"
	"errors"
	"fmt"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"path/filepath"
	"sync"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// PolicyMu serialises the edits of the node's node.json made while it
// runs: each is a read, a change and a write (RED-013). The interface and
// the p2p host share it, so a release a peer passes on and a command's
// edit never lose each other's change (D168).
func (n *Node) PolicyMu() *sync.Mutex { return &n.policyMu }

// ErrNotKnown: a release names a series the running node does not know.
var ErrNotKnown = fmt.Errorf("%w (or the node has not taken it: poon reload)", nodepolicy.ErrSeriesNotListed)

// AddRelease gives the running node r, a batch release of a series it
// knows, in place (D168): it checks r in full,
// witness first, keeps it in node.json under PolicyMu as poon series
// add-release does, and adds it to the series the engine runs, so the
// batch's pools exist at once, as after a reload onto the same node.json.
// A release of a batch already known is checked as well (RED-074); the
// peer path skips those before calling, with no hashing. The p2p host
// indexes the new pools after it (p2p.Host.AddPools).
func (n *Node) AddRelease(r series.Release) (nodepolicy.ReleaseAdded, error) {
	return n.AddReleaseContext(context.Background(), r)
}

// AddReleaseContext is AddRelease with a context that ends the walk of
// the batch-id chain: the p2p host passes its own, so stopping the node
// ends the check of a far release, and the RPC passes the request's
// (RED-082). An ended check says nothing about the release: it is not
// kept, and it is checked again when it arrives again.
func (n *Node) AddReleaseContext(ctx context.Context, r series.Release) (nodepolicy.ReleaseAdded, error) {
	took, err := n.TakeReleaseContext(ctx, r)
	if errors.Is(err, series.ErrOtherVersion) || errors.Is(err, series.ErrOtherChain) {
		// Another version of the chain: held in the series' batch versions
		// and kept in versions.json, not node.json (D266).
		rv, rerr := n.TakeRival(ctx, r)
		if rerr != nil {
			return nodepolicy.ReleaseAdded{}, rerr
		}
		s, _ := n.eng.Series(r.Batch.Series)
		return nodepolicy.ReleaseAdded{Series: s.ID(), Batch: r.Batch.Serial, Batches: s.Batches(), Credits: s.Credits(),
			Rival: true, Added: rv.Added, Taken: rv.Added, Switched: rv.Switched}, nil
	}
	if err != nil {
		return nodepolicy.ReleaseAdded{}, err
	}
	s, _ := n.eng.Series(r.Batch.Series)
	res := nodepolicy.ReleaseAdded{Series: s.ID(), Batch: r.Batch.Serial, Added: took, Taken: took}
	if took {
		if err := n.SaveReleases(r.Batch.Series); err != nil {
			return nodepolicy.ReleaseAdded{}, err
		}
	}
	res.Batches, res.Credits = s.Batches(), s.Credits()
	return res, nil
}

// TakeReleaseContext checks r in full against the series the node runs,
// witness first, and when it releases a batch the series did not hold,
// adds it there, so the batch's pools exist at once; it reports whether
// it did. It checks no other release and does not write node.json:
// SaveReleases does, once for any number taken (RED-154). Of several
// peers that pass the same release on at once, only the call that took
// it reports true, so only that one passes it on (ORANGE-036).
func (n *Node) TakeReleaseContext(ctx context.Context, r series.Release) (bool, error) {
	s, ok := n.eng.Series(r.Batch.Series)
	if !ok {
		return false, fmt.Errorf("%w: %s", ErrNotKnown, r.Batch.Series.Short())
	}
	if n.switching(r.Batch.Series) {
		return false, fmt.Errorf("%w: %s", ErrSwitching, r.Batch.Series.Short())
	}
	// Working out a far implied batch takes its number in hashes the first
	// time, so it is done before the add (RED-075); the add below finds
	// the batch ids worked out.
	if err := s.CheckReleaseContext(ctx, r); err != nil {
		return false, err
	}
	took, err := s.AddRelease(r)
	if took {
		n.syncVersions(r.Batch.Series)
		n.emitRelease(r, false)
	}
	return took, err
}

// SaveReleases writes the releases the running series id holds into
// node.json under PolicyMu, as poon batch add keeps them, and
// into the policy the node runs with, whatever else waits in node.json
// for a reload. The releases are not checked again: the running series
// took each (RED-154). If node.json cannot be written the running series
// keeps them, and the next save that succeeds writes them too.
func (n *Node) SaveReleases(id hash.Hash) error {
	s, ok := n.eng.Series(id)
	if !ok {
		return fmt.Errorf("%w: %s", ErrNotKnown, id.Short())
	}
	n.policyMu.Lock()
	defer n.policyMu.Unlock()
	if n.switching(id) {
		// node.json already names the chain the node switches to; the
		// running series, left behind until the reload, never overwrites
		// it (D270).
		return nil
	}
	// Read under the lock, so a later save never writes fewer releases
	// than an earlier one.
	return n.saveReleasesLocked(id, s.Releases())
}

// saveReleasesLocked writes rs as series id's releases into node.json and
// the running policy; PolicyMu is held.
func (n *Node) saveReleasesLocked(id hash.Hash, rs []series.Release) error {
	path := filepath.Join(n.dir, nodepolicy.FileName)
	p, err := nodepolicy.Load(path)
	if err != nil {
		return err
	}
	if !p.SetReleases(id, rs) {
		return fmt.Errorf("%w: %s", nodepolicy.ErrSeriesNotListed, id.Short())
	}
	if err := nodepolicy.Save(path, p); err != nil {
		return err
	}
	n.mu.Lock()
	run := n.run
	if run.SetReleases(id, rs) {
		n.run = run
	}
	n.mu.Unlock()
	return nil
}

// running is the version and commit the command line was built as, set
// by SetRelease (cli sets them by -X, which a release build uses, since it
// records no VCS information).
var running struct{ version, commit string }

// SetRelease names the release this binary is. The cli package calls it
// at init with its Version and Commit (RED-087, D181).
func SetRelease(version, commit string) { running.version, running.commit = version, commit }

// Release is the release this binary is, as SetRelease named it, for
// GET /v1/status (W-10, D184).
type Release struct {
	Version string `json:"version"`
	Commit  string `json:"commit,omitempty"`
}

// RunningRelease returns the release this binary is.
func RunningRelease() Release { return Release{Version: running.version, Commit: running.commit} }
