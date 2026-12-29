// Package nodepolicy holds a full node's node policy: every choice a node
// makes for itself, as opposed to the rules every node must follow to agree
// on who owns what. That is which series it knows and which issuers it
// accepts, what it follows, how many inactive branches it keeps, how many
// pending transactions it holds, how it writes to disk and where its local
// RPC listens.
//
// A node policy is a JSON file, node.json, in the node's data directory.
// Package nodepolicy also manages several of them side by side, with the
// design's three operations: save (keep it and pick up where it left off),
// archive (keep it apart; using it again starts from scratch) and delete.
// See Manager.
//
// Nothing here changes what is valid. Two nodes with different node
// policies agree on ownership of everything they both follow.
package nodepolicy

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/fsutil"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/logging"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/portmap"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
)

// Format is the version of the node.json layout this code reads.
const Format = 1

// FileName is the node policy's file name inside a data directory.
const FileName = "node.json"

// DefaultListen is the default address of the local RPC: loopback only.
const DefaultListen = "127.0.0.1:7732"

// DefaultP2PListen is the default address for connections from peers: every
// interface, since peers are on other machines.
const DefaultP2PListen = ":7733"

// TestnetListen and TestnetP2PListen are the ports poon init -testnet
// writes, next to the real network's, so a test node and a real node run
// side by side on one machine (D219).
const (
	TestnetListen    = "127.0.0.1:7734"
	TestnetP2PListen = ":7735"
)

// ErrInvalid marks a node policy that cannot be used as written.
var ErrInvalid = errors.New("nodepolicy: invalid")

// Policy is one node policy.
type Policy struct {
	Format int `json:"format"`
	// Lowered says what Load brought down to a bound lowered since the
	// file was written, for the caller to warn of; it is not saved.
	Lowered []Lowered `json:"-"`
	// unknown holds the settings Load found that this release does not
	// know, for Save to write back (W-1, D184).
	unknown []extra
	// dropped names the unknown settings inside list entries and maps,
	// which Save cannot keep (GREEN-057), and those over a keeping limit
	// (RED-094).
	dropped []string
	// folded names the keys that are a setting's name in another case
	// (RED-093).
	folded []string
	// Series lists the series this node knows. Series information comes
	// from outside the network, never from peers.
	Series []SeriesInfo `json:"series"`
	// Issuers says which series are accepted.
	Issuers Issuers `json:"issuers"`
	// SeriesCeiling, when set, declines a series being added to this
	// policy (by a policy import) whose witness ceiling is not set or
	// above it (D170). Declining is a lack of information, never a
	// verdict on a history, and it never drops a series already listed.
	// 0 declines none. It is a bounded setting (BoundSeriesCeiling), so
	// poon policy limits shows and sets it; poon init writes CeilingLimit
	// in a new node.json (RED-083, D171).
	SeriesCeiling int `json:"series_ceiling,omitempty"`
	// PoolCeiling is the largest pool_size of a series this node
	// follows (BoundPoolCeiling, RED-156, D239): a pool's head table holds
	// about 64 bytes a credit. A listed series over it is refused, so not
	// followed here, never invalid, and an import declines to add one.
	PoolCeiling int `json:"pool_ceiling,omitempty"`
	// Follow lists the scopes this node follows.
	Follow []Follow `json:"follow"`
	// SwitchSettleSeconds is how long a running node waits, once its
	// batch versions select another chain, before switching to the chain
	// selected then (0: default; BoundSwitchSettle, D280).
	SwitchSettleSeconds int `json:"switch_settle_seconds,omitempty"`
	// MaxPending bounds the pending transactions the sets per credit hold
	// in all (0: default; S8-01).
	MaxPending int `json:"max_pending,omitempty"`
	// SeenSize is the size of the seen list (0: default).
	SeenSize int `json:"seen_size,omitempty"`
	// NoSync skips the fsync after each write to the node's logs. Faster; a power
	// loss can then lose the latest items, which peers can send again.
	NoSync bool `json:"no_sync,omitempty"`
	// RPC configures the local control interface.
	RPC RPC `json:"rpc"`
	// P2P configures connections to other full nodes.
	P2P P2P `json:"p2p"`
	// Tracking configures what the node records about its peers.
	Tracking Tracking `json:"tracking,omitempty"`
	// Credit bounds what a node holds of the credit series' batch
	// versions and pending credit entries (step 7, S7-03, S7-04).
	Credit Credit `json:"credit,omitzero"`
	// BatchSources says which outside sources of batches this node uses
	// besides the network, which is always on (S7-02, G17.2a, D353).
	BatchSources BatchSources `json:"batch_sources,omitzero"`
	// Build holds the node's building choices: whether it builds credit
	// entries and pool entries, for which pools and credits, and how it
	// chooses among rival credit entries on one head (S8-03, NP 10, D367).
	Build Build `json:"build,omitzero"`
	// Log chooses how much the node logs and in which form (GREEN-006).
	Log *Log `json:"log,omitempty"`
	// Grind says how the node grinds and which jobs it runs by itself
	// (package grind, M11).
	Grind *Grind `json:"grind,omitempty"`
	// Bounty is the node's part in the bounty market, off by default
	// (D196).
	Bounty *Bounty `json:"bounty,omitempty"`
}

// Grind configures the node's grinding (package grind, decision D109).
type Grind struct {
	// Device is the device grinding uses unless a job names one: "auto"
	// (the default) or an id from poon grind devices ("cpu", "gpu:0").
	Device string `json:"device,omitempty"`
	// Threads is how many threads a search takes (0: the device's
	// default, every CPU core but one).
	Threads int `json:"threads,omitempty"`
	// Jobs start when the node starts and run until it stops: automatic
	// work, or scheduled with hours.
	Jobs []GrindJob `json:"jobs,omitempty"`
}

// IsZero reports whether the section sets nothing, so a node policy can
// leave it out. Every field counts: a section of only one setting was
// dropped when it was saved (GREEN-032).
func (g Grind) IsZero() bool {
	return g.Device == "" && g.Threads == 0 && len(g.Jobs) == 0
}

// GrindJob is a job the node runs by itself (grind.Spec).
type GrindJob struct {
	// Target is "tip" (layers on the selected pool entry), "pending"
	// (credit and pool entries from pending transactions), or a hash with
	// Level and PoolID. A "tx:" target or a hash with no level is listed
	// as refused when the schedule runs (D603).
	Target string     `json:"target"`
	Series *hash.Hash `json:"series,omitempty"`
	Pools  []uint64   `json:"pools,omitempty"`
	Device string     `json:"device,omitempty"`
	// Threads 0 takes the section's.
	Threads int `json:"threads,omitempty"`
	// Hours is a window of the node's local hours, "22-06".
	Hours string `json:"hours,omitempty"`
	// Level and PoolID make the job grind leveled layers on Target, a
	// hash at that level ("pool-entry", "credit-entry" or "transaction")
	// in the pool with that id (S8-08).
	Level  string     `json:"level,omitempty"`
	PoolID *hash.Hash `json:"pool_id,omitempty"`
	// refused and raw: a job this build refuses (W-64, W-72;
	// grindjob.go) and its entry as node.json held it.
	refused, raw string
}

