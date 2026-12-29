package nodepolicy

import (
	"bytes"
	"encoding/json"
	"fmt"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/bounty"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/mempool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/peers"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
)

// Bound is the range a node policy setting may take. Zero in node.json
// always means the default; any other value must lie in [Min, Max].
type Bound struct {
	// Name is the setting's place in node.json, such as "p2p.max_book".
	Name     string
	Min, Max int
	// Default is what zero means.
	Default int
}

// The bounds of the settable peer book, tracker and discovery limits
// (D159). The floors keep a node able to find and keep peers; the ceilings
// bound the memory and disk a book or tracker can take. None of them
// touches which history a node selects: a node with a small book or a short
// memory of offences only knows fewer peers, which is a lack of
// information, never a hard fork.
var (
	BoundMaxBook          = Bound{"p2p.max_book", 256, 65536, peers.DefaultLimits().MaxRecords}
	BoundBookPerRange     = Bound{"p2p.book_per_range", 1, 4096, peers.DefaultLimits().PerRange}
	BoundVerifiedPerRange = Bound{"p2p.verified_per_range", 1, 64, peers.DefaultLimits().VerifiedPerRange}
	BoundRetrySeconds     = Bound{"p2p.retry_seconds", 1, 86400, int(peers.DefaultLimits().Retry / time.Second)}
	BoundRegistrySeconds  = Bound{"p2p.registry_seconds", 60, 86400, 3600}
	BoundMaxAddresses     = Bound{"tracking.max_addresses", 1024, 131072, tracking.DefaultConfig().Retain.MaxAddresses}
	BoundFlagHistory      = Bound{"tracking.flag_history_seconds", 3600, 365 * 86400, int(tracking.DefaultConfig().Retain.FlagHistory / time.Second)}
	BoundLogSeconds       = Bound{"tracking.log_seconds", 60, 86400, int(tracking.DefaultConfig().Retain.Log / time.Second)}
	BoundLogSize          = Bound{"tracking.log_size", 16, 4096, tracking.DefaultConfig().Retain.LogSize}
	// BoundCandidateSeconds is how long an address learned from the
	// network that this node has never reached keeps its place against a
	// newer address when the book or its range is full (RED-064, D160).
	// BoundPortMapSeconds is the port mapping lease asked of the router
	// (D182); it is renewed at half of what the router grants.
	BoundPortMapSeconds   = Bound{"p2p.port_map_seconds", 120, 86400, 3600}
	BoundCandidateSeconds = Bound{"p2p.candidate_seconds", 60, 365 * 86400, int(peers.DefaultLimits().CandidateAge / time.Second)}
	// BoundHeldReleases is the most releases of one explicit batch chain
	// held ahead of the next batch until the ones before them arrive
	// (RED-153, D236). A small value only makes a node that joins late
	// take a long chain over more connections; a release not held is
	// passed on again.
	BoundHeldReleases = Bound{"p2p.held_releases", 64, 1 << 20, 4096}
	// BoundSwitchSettle is how long, in seconds, a running node waits once
	// its batch versions select another chain before it switches to the
	// chain selected then (BLUE-067, D277, D280). It only delays: the
	// heavier chain is always run, at most this late, so no value makes a
	// heavier ledger unacceptable. The ceiling matches node's
	// MaxSwitchSettle.
	BoundSwitchSettle = Bound{"switch_settle_seconds", 1, 600, 10}
	// BoundWaitMiB and BoundWaitTotalMiB bound the pushed pool items kept
	// while they wait on an ask to their sender, per peer and in all
	// (BLUE-069, D281, D282). A small value only drops more of them, to
	// be sent again; nothing a node accepts changes.
	BoundWaitMiB      = Bound{"p2p.wait_mib", 1, 64, 4}
	BoundWaitTotalMiB = Bound{"p2p.wait_total_mib", 1, 1024, 64}
	// BoundChaseItemsMiB bounds the credit and pool entries kept for the
	// chase because their roll cost was over their sender's budget, for
	// all peers together (one peer keeps at most a quarter of it), and
	// BoundChaseItemsRate how many of them a second are taken in again,
	// uncharged (C6, D296). A small value only delays them: one pushed
	// out is taken when sent again, and nothing a node accepts changes.
	BoundChaseItemsMiB  = Bound{"p2p.chase_items_mib", 1, 256, 16}
	BoundChaseItemsRate = Bound{"p2p.chase_items_per_second", 1, 100000, 1024}
	// BoundChaseStepsRate bounds the roll steps (selected entries
	// reverted and applied) a second those re-takes may cost the node,
	// for all peers together (RED-185, D297). One roll larger than it
	// passes in a second with nothing else spent, so a small value only
	// delays: every entry is still taken, at any depth.
	BoundChaseStepsRate = Bound{"p2p.chase_steps_per_second", 1, 10_000_000, 200_000}
	// BoundDiscoverySections bounds the scopes of listed peers one
	// discovery request may keep from its reply, across its chunks
	// (RED-191, D321). A listed peer whose scope list does not fit is
	// left out, not refused; the floor keeps one whole five-field list
	// of 4,096 scopes, each counting twice (W-48, D322).
	BoundDiscoverySections = Bound{"p2p.discovery_sections", 8192, 1 << 20, 65536}
	// BoundAsksPerMinute is how many batch and layers asks a minute a node
	// sends one peer, at most (W-43, D313). A small value only slows a
	// fetch: an ask with no room waits and goes out later, never dropped.
	// The default is half the request budget peers keep by default.
	BoundAsksPerMinute = Bound{"p2p.asks_per_minute", 1, 6000, 300}
	// BoundPartsPushedMiB bounds what items coming in parts unasked may
	// hold, in memory and on disk, an address range an eighth of it;
	// BoundPartsMemoryMiB what of them is held in memory; and
	// BoundPartsMinRateKiB the slowest an item in parts may come on
	// average, in KiB a second (RED-197, D338; node.json, D339). They
	// bound how many large items come at once and how slowly, never an
	// item's size: one item past them comes through the one larger join
	// per range, or by this node's own fetches (D117).
	BoundPartsPushedMiB  = Bound{"p2p.parts_pushed_mib", 64, 1 << 20, 1024}
	BoundPartsMemoryMiB  = Bound{"p2p.parts_memory_mib", 16, 1 << 16, 256}
	BoundPartsMinRateKiB = Bound{"p2p.parts_min_rate_kib", 1, 1024, 16}
	// BoundTopK is how many of its inactive histories of a pool this
	// node lists in answer to a top K request (S6-09, HD 5.10, D340). It
	// is off by default (0): top K is node policy, never what is
	// selected; a node that does not answer it still answers the weight.
	BoundTopK = Bound{"p2p.top_k", 1, 64, 0}
)