// GrindLimits are the bounds a grind section is checked against, so a
// front end can offer exactly what validates (GUI/Blue's ask, D130).
type GrindLimits struct {
	MaxJobs    int `json:"max_jobs"`
	MaxThreads int `json:"max_threads"`
}

// Limits returns the bounds Grind.Validate checks.
func Limits() GrindLimits {
	return GrindLimits{MaxJobs: MaxGrindJobs, MaxThreads: MaxGrindThreads}
}

// MaxGrindJobs bounds the jobs a node policy may list.
const MaxGrindJobs = 16

// MaxGrindThreads bounds the threads a grind setting may ask for.
const MaxGrindThreads = 1024

// ParseHours reads a window "FROM-TO" of whole local hours, 0 to 23; TO
// may be below FROM, for a window across midnight. "" is every hour.
func ParseHours(s string) (from, to int, err error) {
	if s == "" {
		return 0, 0, nil
	}
	a, b, ok := strings.Cut(s, "-")
	from, e1 := strconv.Atoi(strings.TrimSpace(a))
	to, e2 := strconv.Atoi(strings.TrimSpace(b))
	if !ok || e1 != nil || e2 != nil || from < 0 || from > 23 || to < 0 || to > 23 || from == to {
		return 0, 0, fmt.Errorf("hours %q: give FROM-TO in whole hours 0 to 23, such as 22-06", s)
	}
	return from, to, nil
}

func (g *Grind) validate() error {
	if g == nil {
		return nil
	}
	if g.Threads < 0 || g.Threads > MaxGrindThreads {
		return fmt.Errorf("threads must be 0 to %d", MaxGrindThreads)
	}
	if len(g.Jobs) > MaxGrindJobs {
		return fmt.Errorf("at most %d jobs", MaxGrindJobs)
	}
	for i, j := range g.Jobs {
		if j.refused != "" {
			continue // never runs; kept as it was (W-72)
		}
		switch {
		case j.Target == "tip", j.Target == "pending":
		case strings.HasPrefix(j.Target, "tx:"):
			if _, err := hash.Parse(strings.TrimPrefix(j.Target, "tx:")); err != nil {
				return fmt.Errorf("job %d: tx:TID: %v", i, err)
			}
		default:
			if _, err := hash.Parse(j.Target); err != nil {
				return fmt.Errorf("job %d: target is tip, pending or a hash", i)
			}
		}
		if j.Threads < 0 || j.Threads > MaxGrindThreads {
			return fmt.Errorf("job %d: threads must be 0 to %d", i, MaxGrindThreads)
		}
		if _, _, err := ParseHours(j.Hours); err != nil {
			return fmt.Errorf("job %d: %v", i, err)
		}
	}
	return nil
}

// Tracking is what a node records about its peers and how offences are
// treated. Zero values mean the defaults of package tracking. The records
// themselves are kept in tracking.json next to the policy, so a saved
// policy picks up where it left off.
type Tracking struct {
	// Template is the default tracking template: basic, standard,
	// detailed or a custom one.
	Template string `json:"template,omitempty"`
	// Custom are the user's own templates.
	Custom map[string]tracking.Custom `json:"custom,omitempty"`
	// Groups maps a peer group (priority, backup, candidate, unlisted,
	// inbound, outbound) to a template.
	Groups map[string]string `json:"groups,omitempty"`
	// Peers maps an address to its own template.
	Peers map[string]string `json:"peers,omitempty"`
	// EscalateAt is the flag total at which a peer is tracked with the
	// standard template as well; -1 never.
	EscalateAt float64 `json:"escalate_at,omitempty"`
	// The flag totals at which a peer loses priority, is timed out and is
	// blocked, and how long a timeout and a block last.
	PriorityLimit  float64 `json:"priority_limit,omitempty"`
	TimeoutLimit   float64 `json:"timeout_limit,omitempty"`
	BlockLimit     float64 `json:"block_limit,omitempty"`
	TimeoutSeconds int     `json:"timeout_seconds,omitempty"`
	BlockSeconds   int     `json:"block_seconds,omitempty"`
	// Weights say how much each measure counts towards points.
	Weights *tracking.Weights `json:"weights,omitempty"`
	// StartingPoints are what a newly met peer begins with.
	StartingPoints float64 `json:"starting_points,omitempty"`
	// NoTimeoutMisses stops pings missed during a timeout counting.
	NoTimeoutMisses bool `json:"no_timeout_misses,omitempty"`
	// MaxAddresses bounds the addresses the tracker keeps records for; the
	// oldest with no flag, block or timeout go first. FlagHistorySeconds is
	// how long an expired flag is remembered, so a repeat offence counts
	// more; LogSeconds and LogSize bound each address's detailed log. Zero
	// means the default; see Bounds for each one's range (D159).
	MaxAddresses       int `json:"max_addresses,omitempty"`
	FlagHistorySeconds int `json:"flag_history_seconds,omitempty"`
	LogSeconds         int `json:"log_seconds,omitempty"`
	LogSize            int `json:"log_size,omitempty"`
}

// SeriesInfo is one known series, with the issuer's witness when the series
// names an issuer.
type SeriesInfo struct {
	Params series.Params `json:"params"`
	// IssuerWitness is the hex of the witness's byte form, signing the
	// series' issuer message. Required for a series accepted by issuer.
	IssuerWitness string `json:"issuer_witness,omitempty"`
	// Releases are the batch releases this node knows, in order
	// (series.Series.Releases): every one when the series' batches name
	// their own fields, or only the newest when they follow from the
	// series, since it proves every batch before it.
	Releases []series.Release `json:"releases,omitempty"`
}

// Issuers is the rule for which series a node accepts.
type Issuers struct {
	// Any accepts every listed series, including ones that name no issuer.
	// An issuer witness that is present must still be valid.
	Any bool `json:"any"`
	// Accept lists issuer addresses whose series are accepted, each with a
	// valid issuer witness.
	Accept []hash.Hash `json:"accept,omitempty"`
}

// Follow is one scope: an issuer, a series, some pools of a series or
// some credits of a series. Exactly one of Issuer and Series is set. A series
// with no Pools and no Credits means the whole series, but the pools in
// Except.
type Follow struct {
	Issuer *hash.Hash `json:"issuer,omitempty"`
	Series *hash.Hash `json:"series,omitempty"`
	Pools  []uint64   `json:"pools,omitempty"`
	// Batches lists batches of the series, by number, followed whole:
	// each pool of each (S6-25, D323). A batch not yet released when the
	// node starts is followed from the start after it is.
	Batches []uint64 `json:"batches,omitempty"`
	Credits []uint64 `json:"credits,omitempty"`
	// Except, with a whole series, lists the pools left out of it: all
	// but these (RED-050, D154).
	Except []uint64 `json:"except,omitempty"`
}