// The bounds of the engine's and the pools' memory limits (RED-063, D160).
// The seen list only saves checking an item twice, and max_pending bounds
// the pending transactions the sets per credit hold in all (S8-01): a
// transaction dropped or forgotten can be sent again. None of them bounds the weight,
// depth or length of a history a node takes, so a smaller value is a lack of
// information, never a hard fork. The ceilings keep one setting from
// taking the machine's memory at start or under a flood.
var (
	BoundSeenSize   = Bound{"seen_size", 1024, 1 << 22, engine.DefaultSeenSize}
	BoundMaxPending = Bound{"max_pending", 16, 1 << 20, mempool.DefaultLimit}
)

// The bounds of the credit series' version and pending limits (step 7,
// S7-03, S7-04, D351). BoundCreditKeepVersions is how many inactive batch
// chains are kept besides the selected one; its floor, 2, keeps a rival
// beside the selected version whatever is set, and a chain heavier after
// its fork than the selected one, or taken since the last Prune, is kept
// whatever it is (C9). BoundCreditMaxPending and
// BoundCreditPendingPerCredit bound the pending credit entries of a pool
// and of one credit; BoundCreditPendingAge how long one waits unnamed by
// a held pool entry. A pending entry let go is still taken when sent
// again, and a credit entry a held pool entry names is never let go (C7):
// a lack of information, never a verdict on a history, and no depth
// limit.
var (
	BoundCreditKeepVersions     = Bound{"credit.keep_versions", 2, 256, seriesver.DefaultKeepVersions}
	BoundCreditMaxPending       = Bound{"credit.max_pending", 64, 1 << 20, creditpool.DefaultMaxPending}
	BoundCreditPendingPerCredit = Bound{"credit.pending_per_credit", 4, 4096, creditpool.DefaultPendingPerCredit}
	BoundCreditPendingAge       = Bound{"credit.pending_age_seconds", 600, 30 * 24 * 3600, int(creditpool.DefaultPendingAge / time.Second)}
)