// Credit holds the bounded settings of a credit series' batch versions
// and pending credit entries (S7-03, S7-04, D351). None of them can make
// a heavier history or version unacceptable, and none limits by depth
// (G17.4, NP 3, NP 12.1): a version or pending entry dropped over one is
// fetched and taken again when a peer sends it or states it heavier, a
// version heavier than the selected one is never dropped, and a credit
// entry a held pool entry names is never dropped.
type Credit struct {
	// KeepVersions is how many inactive batch chains of a series are
	// kept at Prune besides the selected chain, those heavier than it and
	// those taken since the last Prune (0: default;
	// BoundCreditKeepVersions).
	KeepVersions int `json:"keep_versions,omitempty"`
	// MaxPending is how many pending credit entries each pool keeps (0:
	// default; BoundCreditMaxPending).
	MaxPending int `json:"max_pending,omitempty"`
	// PendingPerCredit is how many pending credit entries one credit
	// keeps (0: default; BoundCreditPendingPerCredit).
	PendingPerCredit int `json:"pending_per_credit,omitempty"`
	// PendingTxPerCredit is how many pending transactions one credit
	// keeps, each valid at the credit's head (S8-01, D357; 0: default;
	// BoundCreditPendingTxPerCredit). A full credit still takes this
	// node's own payment, letting a peer's go.
	PendingTxPerCredit int `json:"pending_tx_per_credit,omitempty"`
	// PendingAgeSeconds is how long a pending credit entry is kept
	// unnamed by any held pool entry before Prune lets it go, oldest first
	// (0: default; BoundCreditPendingAge).
	PendingAgeSeconds int `json:"pending_age_seconds,omitempty"`
	// ProofWindow is how far below the selected tip the view token may
	// ask a head proof as of, in pool entries of the selected history (0:
	// default; BoundCreditProofWindow; RED-214). The full token is served
	// as of any held pool entry.
	ProofWindow int `json:"proof_window,omitempty"`
}

// Build holds the building choices (S8-03, G17.3, NP 10, D367). They
// choose only what this node builds and names in its own entries: what it
// takes, keeps, passes on and selects is the same whatever they say, so a
// peer's heavier history replaces the node's own items as any other (C9,
// G17.4), and nothing here limits by depth. When to build is when the
// owner asks (poon build credit|pool, S8-15); the protocol sets no timer.
type Build struct {
	// Off: the node builds no credit or pool entries, follow only (NP
	// 10, "whether to build"). Layers it grinds on asking are not
	// affected.
	Off bool `json:"off,omitempty"`
	// NoCreditEntries and NoPoolEntries turn off one kind of build.
	NoCreditEntries bool `json:"no_credit_entries,omitempty"`
	NoPoolEntries   bool `json:"no_pool_entries,omitempty"`
	// For lists what the node builds for; empty: everything it follows.
	// A series not listed is not built for (at most MaxBuildScopes).
	For []BuildFor `json:"for,omitempty"`
	// Rivals is the rule among rival pending credit entries on one head
	// that the node's pool entry names: transactions (the default),
	// weight or first-seen (creditpool.Rules). Every rule ranks first by
	// how many of the node's held pending transactions each includes
	// (RED-211, D366), and none reads a weight a peer states but has not
	// proven (RK6.3).
	Rivals string `json:"rivals,omitempty"`
}

// BuildFor is one series the node builds for. With no Pools and no
// Credits it is the whole series. Pools (indexes) names the pools whose
// credit entries and pool entries it builds; Credits (serials) names
// credits whose credit entries it builds, without their pools' pool
// entries unless Pools names those too. Each list holds at most
// MaxBuildList.
type BuildFor struct {
	Series  hash.Hash `json:"series"`
	Pools   []uint64  `json:"pools,omitempty"`
	Credits []uint64  `json:"credits,omitempty"`
}

// MaxBuildScopes bounds build.for, and MaxBuildList each scope's pools and
// credits.
const (
	MaxBuildScopes = 256
	MaxBuildList   = 4096
)

// ErrNotBuilding: the node's building choices leave out the build asked
// for (S8-03). It says nothing of the item: a peer's is taken as before.
var ErrNotBuilding = errors.New("the node's build settings leave this out")

// Rule returns the rival rule b names (the default for "").
func (b Build) Rule() creditpool.Rule {
	r, err := creditpool.ParseRule(b.Rivals)
	if err != nil {
		return creditpool.RuleTransactions
	}
	return r
}

// scope returns the scope of series id, and whether one applies: every
// series when For is empty.
func (b Build) scope(id hash.Hash) (BuildFor, bool) {
	if len(b.For) == 0 {
		return BuildFor{Series: id}, true
	}
	for _, f := range b.For {
		if f.Series == id {
			return f, true
		}
	}
	return BuildFor{}, false
}

// BuildsCredit says whether the node builds credit entries for credit
// serial, in pool k, of series id; else ErrNotBuilding with why.
func (b Build) BuildsCredit(id hash.Hash, k, serial uint64) error {
	if b.Off || b.NoCreditEntries {
		return fmt.Errorf("%w: build.off or build.no_credit_entries is set", ErrNotBuilding)
	}
	f, ok := b.scope(id)
	switch {
	case !ok:
		return fmt.Errorf("%w: build.for does not list series %s", ErrNotBuilding, id.Short())
	case len(f.Pools) == 0 && len(f.Credits) == 0,
		slices.Contains(f.Pools, k), slices.Contains(f.Credits, serial):
		return nil
	}
	return fmt.Errorf("%w: build.for lists neither pool %d nor credit %d", ErrNotBuilding, k, serial)
}

// BuildsPool says whether the node builds pool entries for pool k of
// series id; else ErrNotBuilding with why.
func (b Build) BuildsPool(id hash.Hash, k uint64) error {
	if b.Off || b.NoPoolEntries {
		return fmt.Errorf("%w: build.off or build.no_pool_entries is set", ErrNotBuilding)
	}
	f, ok := b.scope(id)
	switch {
	case !ok:
		return fmt.Errorf("%w: build.for does not list series %s", ErrNotBuilding, id.Short())
	case len(f.Pools) == 0 && len(f.Credits) == 0, slices.Contains(f.Pools, k):
		return nil
	}
	return fmt.Errorf("%w: build.for does not list pool %d", ErrNotBuilding, k)
}

func (b Build) validate() error {
	if _, err := creditpool.ParseRule(b.Rivals); err != nil && !rivalsName.MatchString(b.Rivals) {
		// A well-formed name a newer release may know is taken, and
		// builds by the default rule (W-66, D586); anything else is a
		// mistake in the file.
		return fmt.Errorf("rivals %q: it takes transactions, weight or first-seen (or a newer release's rule: lower-case letters, digits and dashes, at most %d bytes)", b.Rivals, maxRivalsName)
	}
	if len(b.For) > MaxBuildScopes {
		return fmt.Errorf("for lists %d series, at most %d", len(b.For), MaxBuildScopes)
	}
	seen := map[hash.Hash]bool{}
	for i, f := range b.For {
		if f.Series == hash.Zero {
			return fmt.Errorf("for %d names no series", i)
		}
		if seen[f.Series] {
			return fmt.Errorf("for %d lists series %s again", i, f.Series.Short())
		}
		seen[f.Series] = true
		if len(f.Pools) > MaxBuildList || len(f.Credits) > MaxBuildList {
			return fmt.Errorf("for %d lists more than %d pools or credits", i, MaxBuildList)
		}
	}
	return nil
}

// BatchSources are the outside sources of batches a node may use besides
// the network (S7-02, G17.2a, D353; NP "Outside batch sources", AR 6).
// Batches travel through the network like any other data, and that is
// always on: no setting here, or anywhere, stops a node taking a batch a
// peer sends or answering for one. A batch from any source is checked in
// full, as one from a peer, and is then held and passed on like one, so
// it is never preferred to a heavier version from peers.
//
// Working out implied batches is not a setting: an implied batch needs no
// release, and a release of one is refused (series.AddRelease, SB 4.2),
// so working it out from the series is the only way any node knows it. A
// node that did not could never take a history in it, which would make a
// heavier history unacceptable (G17.4).
type BatchSources struct {
	// NoImport turns off manual import: poon batch add, on a
	// running node or on node.json, refuses a release (ErrSourceOff). On
	// by default. Releases the node already keeps in node.json are its
	// own store, not an import, and are read at start whatever this says.
	NoImport bool `json:"no_import,omitempty"`
	// Registry reads the batch file each registry on p2p.registries names
	// (registry.FetchRegistry, S7-10) and takes its batches, checked as
	// from a peer (S7-09). Off by default.
	Registry bool `json:"registry,omitempty"`
	// IssuerSites are batch file locations an issuer publishes (http(s)
	// URLs or files, in the registry batch file format, S7-10), read as a
	// registry's batch file is (S7-09). None by default.
	IssuerSites []string `json:"issuer_sites,omitempty"`
}

// ErrSourceOff marks a batch from an outside source the node policy has
// turned off (BatchSources).
var ErrSourceOff = errors.New("nodepolicy: that outside batch source is off in node policy")

// CheckImport says whether this policy lets a release be imported by hand
// (BatchSources.NoImport).
func (p Policy) CheckImport() error {
	if p.BatchSources.NoImport {
		return fmt.Errorf("%w: batch_sources.no_import is set; a peer can still send the batch, or turn import on again", ErrSourceOff)
	}
	return nil
}

// Log configures the node's log (package logging).
type Log struct {
	// Level is debug, info (the default), warn or error.
	Level string `json:"level,omitempty"`
	// Format is plain (the default: one readable line per event), text
	// (key=value with time and level) or json (one object per line).
	Format string `json:"format,omitempty"`
}

// LogSettings returns the log level and format, empty for the defaults.
func (p Policy) LogSettings() (level, format string) {
	if p.Log == nil {
		return "", ""
	}
	return p.Log.Level, p.Log.Format
}

// RPC configures the local control interface.
type RPC struct {
	// Listen is the TCP address; empty means DefaultListen, "off" disables
	// the interface.
	Listen string `json:"listen,omitempty"`
	// AllowRemote permits a non-loopback Listen address. The interface
	// controls the node, so this is off by default.
	AllowRemote bool `json:"allow_remote,omitempty"`
}