// BoundCreditPendingTxPerCredit bounds one credit's pending transactions,
// each checked at the credit's head (S8-01, D357). The floor, 4, leaves
// room for this node's own payment beside a peer's; a full credit still
// takes the node's own, letting a peer's go (RK10.1). A transaction let
// go is taken again when sent again: a lack of information, never a
// verdict on a history.
var BoundCreditPendingTxPerCredit = Bound{"credit.pending_tx_per_credit", 4, 4096, mempool.DefaultPerCredit}

// BoundCreditProofWindow bounds how far below the selected tip the view
// token may ask a head proof as of: the tip or one of the last
// proof_window pool entries of the selected history (RED-214, C41.2,
// BLUE-097). Each such read moves the pool's head table there and back
// under the pools' lock, so the ceiling bounds what one read costs. The
// full token is served as of any held pool entry. It limits what this
// node serves, never what it takes, keeps or selects.
var BoundCreditProofWindow = Bound{"credit.proof_window", 1, 1024, creditpool.DefaultProofWindow}

// CreditConfig returns base with the credit series' pending limits this
// policy asks for (S7-04, D351). A limit base already sets (a test) is
// kept unless the policy sets it.
func (p Policy) CreditConfig(base creditpool.Config) creditpool.Config {
	if base.MaxPending == 0 || p.Credit.MaxPending != 0 {
		base.MaxPending = BoundCreditMaxPending.Or(p.Credit.MaxPending)
	}
	if base.PendingPerCredit == 0 || p.Credit.PendingPerCredit != 0 {
		base.PendingPerCredit = BoundCreditPendingPerCredit.Or(p.Credit.PendingPerCredit)
	}
	if base.PendingAge == 0 || p.Credit.PendingAgeSeconds != 0 {
		base.PendingAge = time.Duration(BoundCreditPendingAge.Or(p.Credit.PendingAgeSeconds)) * time.Second
	}
	if base.ProofWindow == 0 || p.Credit.ProofWindow != 0 {
		base.ProofWindow = BoundCreditProofWindow.Or(p.Credit.ProofWindow)
	}
	return base
}

// VersionsConfig returns base with the batch version limit and the
// pending limits this policy asks for (S7-03, S7-04, D351). A base that
// sets KeepVersions (a test) keeps it.
func (p Policy) VersionsConfig(base seriesver.Config) seriesver.Config {
	if base.KeepVersions == 0 || p.Credit.KeepVersions != 0 {
		base.KeepVersions = BoundCreditKeepVersions.Or(p.Credit.KeepVersions)
	}
	base.Pools = p.CreditConfig(base.Pools)
	return base
}

// BoundSeriesCeiling is series_ceiling (D170), settable since D171: the
// largest witness ceiling of a series a policy import may add. 0, the
// default, declines none. It only decides which series this node adds,
// which is a lack of information when it declines, never a verdict on a
// history.
var BoundSeriesCeiling = Bound{"series_ceiling", 1024, 1 << 30, 0}

// BoundPoolCeiling is pool_ceiling (RED-156, D239): the largest pool_size
// of a series this node follows. Each followed pool holds a head table of
// about 64 bytes a credit, so the default, 2^20, holds 64 MiB a pool. A
// series over it is not followed here: a lack of information, never a
// verdict on a history.
var BoundPoolCeiling = Bound{"pool_ceiling", 1024, 1 << 30, 1 << 20}