// P2P configures connections to other full nodes. Zero values mean the
// defaults of package p2p.
type P2P struct {
	// Listen is the TCP address for peers; empty means DefaultP2PListen,
	// "off" accepts no connections (the node still dials Peers).
	Listen string `json:"listen,omitempty"`
	// Advertise is the address peers are told to connect to.
	Advertise string `json:"advertise,omitempty"`
	// PortMap asks the router to forward the listen port (D182): "" or
	// "off" never (the default), "auto" tries PCP, NAT-PMP and UPnP in
	// turn, or one of "pcp", "natpmp", "upnp". The router's external
	// address is advertised only once a dial to it reaches this node, and
	// never when Advertise is set. PortMapGateway is the router's IP
	// address; empty means the default route's gateway (Linux only).
	// PortMapSeconds is the lease asked for (p2p.port_map_seconds).
	// AnnounceVersion is what the hello tells peers of this node's
	// release (D186): "" or "release" (the default) its version, "none"
	// nothing, for an owner who would rather peers not know which release
	// runs here. Machine-local.
	AnnounceVersion string `json:"announce_version,omitempty"`
	PortMap         string `json:"port_map,omitempty"`
	PortMapGateway  string `json:"port_map_gateway,omitempty"`
	PortMapSeconds  int    `json:"port_map_seconds,omitempty"`
	// Peers are host:port addresses to stay connected to.
	Peers []string `json:"peers,omitempty"`
	// MaxPeers caps open connections.
	MaxPeers int `json:"max_peers,omitempty"`
	// ChunkSize is the largest reply chunk this node asks for in its
	// peer discovery requests (0: the default, 1 MiB).
	ChunkSize uint32 `json:"chunk_size,omitempty"`
	// NoEntryWeights stops the chase using the stated entry weights peers
	// send to pick which entries to ask layers of (D211): it then walks
	// back through every layer, as before. It changes only which requests
	// this node makes, never what it takes in or selects.
	NoEntryWeights bool `json:"no_entry_weights,omitempty"`
	// HeldReleases is the most releases of one explicit batch chain this
	// node holds ahead of its next batch, until the ones before them
	// arrive (p2p.held_releases, RED-153, D236).
	HeldReleases int `json:"held_releases,omitempty"`
	// WaitMiB and WaitTotalMiB bound the pushed pool items kept while
	// they wait on an ask, per peer and in all, in MiB (0: default;
	// BoundWaitMiB, BoundWaitTotalMiB, D282).
	WaitMiB      int `json:"wait_mib,omitempty"`
	WaitTotalMiB int `json:"wait_total_mib,omitempty"`
	// ChaseItemsMiB bounds the entries kept for the chase, over their
	// sender's roll budget, in MiB, and ChaseItemsRate how many a second
	// are taken in again uncharged (0: default; BoundChaseItemsMiB,
	// BoundChaseItemsRate, C6, D296).
	ChaseItemsMiB  int `json:"chase_items_mib,omitempty"`
	ChaseItemsRate int `json:"chase_items_per_second,omitempty"`
	// ChaseStepsRate bounds the roll steps a second those re-takes may
	// cost the node in all (0: default; BoundChaseStepsRate, RED-185,
	// D297).
	ChaseStepsRate int `json:"chase_steps_per_second,omitempty"`
	// DiscoverySections bounds the scopes of listed peers one discovery
	// request keeps from its reply (0: default; BoundDiscoverySections,
	// RED-191, D321).
	DiscoverySections int `json:"discovery_sections,omitempty"`
	// AsksPerMinute bounds the batch and layers asks a minute this node
	// sends one peer (0: default; BoundAsksPerMinute, W-43, D313).
	AsksPerMinute int `json:"asks_per_minute,omitempty"`
	// PartsPushedMiB, PartsMemoryMiB and PartsMinRateKiB bound items
	// coming in parts unasked: what they hold in all and in memory, and
	// the slowest one may come on average (0: default;
	// BoundPartsPushedMiB, BoundPartsMemoryMiB, BoundPartsMinRateKiB,
	// RED-197, D338, D339).
	PartsPushedMiB  int `json:"parts_pushed_mib,omitempty"`
	PartsMemoryMiB  int `json:"parts_memory_mib,omitempty"`
	PartsMinRateKiB int `json:"parts_min_rate_kib,omitempty"`
	// TopK is how many inactive histories of a pool this node lists in
	// answer to a top K request (0: off; BoundTopK, S6-09, D340).
	TopK int `json:"top_k,omitempty"`
	// CheckSeconds is how often to ask the priority peers of each pool for
	// their stated weight; 0 means the default. The check cannot be turned
	// off: -1, or anything over MaxCheckSeconds, is read as
	// MaxCheckSeconds, so a node whose peers send no notices still finds a
	// heavier history they hold (Black B7, D153).
	CheckSeconds int `json:"check_seconds,omitempty"`
	// Registries are address registry locations (http(s) URLs or files)
	// to find first peers from. None by default: there is no project
	// registry yet.
	Registries []string `json:"registries,omitempty"`
	// MaxOutbound caps the connections the node dials itself.
	MaxOutbound int `json:"max_outbound,omitempty"`
	// AllowLocalPeers lets addresses learned from peers and registries be
	// loopback, private or otherwise not public, and dials them. Off by
	// default (decision D96); turn it on for a network on one machine or
	// one LAN. Addresses in Peers are always dialled.
	AllowLocalPeers bool `json:"allow_local_peers,omitempty"`
	// NoDialImported stops the node trying, when it is short of peers,
	// the unlisted addresses an imported peer file gave it; they are then
	// tried only by poon peer connect (D157).
	NoDialImported bool `json:"no_dial_imported,omitempty"`
	// MaxInbound caps the connections other nodes open to this one; by
	// default MaxPeers less MaxOutbound, -1 for no separate cap.
	MaxInbound int `json:"max_inbound,omitempty"`
	// NoRelay stops the node relaying other nodes' broadcast follow
	// requests; HopLimit is the hop count at which it stops relaying.
	NoRelay  bool `json:"no_relay,omitempty"`
	HopLimit int  `json:"hop_limit,omitempty"`
	// RequestRate caps the discovery requests one peer may send per minute.
	RequestRate int `json:"request_rate,omitempty"`
	// PingSeconds is how often to ping each priority peer; 0 the default,
	// -1 never. Backup peers are pinged a third as often.
	PingSeconds int `json:"ping_seconds,omitempty"`

	// PrioritySlots and BackupSlots are how many priority and backup peers
	// each scope holds; the node dials candidates until they are
	// full.
	PrioritySlots int `json:"priority_slots,omitempty"`
	BackupSlots   int `json:"backup_slots,omitempty"`
	// ReviewSeconds is how often points are compared to move peers
	// between priority and backup; 0 the default, -1 never. Margin is how
	// far a backup must beat the lowest priority peer to replace it.
	ReviewSeconds int     `json:"review_seconds,omitempty"`
	Margin        float64 `json:"margin,omitempty"`
	// UnlistedConns caps inbound connections in no category, such as
	// wallets; -1 allows none.
	UnlistedConns int `json:"unlisted_conns,omitempty"`
	// StrictReturn returns a timed out peer as a backup.
	StrictReturn bool `json:"strict_return,omitempty"`

	// MaxBook bounds the addresses the peer book holds, and BookPerRange
	// those from one network range; a quarter of the book is for imported
	// addresses (D158). VerifiedPerRange bounds the priority and backup
	// peers from one range for one scope. RetrySeconds is the first
	// wait before trying a candidate again after a failure, doubled with
	// each one. RegistrySeconds is the least time between two loads of the
	// registries. CandidateSeconds is how long an address learned from
	// the network and never reached keeps its place against a newer one
	// when the book or its range is full (D160). Zero means the default;
	// see Bounds for each one's range (D159).
	MaxBook          int `json:"max_book,omitempty"`
	BookPerRange     int `json:"book_per_range,omitempty"`
	VerifiedPerRange int `json:"verified_per_range,omitempty"`
	RetrySeconds     int `json:"retry_seconds,omitempty"`
	RegistrySeconds  int `json:"registry_seconds,omitempty"`
	CandidateSeconds int `json:"candidate_seconds,omitempty"`
}

// MaxCheckSeconds is the longest a node waits between asking its
// priority peers for their stated weight (D153). The check is how a node
// learns of a heavier history its peers hold without telling it, so it is
// never off; an hour costs one small request per priority peer per pool.
const MaxCheckSeconds = 3600

// Default returns a node policy that knows no series and follows nothing.
// Issuers.Any is on, because there is no project issuer yet (decision D24).
func Default() Policy {
	return Policy{Format: Format, Issuers: Issuers{Any: true}}
}

// ListenAddr returns the RPC address, or "" when the interface is off.
func (p Policy) ListenAddr() string {
	switch p.RPC.Listen {
	case "":
		return DefaultListen
	case "off":
		return ""
	}
	return p.RPC.Listen
}

// P2PListenAddr returns the address for peers, or "" when the node accepts
// none.
func (p Policy) P2PListenAddr() string {
	switch p.P2P.Listen {
	case "":
		return DefaultP2PListen
	case "off":
		return ""
	}
	return p.P2P.Listen
}

// Validate checks the policy for mistakes that would stop a node from
// starting. It does not check issuer witnesses; Accepted does.
func (p Policy) Validate() error {
	if p.Format != Format {
		return fmt.Errorf("%w: format %d, this node reads %d", ErrInvalid, p.Format, Format)
	}
	if err := checkText(p); err != nil {
		return err
	}
	if err := logging.Check(p.LogSettings()); err != nil {
		return fmt.Errorf("%w: log: %v", ErrInvalid, err)
	}
	if err := p.Grind.validate(); err != nil {
		return fmt.Errorf("%w: grind: %v", ErrInvalid, err)
	}
	if err := p.Bounty.validate(); err != nil {
		return fmt.Errorf("%w: bounty: %v", ErrInvalid, err)
	}
	if err := p.Build.validate(); err != nil {
		return fmt.Errorf("%w: build: %v", ErrInvalid, err)
	}
	for i, f := range p.Follow {
		if (f.Issuer == nil) == (f.Series == nil) {
			return fmt.Errorf("%w: follow %d must name exactly one of issuer and series", ErrInvalid, i)
		}
		if f.Issuer != nil && (len(f.Pools) > 0 || len(f.Batches) > 0 || len(f.Credits) > 0 || len(f.Except) > 0) {
			return fmt.Errorf("%w: follow %d: an issuer has no pools, batches, credits or except", ErrInvalid, i)
		}
		if len(f.Except) > 0 && (len(f.Pools) > 0 || len(f.Batches) > 0 || len(f.Credits) > 0) {
			return fmt.Errorf("%w: follow %d: except goes with a whole series, not with pools or credits", ErrInvalid, i)
		}
	}
	if addr := p.ListenAddr(); addr != "" {
		host, _, err := net.SplitHostPort(addr)
		if err != nil {
			return fmt.Errorf("%w: rpc listen %q: %v", ErrInvalid, addr, err)
		}
		if !p.RPC.AllowRemote && !isLoopback(host) {
			return fmt.Errorf("%w: rpc listen %q is not a loopback address; set allow_remote to permit it", ErrInvalid, addr)
		}
	}
	if addr := p.P2PListenAddr(); addr != "" {
		if _, _, err := net.SplitHostPort(addr); err != nil {
			return fmt.Errorf("%w: p2p listen %q: %v", ErrInvalid, addr, err)
		}
	}
	if a := p.P2P.Advertise; a != "" {
		if _, _, err := net.SplitHostPort(a); err != nil {
			return fmt.Errorf("%w: p2p advertise %q: %v", ErrInvalid, a, err)
		}
	}
	switch p.P2P.AnnounceVersion {
	case "", "release", "none":
	default:
		return fmt.Errorf("%w: p2p announce_version %q: it takes release or none", ErrInvalid, p.P2P.AnnounceVersion)
	}
	if !portmap.ValidMethod(p.P2P.PortMap) {
		return fmt.Errorf("%w: p2p port_map %q: it takes off, %s", ErrInvalid, p.P2P.PortMap, strings.Join(portmap.Methods, ", "))
	}
	if g := p.P2P.PortMapGateway; g != "" {
		if _, err := netip.ParseAddr(g); err != nil {
			return fmt.Errorf("%w: p2p port_map_gateway %q is not an IP address", ErrInvalid, g)
		}
	}
	for _, a := range p.P2P.Peers {
		if _, _, err := net.SplitHostPort(a); err != nil {
			return fmt.Errorf("%w: p2p peer %q: %v", ErrInvalid, a, err)
		}
	}
	if p.P2P.MaxPeers < 0 || p.P2P.CheckSeconds < -1 || p.P2P.PingSeconds < -1 || p.P2P.ReviewSeconds < -1 ||
		p.P2P.MaxOutbound < 0 || p.P2P.MaxInbound < -1 || p.P2P.HopLimit < 0 || p.P2P.RequestRate < 0 || p.P2P.PrioritySlots < 0 ||
		p.P2P.BackupSlots < 0 || p.P2P.Margin < 0 || p.P2P.UnlistedConns < -1 {
		return fmt.Errorf("%w: p2p limits must not be negative", ErrInvalid)
	}
	if err := p.checkBounds(); err != nil {
		return err
	}
	if _, err := tracking.New(p.TrackingConfig(), ""); err != nil {
		return fmt.Errorf("%w: tracking: %v", ErrInvalid, err)
	}
	t := p.Tracking
	if t.PriorityLimit < 0 || t.TimeoutLimit < 0 || t.BlockLimit < 0 || t.TimeoutSeconds < 0 || t.BlockSeconds < 0 || t.EscalateAt < -1 {
		return fmt.Errorf("%w: tracking limits must not be negative", ErrInvalid)
	}
	for _, r := range p.P2P.Registries {
		if strings.TrimSpace(r) == "" {
			return fmt.Errorf("%w: p2p registry location is empty", ErrInvalid)
		}
	}
	if len(p.BatchSources.IssuerSites) > MaxIssuerSites {
		return fmt.Errorf("%w: batch_sources.issuer_sites lists %d locations, at most %d", ErrInvalid, len(p.BatchSources.IssuerSites), MaxIssuerSites)
	}
	for _, r := range p.BatchSources.IssuerSites {
		if strings.TrimSpace(r) == "" {
			return fmt.Errorf("%w: batch_sources issuer site location is empty", ErrInvalid)
		}
		// An http, https or file:// URL, or a plain path (RED-207).
		if i := strings.Index(r, "://"); i >= 0 {
			if s := strings.ToLower(r[:i]); s != "http" && s != "https" && s != "file" {
				return fmt.Errorf("%w: batch_sources issuer site %q: only http, https or file locations", ErrInvalid, r)
			}
		}
	}
	return nil
}

// MaxIssuerSites bounds batch_sources.issuer_sites.
const MaxIssuerSites = 256

// TrackingConfig returns the tracking settings this policy asks for.
func (p Policy) TrackingConfig() tracking.Config {
	t := p.Tracking
	c := tracking.Config{
		Default: t.Template, Custom: t.Custom, Groups: t.Groups, Peers: t.Peers,
		StartingPoints: t.StartingPoints, NoTimeoutMisses: t.NoTimeoutMisses,
	}
	d := tracking.DefaultConfig()
	c.EscalateAt = d.EscalateAt
	switch {
	case t.EscalateAt < 0:
		c.EscalateAt = 0
	case t.EscalateAt > 0:
		c.EscalateAt = t.EscalateAt
	}
	c.Limits = d.Limits
	if t.PriorityLimit > 0 {
		c.Limits.Priority = t.PriorityLimit
	}
	if t.TimeoutLimit > 0 {
		c.Limits.TimeOut = t.TimeoutLimit
	}
	if t.BlockLimit > 0 {
		c.Limits.Block = t.BlockLimit
	}
	if t.TimeoutSeconds > 0 {
		c.Limits.TimeOutFor = time.Duration(t.TimeoutSeconds) * time.Second
	}
	if t.BlockSeconds > 0 {
		c.Limits.BlockFor = time.Duration(t.BlockSeconds) * time.Second
	}
	if t.Weights != nil {
		c.Weights = *t.Weights
	}
	c.Retain = p.retention()
	return c
}

func isLoopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// Accepted is a known series the node accepts.
type Accepted struct {
	Series *series.Series
	// Issuer is the verified issuer, if the series names one and its
	// witness checked.
	Issuer *hash.Hash
	// ReleaseErr says why a release node.json keeps for the series was
	// not used. The series is followed with the batches proven without it
	// (RED-073).
	ReleaseErr error
}

// Refused is a listed series the node does not accept, and why.
type Refused struct {
	Index  int
	Reason error
}

// Build builds the series si lists and adds the releases it keeps, in
// order. A kept release is information the node was given: the first one
// that does not check is left out with every release after it, and said
// in release, and the series is built with the batches proven without
// them, never refused for them (RED-073). Every place that reads a listed
// series builds it here, so each sees the same batches the running node
// does (RED-072).
func (si SeriesInfo) Build() (s *series.Series, release error, err error) {
	s, err = series.New(si.Params)
	if err != nil {
		return nil, nil, err
	}
	for _, r := range si.Releases {
		if _, rerr := s.AddRelease(r); rerr != nil {
			release = fmt.Errorf("release of batch %d: %w", r.Batch.Serial, rerr)
			break
		}
	}
	return s, release, nil
}

// ID returns the id of the series si lists, without taking its releases.
func (si SeriesInfo) ID() (hash.Hash, error) {
	s, err := series.New(si.Params)
	if err != nil {
		return hash.Hash{}, err
	}
	return s.ID(), nil
}

// SetReleases makes rs the kept releases of series id, with no check: the
// caller took each into the series it runs, which checked it (RED-154).
// It reports whether the policy lists the series.
func (p *Policy) SetReleases(id hash.Hash, rs []series.Release) bool {
	for i, si := range p.Series {
		if sid, err := si.ID(); err == nil && sid == id {
			p.Series = slices.Clone(p.Series)
			p.Series[i].Releases = rs
			return true
		}
	}
	return false
}

// Accepted builds every listed series and applies the issuer rule. A series
// that cannot be built, is unreadable at this node, or is not accepted is
// listed in refused rather than failing the whole policy, so one bad series
// does not stop a node.
func (p Policy) Accepted() (accepted []Accepted, refused []Refused) {
	allow := map[hash.Hash]bool{}
	for _, a := range p.Issuers.Accept {
		allow[a] = true
	}
	for i, si := range p.Series {
		if err := p.declinesPools(si.Params); err != nil {
			refused = append(refused, Refused{i, err})
			continue
		}
		s, relErr, err := si.Build()
		if err != nil {
			refused = append(refused, Refused{i, err})
			continue
		}
		var issuer *hash.Hash
		if si.IssuerWitness != "" {
			w, err := DecodeWitness(si.IssuerWitness)
			if err == nil {
				err = s.CheckIssuer(w)
			}
			if err != nil {
				refused = append(refused, Refused{i, fmt.Errorf("issuer witness: %w", err)})
				continue
			}
			iss := si.Params.Issuer
			issuer = &iss
		}
		switch {
		case issuer != nil && allow[*issuer]:
		case p.Issuers.Any:
		case issuer == nil && si.Params.AllowIssuer && allow[si.Params.Issuer]:
			refused = append(refused, Refused{i, errors.New("issuer accepted, but the series has no issuer witness")})
			continue
		default:
			refused = append(refused, Refused{i, errors.New("issuer not accepted")})
			continue
		}
		accepted = append(accepted, Accepted{Series: s, Issuer: issuer, ReleaseErr: relErr})
	}
	return accepted, refused
}

// EncodeWitness returns the hex form of a witness used in node.json.
func EncodeWitness(w policy.Witness) string {
	enc := encoding.NewWriter(w.Size())
	w.Encode(enc)
	return hex.EncodeToString(enc.Bytes())
}

// CeilingLimit is the largest witness ceiling poon series new and poon init
// take without being forced, and the line above which an import, poon
// series info and poon doctor warn (D170, D171): one witness up to 4 MiB
// checks in about 3 s of one core. series_ceiling is off (0) unless the
// node sets it; nothing writes it by default (the owner, 2026-11-04).
const CeilingLimit = 4 << 20

// CeilingWarning says why a series' witness ceiling is worth a warning,
// or "" when it is not: it sets none, or one above CeilingLimit, so one
// witness can take seconds and hundreds of MB to check (RED-083). It
// refuses nothing.
func CeilingWarning(sp series.Params) string {
	switch {
	case sp.MaxWitness == series.NoLimit:
		return "the series sets no witness ceiling: one witness can take seconds and hundreds of MB to check"
	case sp.MaxWitness > CeilingLimit:
		return fmt.Sprintf("the series' witness ceiling is %d bytes, above %d: one witness can take seconds to check", sp.MaxWitness, CeilingLimit)
	}
	return ""
}

// DeclinesSeries reports why the policy declines to add a series with
// params sp (SeriesCeiling, D170), or nil when it takes it.
func (p Policy) DeclinesSeries(sp series.Params) error {
	if err := p.declinesPools(sp); err != nil {
		return err
	}
	switch c := p.SeriesCeiling; {
	case c == 0:
		return nil
	case sp.MaxWitness == series.NoLimit:
		return fmt.Errorf("the series sets no witness ceiling, and series_ceiling is %d", c)
	case sp.MaxWitness > uint64(c):
		return fmt.Errorf("the series' witness ceiling is %d, above series_ceiling %d", sp.MaxWitness, c)
	}
	return nil
}

// declinesPools reports why the policy does not follow a series with
// params sp because of its pool size (PoolCeiling, RED-156), or nil.
func (p Policy) declinesPools(sp series.Params) error {
	if c := BoundPoolCeiling.Or(p.PoolCeiling); sp.PoolSize > uint64(c) {
		return fmt.Errorf("%w: its pool_size is %d, above pool_ceiling %d (each followed pool holds a head table of about 64 bytes a credit; poon policy limits -set pool_ceiling=N follows larger pools)", ErrPoolCeiling, sp.PoolSize, c)
	}
	return nil
}

// ErrPoolCeiling: the node policy does not follow a series with pools this
// large (pool_ceiling). It is never a verdict on the series.
var ErrPoolCeiling = errors.New("not followed here")

// DecodeWitness reads the hex form written by EncodeWitness.
func DecodeWitness(s string) (policy.Witness, error) {
	b, err := hex.DecodeString(s)
	if err != nil {
		return policy.Witness{}, err
	}
	r := encoding.NewReader(b)
	w := policy.DecodeWitness(r)
	if err := r.Finish(); err != nil {
		return policy.Witness{}, err
	}
	return w, nil
}