// The bounty market's settings (D196), settable since Round 37 so the
// market can be turned on and tuned like any limit (GUI-GREEN-062).
// bounty.post and bounty.take are 1 for on and 0 (the default) for off;
// they, and the amounts, take 0 inside their range, where 0 means off or
// not set, so no setting's default lies outside its range (GUI-GREEN-064,
// D202);
// the amounts are in units of the offer's series, at most 2^53 - 1 so a
// front end reads them exactly. The market only changes what this node
// offers, takes and pays, never what any node accepts into a history.
var (
	BoundBountyPost         = Bound{"bounty.post", 0, 1, 0}
	BoundBountyTake         = Bound{"bounty.take", 0, 1, 0}
	BoundBountyMaxOpen      = Bound{"bounty.max_open", 1, MaxBountyOpen, bounty.DefaultMaxOpen}
	BoundBountyMaxAmount    = Bound{"bounty.max_amount", 0, maxSafeAmount, 0}
	BoundBountyBudget       = Bound{"bounty.budget", 0, maxSafeAmount, 0}
	BoundBountyMaxLeases    = Bound{"bounty.max_leases_per_grinder", 1, MaxBountyLeases, bounty.DefaultMaxLeasesPerGrinder}
	BoundBountyLeaseFloor   = Bound{"bounty.lease_floor_seconds", MinBountyLeaseSec, MaxBountyLeaseSec, int(bounty.DefaultLeaseFloor / time.Second)}
	BoundBountyLeaseCeiling = Bound{"bounty.lease_ceiling_seconds", MinBountyLeaseSec, MaxBountyLeaseSec, int(bounty.DefaultLeaseCeiling / time.Second)}
	BoundBountyHeld         = Bound{"bounty.held_offers", 1, MaxBountyHeld, bounty.DefaultHeld}
	BoundBountyMinPrice     = Bound{"bounty.min_price", 0, maxSafeAmount, 0}
	// BoundBountyMaxStrength is the strongest offer this node works as a
	// grinder, in bits; 0 is any (the owner, D202).
	BoundBountyMaxStrength = Bound{"bounty.max_strength", 0, 255, 0}
)

// maxSafeAmount is the largest amount a bounty limit takes: the largest
// whole number a JSON reader with doubles keeps exactly.
const maxSafeAmount = 1<<53 - 1

// bountyBools are the bounty limits kept as true or false.
var bountyBools = map[string]bool{BoundBountyPost.Name: true, BoundBountyTake.Name: true}

// Bounds lists every bounded setting, for docs, the CLI and the GUI.
func Bounds() []Bound {
	return []Bound{BoundMaxBook, BoundBookPerRange, BoundVerifiedPerRange, BoundRetrySeconds, BoundRegistrySeconds,
		BoundCandidateSeconds, BoundPortMapSeconds, BoundHeldReleases, BoundSwitchSettle, BoundWaitMiB, BoundWaitTotalMiB, BoundChaseItemsMiB, BoundChaseItemsRate, BoundPartsPushedMiB, BoundPartsMemoryMiB, BoundPartsMinRateKiB, BoundTopK, BoundMaxAddresses, BoundFlagHistory, BoundLogSeconds, BoundLogSize,
		BoundSeenSize, BoundMaxPending, BoundCreditKeepVersions, BoundCreditMaxPending, BoundCreditPendingPerCredit, BoundCreditPendingAge, BoundCreditPendingTxPerCredit, BoundCreditProofWindow, BoundSeriesCeiling, BoundPoolCeiling,
		BoundBountyPost, BoundBountyTake, BoundBountyMaxOpen, BoundBountyMaxAmount, BoundBountyBudget, BoundBountyMaxLeases,
		BoundBountyLeaseFloor, BoundBountyLeaseCeiling, BoundBountyHeld, BoundBountyMinPrice, BoundBountyMaxStrength}
}

// Check refuses v when it is neither zero (the default) nor in range.
func (b Bound) Check(v int) error {
	if v == 0 || (v >= b.Min && v <= b.Max) {
		return nil
	}
	return fmt.Errorf("%w: %s is %d; it takes %d to %d (0 or left out: %d)", ErrInvalid, b.Name, v, b.Min, b.Max, b.Default)
}

// Or returns v, or the default when v is zero.
func (b Bound) Or(v int) int {
	if v == 0 {
		return b.Default
	}
	return v
}