// lower brings a value over a bound that was lowered since it was
// written down to the new bound, and says what it changed. A file that
// was valid when it was written stays one a node opens: a lowered bound
// is enforced on every write (Save, the RPC, the CLI, the GUI) and only
// clamped on a read (RED-025, D128).
func (p *Policy) lower() []Lowered {
	var notes []Lowered
	if c := p.P2P.CheckSeconds; c < 0 || c > MaxCheckSeconds {
		notes = append(notes, Lowered{Field: "p2p.check_seconds", Was: c, Now: MaxCheckSeconds})
		p.P2P.CheckSeconds = MaxCheckSeconds
	}
	return notes
}

// Lowered is one value Load brought down to a bound lowered since the
// file was written: the field, as named in node.json, the value written
// and the value used.
type Lowered struct {
	Field string `json:"field"`
	Was   int    `json:"was"`
	Now   int    `json:"now"`
}

// String says what was lowered, for a warning.
func (l Lowered) String() string {
	if l.Was < 0 {
		return fmt.Sprintf("%s %d would turn it off, which it no longer can: %d is used", l.Field, l.Was, l.Now)
	}
	return fmt.Sprintf("%s %d is over the most, %d: %d is used", l.Field, l.Was, l.Now, l.Now)
}

// SameApplied reports whether p and q differ only in what a running node
// takes in without a reload: the grind section, which the schedule
// commands apply at once (D125). Anything else that differs needs a
// reload to take effect (GREEN-037).
func (p Policy) SameApplied(q Policy) bool {
	p.Grind, q.Grind = nil, nil
	a, errA := json.Marshal(p)
	b, errB := json.Marshal(q)
	return errA == nil && errB == nil && string(a) == string(b)
}

// Load reads and validates a node policy file. A value over a bound
// lowered since the file was written is brought down to it, and noted in
// Lowered.
func Load(path string) (Policy, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return Policy{}, err
	}
	var p Policy
	if err := json.Unmarshal(b, &p); err != nil {
		return Policy{}, fmt.Errorf("%w: %s: %v", ErrInvalid, path, err)
	}
	if err := followUnknown(b); err != nil {
		return Policy{}, fmt.Errorf("%s: %w", path, err)
	}
	p.Lowered = p.lower()
	if err := p.Validate(); err != nil {
		return Policy{}, fmt.Errorf("%s: %w", path, err)
	}
	f := unknownSettings(b)
	p.unknown, p.folded = f.kept, f.folded
	p.dropped = append(droppedSettings(b), f.over...)
	trustChecked(filepath.Dir(path), p)
	return p, nil
}

// Save validates p and writes it to path atomically.
func Save(path string, p Policy) error {
	if err := p.Validate(); err != nil {
		return err
	}
	b, err := placeRefused(p, func(p Policy) ([]byte, error) {
		b, err := json.MarshalIndent(p, "", "  ")
		if err == nil && len(p.unknown) > 0 {
			b = indentKept(b, p.unknown)
		}
		return b, err
	})
	if err != nil {
		return err
	}
	// Each writer has its own temporary file, synced before the rename,
	// so concurrent writers never tear the file, and a crash leaves the old
	// or the new one (RED-013, decision D114; now shared, D148).
	if err := fsutil.WriteFile(path, append(b, '\n'), 0o600); err != nil {
		return err
	}
	SaveChecked(filepath.Dir(path), p)
	return nil
}

// ReleaseAdded is what AddRelease did with a release.
type ReleaseAdded struct {
	Series hash.Hash `json:"series"`
	// Batch is the batch the release releases.
	Batch uint64 `json:"batch"`
	// Batches is how many batches now exist at the node.
	Batches uint64 `json:"batches"`
	// Credits is the number of credits that now exist.
	Credits uint64 `json:"credits"`
	// Added is true when the release was new and kept; false when the
	// policy already knew that batch.
	Added bool `json:"added"`
	// Taken is true when node.AddRelease added the release to the series
	// the running node's engine runs, or to its batch versions for a
	// rival; false when another call took it first. It is not printed.
	Taken bool `json:"-"`
	// Rival is true for a release of another version of an explicit
	// chain than the one the node runs: Added then means it is now held
	// in the series' batch versions and kept in versions.json, not
	// node.json; the batches and credits are those of the chain the node
	// runs (D266).
	Rival bool `json:"rival,omitempty"`
	// Switched is true when the node's batch versions now select another
	// chain, written to node.json: the node reloads to run it (D270).
	Switched bool `json:"switched,omitempty"`
}

// ErrSeriesNotListed: a release names a series the policy does not list.
var ErrSeriesNotListed = errors.New("the node policy does not list that series (add it with poon init -series FILE)")

// CheckRelease checks r in full against the series p lists, as it stands
// with the releases it keeps, changing nothing. It can take r's batch
// number of hashes the first time in a process, so a caller that holds a
// lock checks first, without it, and then adds: implied batch ids are
// shared in the process, so AddRelease after it costs no more hashing
// (RED-075).
func (p Policy) CheckRelease(r series.Release) error {
	return p.CheckReleaseContext(context.Background(), r)
}

// CheckReleaseContext is CheckRelease that stops when ctx is done
// (GUI-028).
func (p Policy) CheckReleaseContext(ctx context.Context, r series.Release) error {
	for _, si := range p.Series {
		s, _, err := si.Build()
		if err != nil || s.ID() != r.Batch.Series {
			continue
		}
		return s.CheckReleaseContext(ctx, r)
	}
	return fmt.Errorf("%w: %s", ErrSeriesNotListed, r.Batch.Series.Short())
}

// AddRelease keeps r with the releases of its series when it is valid and
// releases a batch the node did not hold. A release is always
// checked in full here, also one of a batch already known, so a forged
// release is never answered as fine (RED-074); only the peer path takes a
// known batch without the hashing. A kept release that does not check is
// replaced by a valid one (RED-073). An invalid release is refused and
// nothing changes.
func (p *Policy) AddRelease(r series.Release) (ReleaseAdded, error) {
	for i, si := range p.Series {
		// Matched by id before it is built, so the releases of the other
		// listed series are not checked again (RED-154).
		if id, err := si.ID(); err != nil || id != r.Batch.Series {
			continue
		}
		// A kept release that does not check is left out by Build, so a
		// valid r replaces it.
		s, _, err := si.Build()
		if err != nil || s.ID() != r.Batch.Series {
			continue
		}
		if err := s.CheckRelease(r); err != nil {
			return ReleaseAdded{}, err
		}
		added, err := s.AddRelease(r)
		if err != nil {
			return ReleaseAdded{}, err
		}
		if added {
			p.Series[i].Releases = s.Releases()
		}
		return ReleaseAdded{Series: s.ID(), Batch: r.Batch.Serial, Batches: s.Batches(), Credits: s.Credits(), Added: added}, nil
	}
	return ReleaseAdded{}, fmt.Errorf("%w: %s", ErrSeriesNotListed, r.Batch.Series.Short())
}