// Limit is one bounded setting of a node policy: its bound, the value
// node.json gives (0: left out) and the value the node uses.
type Limit struct {
	Name    string `json:"name"`
	Min     int    `json:"min"`
	Max     int    `json:"max"`
	Default int    `json:"default"`
	Set     int    `json:"set"`
	Used    int    `json:"used"`
	// InPlace says whether a running node applies a change of this limit
	// without a reload (InPlace, D168), so a front end need not keep its
	// own list (GUI-GREEN-053).
	InPlace bool `json:"in_place"`
	// Switch marks an on-off setting, 1 on and 0 off (bounty.post,
	// bounty.take), so a front end can draw it as a tick box
	// (GUI-GREEN-063, D200).
	Switch bool `json:"switch,omitempty"`
	// Zero says what 0 (or leaving the limit out) means for this limit,
	// so a reader need not know it per limit (GUI-GREEN-065, D204).
	Zero string `json:"zero"`
}

// zeroMeans says what 0 means for each limit whose default is not
// simply used in its place.
var zeroMeans = map[string]string{
	"series_ceiling":      "no ceiling: every series is added",
	"bounty.post":         "off",
	"p2p.top_k":           "off: no inactive histories listed",
	"bounty.take":         "off",
	"bounty.max_amount":   "not set: posting is refused",
	"bounty.budget":       "not set: posting is refused",
	"bounty.min_price":    "no least price: offers at any price are kept",
	"bounty.max_strength": "any strength",
}

// zero says what 0 means for b.
func (b Bound) zero() string {
	if z, ok := zeroMeans[b.Name]; ok {
		return z
	}
	return fmt.Sprintf("the default, %d", b.Default)
}

// Limits lists every bounded setting of p with its value, in the order
// of Bounds. It is the one list checkBounds checks, so a new bound added
// here is both checked and shown by poon policy limits (GREEN-047).
func (p Policy) Limits() []Limit {
	var out []Limit
	for _, b := range Bounds() {
		v, _ := p.limitGet(b.Name)
		out = append(out, Limit{Name: b.Name, Min: b.Min, Max: b.Max, Default: b.Default, Set: v, Used: b.Or(v), InPlace: InPlace[b.Name], Switch: bountyBools[b.Name], Zero: b.zero()})
	}
	return out
}

// bound returns the Bound a Limit came from.
func (l Limit) bound() Bound { return Bound{l.Name, l.Min, l.Max, l.Default} }

// checkBounds checks every bounded setting of p, and that a range never
// holds more than the whole book.
func (p Policy) checkBounds() error {
	for _, l := range p.Limits() {
		if err := l.bound().Check(l.Set); err != nil {
			return err
		}
	}
	if book, per := BoundMaxBook.Or(p.P2P.MaxBook), BoundBookPerRange.Or(p.P2P.BookPerRange); per > book {
		return fmt.Errorf("%w: p2p.book_per_range (%d) is more than p2p.max_book (%d)", ErrInvalid, per, book)
	}
	return nil
}

// BookLimits returns the peer book limits this policy asks for. The places
// for imported addresses stay a quarter of the book (D158).
func (p Policy) BookLimits() peers.Limits {
	book := BoundMaxBook.Or(p.P2P.MaxBook)
	return peers.Limits{
		MaxRecords:       book,
		PerRange:         BoundBookPerRange.Or(p.P2P.BookPerRange),
		VerifiedPerRange: BoundVerifiedPerRange.Or(p.P2P.VerifiedPerRange),
		Retry:            time.Duration(BoundRetrySeconds.Or(p.P2P.RetrySeconds)) * time.Second,
		MaxUnlisted:      max(1, book/4),
		CandidateAge:     time.Duration(BoundCandidateSeconds.Or(p.P2P.CandidateSeconds)) * time.Second,
	}
}

// retention returns the tracker's retention this policy asks for.
func (p Policy) retention() tracking.Retention {
	t := p.Tracking
	return tracking.Retention{
		FlagHistory:  time.Duration(BoundFlagHistory.Or(t.FlagHistorySeconds)) * time.Second,
		Log:          time.Duration(BoundLogSeconds.Or(t.LogSeconds)) * time.Second,
		LogSize:      BoundLogSize.Or(t.LogSize),
		MaxAddresses: BoundMaxAddresses.Or(t.MaxAddresses),
	}
}

// limitField returns the field of p a bounded setting is kept in; every
// bound of Bounds has one (TestSetLimits).
func (p *Policy) limitField(name string) *int {
	switch name {
	case BoundMaxBook.Name:
		return &p.P2P.MaxBook
	case BoundBookPerRange.Name:
		return &p.P2P.BookPerRange
	case BoundVerifiedPerRange.Name:
		return &p.P2P.VerifiedPerRange
	case BoundRetrySeconds.Name:
		return &p.P2P.RetrySeconds
	case BoundRegistrySeconds.Name:
		return &p.P2P.RegistrySeconds
	case BoundCandidateSeconds.Name:
		return &p.P2P.CandidateSeconds
	case BoundPortMapSeconds.Name:
		return &p.P2P.PortMapSeconds
	case BoundHeldReleases.Name:
		return &p.P2P.HeldReleases
	case BoundSwitchSettle.Name:
		return &p.SwitchSettleSeconds
	case BoundWaitMiB.Name:
		return &p.P2P.WaitMiB
	case BoundWaitTotalMiB.Name:
		return &p.P2P.WaitTotalMiB
	case BoundChaseItemsMiB.Name:
		return &p.P2P.ChaseItemsMiB
	case BoundChaseItemsRate.Name:
		return &p.P2P.ChaseItemsRate
	case BoundPartsPushedMiB.Name:
		return &p.P2P.PartsPushedMiB
	case BoundPartsMemoryMiB.Name:
		return &p.P2P.PartsMemoryMiB
	case BoundPartsMinRateKiB.Name:
		return &p.P2P.PartsMinRateKiB
	case BoundTopK.Name:
		return &p.P2P.TopK
	case BoundSeenSize.Name:
		return &p.SeenSize
	case BoundMaxPending.Name:
		return &p.MaxPending
	case BoundCreditKeepVersions.Name:
		return &p.Credit.KeepVersions
	case BoundCreditMaxPending.Name:
		return &p.Credit.MaxPending
	case BoundCreditPendingPerCredit.Name:
		return &p.Credit.PendingPerCredit
	case BoundCreditPendingAge.Name:
		return &p.Credit.PendingAgeSeconds
	case BoundCreditPendingTxPerCredit.Name:
		return &p.Credit.PendingTxPerCredit
	case BoundCreditProofWindow.Name:
		return &p.Credit.ProofWindow
	case BoundMaxAddresses.Name:
		return &p.Tracking.MaxAddresses
	case BoundFlagHistory.Name:
		return &p.Tracking.FlagHistorySeconds
	case BoundLogSeconds.Name:
		return &p.Tracking.LogSeconds
	case BoundLogSize.Name:
		return &p.Tracking.LogSize
	case BoundSeriesCeiling.Name:
		return &p.SeriesCeiling
	case BoundPoolCeiling.Name:
		return &p.PoolCeiling
	}
	return nil
}

// limitGet returns a bounded setting's value as node.json gives it.
func (p *Policy) limitGet(name string) (int, bool) {
	if f := p.limitField(name); f != nil {
		return *f, true
	}
	return p.bountyLimit(name)
}

// limitSet sets a bounded setting; a value the setting cannot hold (a
// negative amount, an on-off setting other than 0 or 1) is refused.
func (p *Policy) limitSet(name string, v int) error {
	if f := p.limitField(name); f != nil {
		*f = v
		return nil
	}
	return p.setBountyLimit(name, v)
}

// SetLimits sets bounded settings by name (D161; poon policy limits -set):
// 0 puts one back to its default. The result is checked whole, so a
// setting that goes with another (p2p.book_per_range and p2p.max_book)
// may be set in the same call; on an error p is unchanged. It reports
// whether anything changed.
func (p *Policy) SetLimits(set map[string]int) (bool, error) {
	q := *p
	changed := false
	if q.Bounty != nil {
		b := *q.Bounty
		q.Bounty = &b // p's own section is left alone until the end
	}
	for name, v := range set {
		old, ok := q.limitGet(name)
		if !ok {
			return false, fmt.Errorf("%w: %q is not a settable limit (poon policy limits lists them)", ErrInvalid, name)
		}
		if old != v {
			if err := q.limitSet(name, v); err != nil {
				return false, err
			}
			changed = true
		}
	}
	if err := q.checkBounds(); err != nil {
		return false, err
	}
	*p = q
	return changed, nil
}

// Retention returns the tracker's retention bounds this policy asks for.
func (p Policy) Retention() tracking.Retention { return p.retention() }

// InPlace names the bounded settings a running node applies without a
// reload (ORANGE-035's design, accepted by Black in Round 25, D168): the
// peer book's limits and the tracker's retention, which are information,
// and the seen list, which only saves work. Each part ends as a reload
// onto the same node.json would leave it. The others (verified_per_range,
// registry_seconds, max_pending) stay on the reload until each has
// its own in-place path and comparison test: a reload makes every verified
// peer a candidate again, so a lowered verified_per_range holds after a
// reload but not in place.
var InPlace = map[string]bool{
	BoundMaxBook.Name: true, BoundBookPerRange.Name: true,
	BoundRetrySeconds.Name: true, BoundCandidateSeconds.Name: true,
	BoundMaxAddresses.Name: true, BoundFlagHistory.Name: true, BoundLogSeconds.Name: true, BoundLogSize.Name: true,
	BoundSeenSize.Name: true,
	// Read only by a policy import, from node.json.
	BoundSeriesCeiling.Name: true,
}

// ChangedLimits lists the bounded settings whose used value differs
// between old and new, in the order of Bounds.
func ChangedLimits(old, new Policy) []string {
	var out []string
	o := old.Limits()
	for i, l := range new.Limits() {
		if l.Used != o[i].Used {
			out = append(out, l.Name)
		}
	}
	return out
}

// SameButInPlace reports whether a and b differ only in what a running
// node applies without a reload: the bounded settings InPlace names. An
// in-place change of limits is taken only when the node.json on disk and
// the policy the node runs with are the same in all else, so a hand edit
// waiting for a reload is never left unapplied (D168). The grind schedule
// and p2p.peers are compared too: the RPC edits that apply them at once
// write them into the running policy (node.UpdateRunning), so a
// difference there is a hand edit, which waits for the reload (RED-080).
func SameButInPlace(a, b Policy) bool {
	strip := func(p Policy) ([]byte, error) {
		for name := range InPlace {
			*p.limitField(name) = 0
		}
		p.Lowered = nil
		return json.Marshal(p)
	}
	x, err1 := strip(a)
	y, err2 := strip(b)
	return err1 == nil && err2 == nil && bytes.Equal(x, y)
}

// EngineConfig returns the engine configuration this policy asks for:
// the set per credit's bounds, the credit series' pending and version
// limits, and the seen list (S7-03, S7-04, S8-01). versions is the base
// of the batch versions' configuration (a test may set it). The node
// runs with it, and pkg/sim's scenarios run with it at the default
// settings and at the tightest (C51, D623).
func (p Policy) EngineConfig(versions seriesver.Config) engine.Config {
	credit := p.CreditConfig(creditpool.Config{})
	return engine.Config{
		// The set per credit's total (S8-01).
		MaxPending: p.MaxPending, SeenSize: p.SeenSize,
		// One credit's pending transactions (S8-01).
		PendingPerCredit: p.Credit.PendingTxPerCredit,
		// Their age bound is the pending credit entries' (RED-209, D359).
		PendingTxAge: credit.PendingAge,
		Credit:       credit,
		Versions:     p.VersionsConfig(versions),
	}
}

// Tightest returns the default policy with every bounded setting at its
// floor: the tightest a node can run with (C51, D623).
func Tightest() Policy {
	p := Default()
	set := map[string]int{}
	for _, b := range Bounds() {
		set[b.Name] = b.Min
	}
	if _, err := p.SetLimits(set); err != nil {
		panic(err) // every floor is within its bound
	}
	return p
}
