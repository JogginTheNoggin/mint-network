// Package p2p connects full nodes over TCP. It implements forwarding (the
// design's "Forwarding" document) and history data requests ("History
// Data"): a node pushes every item it keeps to its peers that cover the
// pool, serves requests from its active history, and catches up when a peer
// states a heavier weight than its own.
//
// The rules it follows:
//   - an item is forwarded only after the node checked and kept it, only to
//     peers whose coverage includes it, and never back to its sender;
//   - data the node asked for is never forwarded; after a switch the node
//     may send a notice (its new tip and stated weight) instead;
//   - every message carries the sender's stated weight, which is only ever
//     a reason to ask, never weight;
//   - requests are answered from the active history only, within the
//     asker's limits, in chunks of whole items;
//   - a node asks only by entries it holds or hashes the same peer sent,
//     and switches only on weight it computed itself.
//
// It also finds peers (the design's "Peer Discovery and Management" and
// "Address Registries"): a connection is only a peer for the scopes
// this node checked with its own follow request; broadcast follow requests
// are relayed by followers with a return path; peers are pinged; and a
// connection manager keeps enough verified peers per scope, picking
// candidates from the peer book, peer lists, follow replies, the archive
// and address registries.
//
// And it manages them (the design's "Peer Categories and Ranking", "Peer
// Tracking and Telemetry" and "Chasing Heavier Histories"): each verified
// peer is a priority or backup peer for a scope, or waits as a
// candidate, and moves between them at reviews by points from package
// tracking; requests and data are handled in queues by the sender's
// category; offences become flags that can time out or block an address;
// and a stated weight above the node's own goes to the chase queue of
// package chase, ordered by evidence, and is chased from cheap to costly:
// hashes, then provisional layers, then entries.
package p2p

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/bounty"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/brand"
	"io"
	"log/slog"
	"net"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/engine"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/logging"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/peers"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tracking"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Protocol is the protocol version this package speaks in its hello.
const Protocol = 1

// Config holds the p2p settings, all node policy. Zero values mean the
// provisional defaults in DefaultConfig.
type Config struct {
	// ID, when not zero, is the node id this host says in its hello; zero
	// draws a fresh one. A node keeps one id for its process, across
	// reloads, so held offers, leases and records by id survive a reload
	// (RED-126). It is not an identity (RED-114).
	ID hash.Hash
	// Bounty is the node's bounty book (D196); nil when its policy neither
	// posts nor takes, so the host does not list the feature and ignores
	// the market's messages.
	Bounty *bounty.Book
	// Reload, when set, makes the node apply its node policy again: the
	// host asks for it when it cannot take a release in place (D168).
	Reload func()
	// Listen is the TCP address for inbound connections; empty means none.
	Listen string
	// Advertise is the address peers are told to connect to; empty means
	// none is given, unless a confirmed port mapping gives one (PortMap).
	Advertise string
	// PortMap asks the router for an inbound mapping of the listen port
	// (D182): "" or "off" never (the default), "auto" tries PCP, NAT-PMP
	// and UPnP in turn, or one of "pcp", "natpmp", "upnp". The external
	// address the router reports is advertised only after a dial to it
	// reaches this node's own hello, and never when Advertise is set.
	PortMap string
	// PortMapGateway is the router's IP address; empty means the default
	// route's gateway (found on Linux only).
	PortMapGateway string
	// PortMapLease is the lifetime asked for a mapping; it is renewed at
	// half of what the router grants.
	PortMapLease time.Duration
	// PortMapper makes the mappings; nil means a portmap.Client. Tests
	// put a fake here.
	PortMapper PortMapper
	// Peers are addresses to keep connected to.
	Peers []string
	// MaxPeers caps open connections, inbound and outbound together.
	MaxPeers int
	// ChunkSize is the largest reply chunk this node asks for in its peer
	// discovery requests. 0: 1 MiB.
	ChunkSize uint32
	// NoEntryWeights stops the chase using peers' stated entry weights to
	// pick the entries it asks layers of (D211).
	NoEntryWeights bool
	// HeldReleases caps the releases of one explicit batch chain held
	// ahead of the next batch, waiting for the ones before them (RED-153,
	// D236). 0: 4096.
	HeldReleases int
	// CheckEvery is how often to ask the priority peers of each pool for
	// their stated weight (negative: never), so a node hears it is behind
	// in a quiet pool.
	CheckEvery time.Duration
	// RequestWindow is how long request ids are remembered and how old a
	// request's time may be; ClockSkew is how far ahead it may be.
	RequestWindow time.Duration
	ClockSkew     time.Duration
	// Redial is the first wait before reconnecting to a configured peer;
	// it doubles up to MaxRedial.
	Redial    time.Duration
	MaxRedial time.Duration
	// QueueSize is how many messages may wait to be sent to one peer. A
	// peer that falls further behind is disconnected.
	QueueSize int
	// Agent names this software in hellos.
	Agent string
	// HideRelease sends an empty release in hellos rather than this
	// build's (p2p.announce_version none, D186).
	HideRelease bool
	// editHello, set only by tests, changes the hello sent.
	editHello func(*wire.Hello)
	// tipsMax and unplacedMax, set only by tests (SetTipsMax,
	// SetUnplacedMax), lower maxTips and maxUnplaced for this host; 0
	// keeps them (CU-13, D592).
	tipsMax, unplacedMax int
	// layersAskTTL, set only by tests (SetLayersAskTTL), shortens how
	// long a layers ask waits for its answer before it is stale; 0 keeps
	// askTTL (CU-13, D592).
	layersAskTTL time.Duration
	// releasesPace, set only by tests (SetReleasesPace), raises
	// releasePace for this host; 0 keeps it (CU-13, D592).
	releasesPace int

	// Book is the peer book; nil keeps one in memory.
	Book *peers.Book
	// Registries are address registry locations (URLs or files).
	Registries []string
	// RegistryBatches reads the batch file each registry names and takes
	// its batches; IssuerSites are batch file locations an issuer
	// publishes, read the same way (S7-09, node policy batch_sources,
	// D354). Each batch is checked in full as one from a peer.
	RegistryBatches bool
	IssuerSites     []string
	// MaxOutbound caps connections this node dials itself.
	MaxOutbound int
	// AllowLocalPeers lets addresses learned from peers and registries be
	// loopback, private, link-local or otherwise not public, and lets the
	// connection manager dial them. Off by default, so another party cannot
	// make the node connect into its own network (decision D96). Addresses
	// in Peers are always dialled. Local test networks turn it on.
	AllowLocalPeers bool
	// NoDialImported keeps the unlisted addresses of an imported peer
	// file (peers.Unlisted) out of the connection manager: they are tried
	// only when the owner asks (D157). By default the manager tries them
	// when a policy is short of peers, after its own candidates and the
	// archive, before asking peers and registries.
	NoDialImported bool
	// MaxInbound caps connections other nodes open to this one. By
	// default it is MaxPeers less MaxOutbound, so that inbound connections
	// cannot take the slots the node keeps for peers it chose itself
	// (decision D75). Negative: no inbound cap besides MaxPeers.
	MaxInbound int
	// ManageEvery is how often the connection manager runs (negative:
	// never; then only listed peers are dialled).
	ManageEvery time.Duration
	// BroadcastEvery is the least time between two broadcast follow
	// requests for one scope; RegistryEvery between two loads of the
	// registries.
	BroadcastEvery time.Duration
	RegistryEvery  time.Duration
	// FollowTimeout is how long to wait for answers to a follow request.
	FollowTimeout time.Duration
	// NoRelay stops this node relaying broadcast follow requests.
	NoRelay bool
	// HopLimit is the hop count at which this node stops relaying.
	HopLimit int
	// RequestRate caps the follow, peer list and ping requests a peer may
	// send per minute; more are dropped.
	RequestRate int
	// PingEvery is how often to ping each priority peer for each credit
	// policy (negative: never), and BackupPingEvery each backup peer;
	// MaxMisses unanswered pings in a row end the peering for that policy.
	PingEvery       time.Duration
	BackupPingEvery time.Duration
	MaxMisses       int

	// Slots are the priority and backup slots per scope and the
	// ranking rules; the connection manager dials candidates while they
	// are not full.
	Slots peers.Slots
	// ReviewEvery is how often points are compared and peers moved
	// between priority and backup (negative: never).
	ReviewEvery time.Duration
	// InactiveAfter archives a priority or backup peer not heard from for
	// that long.
	InactiveAfter time.Duration
	// DenialLimit denials in the activity window bar a peer from priority.
	DenialLimit int
	// StrictReturn returns a timed out peer as a backup, so it must earn
	// priority again; by default it returns to the categories it had.
	StrictReturn bool
	// UnlistedConns caps inbound connections in no category (wallets,
	// light nodes, unverified full nodes); negative: none.
	UnlistedConns int
	// QueueShares are how many messages each queue (priority, backup,
	// candidate, unlisted) may take in one round, so lower queues are not
	// starved; QueueLimit is how many may wait in each, and QueueBytes
	// how many bytes of messages (RED-103): a queue over either drops a
	// new message, except that an empty queue always takes one.
	QueueShares [4]int
	QueueLimit  int
	QueueBytes  int
	// WaitBytes and WaitBytesTotal bound the bytes of the pool items kept
	// waiting on asks, per peer and in all (RED-177): 0 is the default
	// (DefaultWaitBytes, DefaultWaitBytesTotal), below 0 keeps none, and
	// each is held to its ceiling (MaxWaitBytes, MaxWaitBytesTotal). An
	// item past them is dropped, and its sender sends it again.
	WaitBytes      int
	WaitBytesTotal int
	// ChaseItemBytes bounds the bytes of the credit and pool entries kept
	// over their sender's roll budget for the chase, one peer keeping a
	// quarter at most: 0 is DefaultChaseItemBytes, below 0 keeps none, and
	// it is held to MaxChaseItemBytes. ChaseItemRate is how many a second
	// the chase takes in again, uncharged: 0 is DefaultChaseItemRate, held
	// to MaxChaseItemRate (C6, D296).
	ChaseItemBytes int
	ChaseItemRate  int
	// ChaseStepRate is how many roll steps a second the chase's re-takes
	// may cost this node, in all: 0 is DefaultChaseStepRate, held to
	// MaxChaseStepRate. One roll over it passes in a second with nothing
	// else spent (RED-185, D297).
	ChaseStepRate int
	// DiscoverySections is how many scopes of listed peers one discovery
	// request keeps from its reply, across its chunks: 0 is
	// DefaultDiscoverySections, held to MinDiscoverySections and
	// MaxDiscoverySections (RED-191, D321).
	DiscoverySections int

	// Tracker records what peers do; nil keeps records in memory with the
	// default template.
	Tracker *tracking.Tracker
	// RequestPace is how many requests a chase sends one peer in
	// RequestPaceWindow before it yields its turn and goes on later from
	// where it stopped. It is under the request budget peers keep by
	// default (tracking budget "request", 600 a minute): over that budget
	// a peer drops requests unanswered, the chase times out and loses what
	// it took in, and a long enough branch is never reached (D115,
	// ORANGE-018). Negative: no pacing.
	RequestPace int
	// AskPace is how many batch and layers asks a minute this node sends
	// one peer, at most, and only while the chase's window to it has
	// room (W-43, D313): 0 is DefaultAskPace, held to MaxAskPace.
	AskPace int
	// RequestPaceWindow is the window RequestPace counts over: the
	// default request budget's window (one minute).
	RequestPaceWindow time.Duration
	// PartsDir is where large entries are put together from their parts
	// ("": the system's temporary directory; RED-016).
	PartsDir string
	// PartsReserve is the free space a large entry's parts never take
	// from their disk; the reserve is the larger of it and 2% of the
	// disk. At the reserve a fetch waits and goes on later (RED-022,
	// D123). 0: 1 GiB.
	PartsReserve uint64
	// PartsPushed bounds the bytes, in memory and on disk, of all items
	// coming in parts that this node did not ask for, and an address
	// range's share of them is an eighth (at least two frames), so pushes
	// never take the room the node's own fetches need. PartsMemory bounds
	// those of them held in memory; past it a verified peer's parts go to
	// disk. PartsMinRate is the slowest an item in parts may come on
	// average, after a grace of partsGrace; a slower one ends its
	// connection (RED-197, D338). 0: 1 GiB (at least 64 MiB), 256 MiB (at
	// least 16 MiB) and 16 KiB/s (held to 1 KiB/s..1 MiB/s).
	PartsPushed, PartsMemory uint64
	PartsMinRate             uint64
	// TopK is how many inactive histories of a pool this node lists in
	// answer to a top K request (S6-09, D340); 0, the default, is off.
	TopK int
	// PartsOver is the largest entry item a reply carries whole; a larger
	// one is sent in parts on request (consensus audit P1, D117). It is at
	// most, and by default, what one frame can hold.
	PartsOver int

	// Log receives connection events. Nil discards them.
	Log io.Writer
	// Logger, if set, is used instead of a plain logger on Log; the
	// daemon passes the node's (node.Logger), which follows the node
	// policy's log section.
	Logger *slog.Logger
}

// DefaultConfig returns the provisional defaults.
func DefaultConfig() Config {
	return Config{
		MaxPeers:      32,
		ChunkSize:     1 << 20,
		CheckEvery:    time.Minute,
		RequestWindow: 10 * time.Minute,
		ClockSkew:     2 * time.Minute,
		Redial:        2 * time.Second,
		MaxRedial:     5 * time.Minute,
		QueueSize:     4096,
		Agent:         brand.Agent,

		MaxOutbound:     8,
		ManageEvery:     30 * time.Second,
		BroadcastEvery:  5 * time.Minute,
		RegistryEvery:   time.Hour,
		FollowTimeout:   5 * time.Second,
		HopLimit:        8,
		RequestRate:     120,
		PingEvery:       2 * time.Minute,
		BackupPingEvery: 6 * time.Minute,
		MaxMisses:       3,

		Slots:             peers.DefaultSlots(),
		ReviewEvery:       10 * time.Minute,
		InactiveAfter:     30 * time.Minute,
		DenialLimit:       3,
		UnlistedConns:     8,
		QueueShares:       [4]int{8, 4, 2, 1},
		QueueLimit:        1024,
		QueueBytes:        DefaultQueueBytes,
		RequestPace:       480,
		RequestPaceWindow: time.Minute,
	}
}

func (c *Config) fill() {
	d := DefaultConfig()
	if c.PortMapLease <= 0 {
		c.PortMapLease = DefaultPortMapLease
	}
	if c.MaxPeers == 0 {
		c.MaxPeers = d.MaxPeers
	}
	if c.ChunkSize == 0 {
		c.ChunkSize = d.ChunkSize
	}
	if c.CheckEvery == 0 {
		c.CheckEvery = d.CheckEvery
	}
	if c.RequestWindow == 0 {
		c.RequestWindow = d.RequestWindow
	}
	if c.ClockSkew == 0 {
		c.ClockSkew = d.ClockSkew
	}
	if c.Redial == 0 {
		c.Redial = d.Redial
	}
	if c.MaxRedial == 0 {
		c.MaxRedial = d.MaxRedial
	}
	if c.QueueSize == 0 {
		c.QueueSize = d.QueueSize
	}
	if c.Agent == "" {
		c.Agent = d.Agent
	}
	if c.Log == nil {
		c.Log = io.Discard
	}
	if c.MaxOutbound == 0 {
		c.MaxOutbound = d.MaxOutbound
	}
	if c.MaxInbound == 0 {
		c.MaxInbound = c.MaxPeers - c.MaxOutbound
	}
	if c.MaxInbound <= 0 || c.MaxInbound > c.MaxPeers {
		c.MaxInbound = c.MaxPeers
	}
	if c.ManageEvery == 0 {
		c.ManageEvery = d.ManageEvery
	}
	if c.BroadcastEvery == 0 {
		c.BroadcastEvery = d.BroadcastEvery
	}
	if c.RegistryEvery == 0 {
		c.RegistryEvery = d.RegistryEvery
	}
	if c.FollowTimeout == 0 {
		c.FollowTimeout = d.FollowTimeout
	}
	if c.HopLimit == 0 {
		c.HopLimit = d.HopLimit
	}
	if c.RequestRate == 0 {
		c.RequestRate = d.RequestRate
	}
	if c.PingEvery == 0 {
		c.PingEvery = d.PingEvery
	}
	if c.BackupPingEvery == 0 {
		c.BackupPingEvery = 3 * c.PingEvery
	}
	if c.MaxMisses == 0 {
		c.MaxMisses = d.MaxMisses
	}
	if c.Slots == (peers.Slots{}) {
		c.Slots = d.Slots
	}
	if c.ReviewEvery == 0 {
		c.ReviewEvery = d.ReviewEvery
	}
	if c.InactiveAfter == 0 {
		c.InactiveAfter = d.InactiveAfter
	}
	if c.DenialLimit == 0 {
		c.DenialLimit = d.DenialLimit
	}
	if c.UnlistedConns == 0 {
		c.UnlistedConns = d.UnlistedConns
	}
	if c.QueueShares == ([4]int{}) {
		c.QueueShares = d.QueueShares
	}
	if c.QueueLimit == 0 {
		c.QueueLimit = d.QueueLimit
	}
	if c.QueueBytes == 0 {
		c.QueueBytes = d.QueueBytes
	}
	c.WaitBytes = waitBudget(c.WaitBytes, DefaultWaitBytes, MaxWaitBytes)
	c.WaitBytesTotal = waitBudget(c.WaitBytesTotal, DefaultWaitBytesTotal, MaxWaitBytesTotal)
	c.ChaseItemBytes = waitBudget(c.ChaseItemBytes, DefaultChaseItemBytes, MaxChaseItemBytes)
	c.ChaseItemRate = chaseItemRate(c.ChaseItemRate)
	c.ChaseStepRate = chaseStepRate(c.ChaseStepRate)
	c.DiscoverySections = discoverySections(c.DiscoverySections)
	c.AskPace = askPace(c.AskPace)
	if c.RequestPace == 0 {
		c.RequestPace = d.RequestPace
	}
	if c.RequestPaceWindow < paceBuckets {
		c.RequestPaceWindow = d.RequestPaceWindow
	}
	if c.HeldReleases <= 0 {
		c.HeldReleases = 4096
	}
	if c.PartsOver <= 0 || c.PartsOver > maxWhole {
		c.PartsOver = maxWhole
	}
	if c.PartsReserve == 0 {
		c.PartsReserve = 1 << 30
	}
	switch {
	case c.PartsPushed == 0:
		c.PartsPushed = 1 << 30
	case c.PartsPushed < minPartsPushed:
		c.PartsPushed = minPartsPushed
	}
	switch {
	case c.PartsMemory == 0:
		c.PartsMemory = 256 << 20
	case c.PartsMemory < wire.MaxFrame:
		c.PartsMemory = wire.MaxFrame
	}
	switch {
	case c.PartsMinRate == 0:
		c.PartsMinRate = 16 << 10
	case c.PartsMinRate < 1<<10:
		c.PartsMinRate = 1 << 10
	case c.PartsMinRate > 1<<20:
		c.PartsMinRate = 1 << 20
	}
}

// poolInfo is what the host knows about one followed pool.
type poolInfo struct {
	key     engine.PoolKey
	s       *series.Series
	section wire.Section
}

// Host runs the p2p side of one node.
type Host struct {
	// checkRot is where the weight check's rotation through pools with
	// no work goes on from (checkPools; only checkLoop touches it).
	checkRot int
	// rel coalesces releases passed on by peers (RED-078).
	rel releaseQueue
	// chain holds and takes the releases of explicit batch chains
	// (RED-153).
	chain chainQueue

	// bwait holds the bounty takes and claims waiting for answers (D196).
	bwait bountyWaits

	// stranded remembers the pending transactions taken while no peer
	// could be sent them (RED-145).
	stranded strandedSet

	// retakes are the versions taken again on a stated weight, on
	// probation until their weight here is known (RED-194, D332).
	retakes retakeProbe
	joins   partJoins // items coming in parts, node-wide (RED-197)
	// extAsked counts the extension asks this node sent (S6-08, D339).
	extAsked atomic.Int64
	// extStopped counts the extensions whose paging stopped because the
	// last pool entry sent was not held (C28, D340).
	extStopped atomic.Int64
	// searches are the layered search marks (RED-221, D511); searchDone,
	// searchSkipped and searchSegments count searches finished, skipped
	// on a clean mark, and segments after the first.
	searches       searchMarks
	searchDone     atomic.Int64
	searchSkipped  atomic.Int64
	searchSegments atomic.Int64
	// tipsTold paces the tips re-sent after a catch-up, tipsResent
	// counts them (D518).
	tipsTold   tipsTold
	tipsResent atomic.Int64
	// chainGate, set by a test only, is called by the chain worker
	// before it takes batch k of series id, with n releases for it.
	chainGate atomic.Pointer[func(id hash.Hash, k uint64, n int)]
	// extRetried counts the extension asks asked again unanswered (S6-09).
	extRetried atomic.Int64
	// cc is the regular check of credit-series pools; ccChased and
	// ccFallbacks count the extension asks its chases and the near
	// fallback sent (S6-21, C29, D342).
	cc                    creditChecks
	ccChased, ccFallbacks atomic.Int64
	// unplaced are the pools a walk back waited on, weighed by the regular
	// check until placed or shown lighter (C43, D408); the counters count
	// pools noted, left unnoted at the bound, placed and shown lighter.
	unplaced                                                     unplacedPools
	unplacedNoted, unplacedFull, unplacedPlaced, unplacedLighter atomic.Int64
	// tipsBad, statedShort and statsBad count weight replies whose tips
	// contradict themselves, tips stated heavier than their entries show
	// here, and stated entry weights that failed a cheap check (S6-09,
	// S6-10, D340).
	tipsBad, statedShort, statsBad atomic.Int64
	// statedPlain counts credit items sent plain, with no stat, to a peer
	// at entry-weights 2, as the stat would take them past one frame
	// (W-56, D342).
	statedPlain atomic.Int64
	// diskWait is when the node began to wait for disk space for an item
	// sent in parts (unix nanos), 0 when it is not waiting (noteDiskWait).
	diskWait atomic.Int64
	// partsJoined counts the credit items this node joined from parts.
	partsJoined atomic.Uint64
	// stated keeps the stated form of the items lately written, so an
	// item passed on to many peers is decoded, hashed and weighed once
	// (ORANGE-084).
	statedOnce statedCache
	// withheld are the rivals taken as answers and not announced
	// (RED-179).
	withheld withheldSet
	// layerPush is the versions whose release is pushed again after a
	// batch layer (S9-26, batchlayerpass.go).
	layerPush layerPushes
	// withheldItems are the credit and pool entries taken as requested
	// and not passed on, so another peer's push of one passes it on
	// (C18.1, D290).
	withheldItems withheldSet
	// order holds items behind a run of releases not yet announced
	// (S6-18, D316).
	order runOrder
	// scopeMu guards the hello's scope list, worked out once (W-50).
	scopeMu   sync.Mutex
	scopeDone bool
	scopeKept []wire.Section5
	// chaseItems are the credit and pool entries kept over their sender's
	// roll budget, for the chase to take in again (C6, D296).
	chaseItems itemChase
	// entryAsks names, by entry ask, the peer it was last sent to, so the
	// same ask is not sent to another peer while it is live (D292);
	// askMu guards it, taken only inside a peer's lock or alone.
	askMu     sync.Mutex
	entryAsks map[askKey]entryAsk
	// walkSteps counts the links walkFreshLocked follows, under askMu:
	// what the hand-on timer costs (RED-184, D295), for tests.
	walkSteps uint64
	// deferredN counts the entry asks every peer holds back (D294), so
	// the hand-on timer looks at no peer while there are none.
	deferredN atomic.Int64
	// quickest is the quickest first answer to an entry ask seen from
	// any peer since quickestAt, kept for askTTL, in nanoseconds; askMu
	// guards quickestAt (ORANGE-080, hedge).
	quickest   atomic.Int64
	quickestAt time.Time
	// waitTotal is the bytes of the pool items every peer keeps waiting
	// on asks (RED-177).
	waitTotal atomic.Int64
	// chaseSteps is the roll steps the chase's re-takes spent this
	// second (RED-185, D297).
	chaseSteps chaseSteps

	n   *node.Node
	cfg Config
	id  hash.Hash
	log *slog.Logger
	// recvLines caps the debug line for each received message.
	recvLines lineCap

	coverage []wire.Section
	// idxMu guards the pool index: byPoolID, byKey and sorted. Pools of a
	// large series followed whole (big) are added as they come into use
	// (RED-049, D154); every other followed pool is indexed by New.
	idxMu    sync.RWMutex
	byPoolID map[hash.Hash]*poolInfo
	byKey    map[engine.PoolKey]*poolInfo
	sorted   []*poolInfo // byKey in order, nil when to be built again
	big      map[hash.Hash]*series.Series
	// chasing holds, by pool id, the records of pools of a big series that
	// a chase was offered in and nothing has been kept in yet. They are not
	// in the index: a stated weight is only a claim, and a claim must not
	// add to what the node keeps for good (RED-057, D156). sweepChasing
	// drops a record once the chase queue holds no group for its pool.
	chasing map[hash.Hash]*poolInfo
	issuers map[hash.Hash]hash.Hash // series id → issuer (zero if none)

	tr    *tracking.Tracker
	inbox *inbox
	wake  chan struct{} // the chase loop has work

	mu    sync.Mutex
	peers map[string]*peer
	// placeMu makes placing a newly verified peer in a category (place,
	// then setCategory) one step against other placements; taken before
	// any peer's mu.
	placeMu sync.Mutex
	nodeIDs map[hash.Hash]string
	reqs    *idCache
	ln      net.Listener
	ctx     context.Context
	wg      sync.WaitGroup
	// wgMu guards stopping, set once Run waits for its goroutines, so no
	// goroutine is added while it waits (see spawn).
	wgMu     sync.Mutex
	stopping bool

	book      *peers.Book
	dialing   map[string]bool                 // addresses being dialled
	paths     map[hash.Hash]returnPath        // relayed requests: where replies go
	bcast     map[hash.Hash]chan wire.Message // this node's broadcasts awaiting replies
	sent      map[hash.Hash]sentReply         // peer list replies kept for missing chunks
	lastBcast map[wire.Section]time.Time
	lastReg   time.Time
	lastBatch time.Time
	selfAddrs map[string]bool // addresses found to lead back to this node
	// mapped is the address a confirmed port mapping gives (D182), or nil;
	// pm is what poon status shows of the mapping.
	mapped atomic.Pointer[string]
	pmMu   sync.Mutex
	pm     PortMapStatus
	pmGW   string // PortMapStatus.Gateway, under pmMu
	// helloing counts accepted connections whose hello is not done
	// (RED-100).
	helloing atomic.Int32
	// gapAsks counts the requests the chase made about entries a sender
	// states more weight for (D211), for tests and status.
	gapAsks atomic.Uint64
	// dropLog is when the inbox's drops were last logged (unix nanos).
	dropLog atomic.Int64
	// probes are the dial-back tokens confirmSelf waits on (RED-090).
	probeMu sync.Mutex
	probes  map[string]chan struct{}
	// configured are the addresses in cfg.Peers, dialled whatever their
	// range; read-only after New.
	configured map[string]bool
}

// New prepares a host for n. Run starts it.
func New(n *node.Node, cfg Config) (*Host, error) {
	cfg.fill()
	h := &Host{
		n: n, cfg: cfg,
		byPoolID: map[hash.Hash]*poolInfo{},
		byKey:    map[engine.PoolKey]*poolInfo{},
		issuers:  map[hash.Hash]hash.Hash{},
		tr:       cfg.Tracker,
		wake:     make(chan struct{}, 1),
		peers:    map[string]*peer{},
		nodeIDs:  map[hash.Hash]string{},
		reqs:     newIDCache(cfg.RequestWindow),
		book:     cfg.Book,
		dialing:  map[string]bool{},
		paths:    map[hash.Hash]returnPath{},
		bcast:    map[hash.Hash]chan wire.Message{},
		sent:     map[hash.Hash]sentReply{},

		lastBcast: map[wire.Section]time.Time{},
		selfAddrs: map[string]bool{},
		probes:    map[string]chan struct{}{},

		configured: map[string]bool{},
	}
	h.log = cfg.Logger
	if h.log == nil {
		h.log, _ = logging.New(cfg.Log, "", "")
	}
	h.log = h.log.With(logging.Component, "p2p")
	if h.book == nil {
		h.book, _ = peers.Open("", peers.Limits{})
	}
	if h.tr == nil {
		h.tr, _ = tracking.New(tracking.Config{}, "")
	}
	h.inbox = newInbox(cfg.QueueShares, cfg.QueueLimit, cfg.QueueBytes)
	// Blocked addresses never come back as candidates.
	h.book.SetRefuse(func(addr string) bool { return h.tr.Status(addr, time.Now()).Blocked })
	h.id = cfg.ID
	if h.id.IsZero() {
		if _, err := rand.Read(h.id[:]); err != nil {
			return nil, err
		}
	}
	eng := n.Engine()
	perSeries := map[hash.Hash]int{}
	known := map[hash.Hash]*series.Series{}
	h.big = map[hash.Hash]*series.Series{}
	h.chasing = map[hash.Hash]*poolInfo{}
	for _, id := range eng.FollowedSeries() {
		s, _ := eng.Series(id)
		known[id] = s
		var iss hash.Hash
		if p := s.Params(); p.AllowIssuer {
			iss = p.Issuer
		}
		h.issuers[id] = iss
		if eng.FollowsWhole(id) && s.PoolCount() >= engine.ListAll {
			h.big[id] = s
		}
	}
	h.byPoolID = map[hash.Hash]*poolInfo{}
	h.byKey = map[engine.PoolKey]*poolInfo{}
	// Every pool of an ordinary follow, without a list of every pool
	// first (RED-046). A large series followed whole is indexed by the
	// pools in use: at start those ListedPools lists, in use on the credit
	// path (RED-236, D624), and later those an item is kept or chased in
	// (RED-049, D154).
	for id, s := range known {
		if h.big[id] != nil {
			continue
		}
		eng.EachFollowedPoolOf(id, func(k engine.PoolKey) {
			h.indexLocked(h.makePool(s, k))
			perSeries[k.Series]++
		})
	}
	for _, k := range eng.ListedPools() {
		if s := h.big[k.Series]; s != nil {
			h.indexLocked(h.makePool(s, k))
		}
	}
	// Coverage: a whole series (all but its Except too) or one where every
	// pool is followed, else pools.
	ids := make([]hash.Hash, 0, len(known))
	for id := range known {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].Less(ids[j]) })
	for _, id := range ids {
		s := known[id]
		if eng.FollowsWhole(id) || uint64(perSeries[id]) == s.PoolCount() {
			h.coverage = append(h.coverage, wire.SeriesSection(h.issuers[id], id))
			continue
		}
		for _, pi := range h.sortedPools() {
			if pi.key.Series == id {
				h.coverage = append(h.coverage, pi.section)
			}
		}
	}
	h.trimCoverage()
	for _, a := range cfg.Peers {
		h.configured[a] = true
		if err := h.book.Add(a, h.coverage, peers.FromConfig, time.Now()); err != nil {
			// Said, not dropped: the owner's peer would never be dialled
			// (RED-067).
			h.log.Warn("configured peer not in the peer book", "addr", a, "err", err)
		}
	}
	n.Observe(h.onKept)
	n.ObserveCreditItems(h.onBuilt)
	n.ObserveBatchLayers(h.onBatchLayer)
	return h, nil
}

// trimCoverage cuts the coverage to the engine.MaxSections sections a
// hello and a follow request carry, keeping the first in order (series by
// id, whole series before pools), with one log line naming what was cut.
// A follow list that grew past it (issuer follows that gained series, a
// batch that grew on a switch) never stops the host from starting. Only
// what this node announces is cut: every pool is still indexed and
// followed, so items and asks for it are still taken, the regular check's
// sweep still weighs it (C44, D417), and every version's pools are still
// weighed (C9, C13.2) (RED-217, D428).
func (h *Host) trimCoverage() {
	if len(h.coverage) <= engine.MaxSections {
		return
	}
	cut := h.coverage[engine.MaxSections:]
	var series, pools int
	seen := map[hash.Hash]bool{}
	for _, c := range cut {
		if c.Depth <= 2 {
			series++
		} else {
			pools++
		}
		seen[c.Series] = true
	}
	names := make([]hash.Hash, 0, len(seen))
	for id := range seen {
		names = append(names, id)
	}
	sort.Slice(names, func(i, j int) bool { return names[i].Less(names[j]) })
	short := make([]string, 0, min(len(names), 8))
	for _, id := range names[:min(len(names), 8)] {
		short = append(short, id.Short())
	}
	h.log.Warn("follow list needs more sections than a node announces; the last ones are not announced, but are still followed (follow whole series, or fewer pools)", "sections", len(h.coverage), "announced", engine.MaxSections, "cut_series", series, "cut_pools", pools, "of_series", len(names), "series", strings.Join(short, ","))
	h.coverage = slices.Clip(h.coverage[:engine.MaxSections])
}

// makePool returns the pool record of pool k of series s.
func (h *Host) makePool(s *series.Series, k engine.PoolKey) *poolInfo {
	return &poolInfo{key: k, s: s, section: wire.PoolSection(h.issuers[k.Series], k.Series, s.PoolID(k.Index))}
}

// indexLocked adds pi to the index; New calls it before the host runs,
// index after.
func (h *Host) indexLocked(pi *poolInfo) {
	h.byPoolID[pi.section.Pool] = pi
	h.byKey[pi.key] = pi
	delete(h.chasing, pi.section.Pool)
	h.sorted = nil
}

// index adds a pool of a large series followed whole to the index once
// it is in use, and returns the indexed record.
func (h *Host) index(pi *poolInfo) *poolInfo {
	h.idxMu.Lock()
	defer h.idxMu.Unlock()
	if have := h.byKey[pi.key]; have != nil {
		return have
	}
	h.indexLocked(pi)
	return pi
}

// poolByKey returns the indexed pool k, or, for a pool of a large series
// followed whole that is not indexed yet, nil.
func (h *Host) poolByKey(k engine.PoolKey) *poolInfo {
	h.idxMu.RLock()
	defer h.idxMu.RUnlock()
	return h.byKey[k]
}

// poolByID returns the indexed pool with the given pool id.
func (h *Host) poolByID(id hash.Hash) *poolInfo {
	h.idxMu.RLock()
	defer h.idxMu.RUnlock()
	return h.byPoolID[id]
}

// resolveBig finds, for a section of a large series followed whole that
// is not indexed, the pool a transaction's credit names, checked against
// the section's pool id. The record is not indexed: that waits until an
// item is kept or a branch is chased in the pool (RED-049).
func (h *Host) resolveBig(sec wire.Section, serial uint64) *poolInfo {
	s := h.big[sec.Series]
	if s == nil || sec.Depth != 3 || serial >= s.Credits() || sec.Issuer != h.issuers[sec.Series] {
		return nil
	}
	k := engine.PoolKey{Series: sec.Series, Index: s.PoolOf(serial)}
	if s.PoolID(k.Index) != sec.Pool || !h.n.Engine().Follows(k) {
		return nil
	}
	return h.makePool(s, k)
}

// sortedPools returns the indexed pools in order. The list is built once
// and again only after a pool is added, not for every peer and check
// (RED-049); callers must not change it.
func (h *Host) sortedPools() []*poolInfo {
	h.idxMu.RLock()
	out := h.sorted
	h.idxMu.RUnlock()
	if out != nil {
		return out
	}
	h.idxMu.Lock()
	defer h.idxMu.Unlock()
	if h.sorted != nil {
		return h.sorted
	}
	out = make([]*poolInfo, 0, len(h.byKey))
	for _, pi := range h.byKey {
		out = append(out, pi)
	}
	sort.Slice(out, func(i, j int) bool {
		if c := out[i].key.Series.Compare(out[j].key.Series); c != 0 {
			return c < 0
		}
		return out[i].key.Index < out[j].key.Index
	})
	h.sorted = out
	return out
}

// ID returns this run's random node id.
func (h *Host) ID() hash.Hash { return h.id }

// Addr returns the address the host listens on, once Run has started, or
// "".
func (h *Host) Addr() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.ln == nil {
		return ""
	}
	return h.ln.Addr().String()
}

// Run listens, keeps the configured peers connected and checks pools
// until ctx is done. ready, if set, is called once listening has started.
func (h *Host) Run(ctx context.Context, ready func()) error {
	h.mu.Lock()
	h.ctx = ctx
	h.mu.Unlock()
	if h.cfg.Listen != "" {
		ln, err := net.Listen("tcp", h.cfg.Listen)
		if err != nil {
			return err
		}
		h.mu.Lock()
		h.ln = ln
		h.mu.Unlock()
		h.log.Info("listening", "addr", ln.Addr().String())
		h.wg.Add(1)
		go h.acceptLoop(ln)
	}
	for _, addr := range h.cfg.Peers {
		h.wg.Add(1)
		go h.dialLoop(ctx, addr)
	}
	if h.cfg.CheckEvery > 0 {
		h.wg.Add(1)
		go h.checkLoop(ctx)
	}
	if h.cfg.ManageEvery > 0 {
		h.wg.Add(1)
		go h.manageLoop(ctx)
	}
	if h.cfg.PingEvery > 0 {
		h.wg.Add(1)
		go h.pingLoop(ctx)
	}
	if h.cfg.ReviewEvery > 0 {
		h.wg.Add(1)
		go h.reviewLoop(ctx)
	}
	h.wg.Add(3)
	go h.workLoop(ctx)
	go h.askLoop(ctx)
	go h.chaseItemsLoop(ctx)
	if h.portMapOn() {
		h.wg.Add(1)
		go h.portMapLoop(ctx)
	}
	if ready != nil {
		ready()
	}
	<-ctx.Done()
	h.stopReleases()
	h.mu.Lock()
	if h.ln != nil {
		h.ln.Close()
	}
	for _, p := range h.peers {
		p.close(errors.New("shutting down"))
	}
	h.mu.Unlock()
	h.inbox.close()
	h.wgMu.Lock()
	h.stopping = true
	h.wgMu.Unlock()
	h.wg.Wait()
	err := h.book.Save()
	if terr := h.tr.Save(); err == nil {
		err = terr
	}
	return err
}

// spawn runs f in a goroutine Run waits for, unless Run is already
// waiting: a goroutine started from outside one Run tracks (Connect, from
// the RPC) must not be added once the count may have reached zero. It
// reports whether f was started.
func (h *Host) spawn(f func()) bool {
	h.wgMu.Lock()
	defer h.wgMu.Unlock()
	if h.stopping {
		return false
	}
	h.wg.Add(1)
	go func() {
		defer h.wg.Done()
		f()
	}()
	return true
}

func (h *Host) acceptLoop(ln net.Listener) {
	defer h.wg.Done()
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		h.mu.Lock()
		full := h.fullLocked(false)
		h.mu.Unlock()
		remote := c.RemoteAddr().String()
		// Connections still saying hello are capped too: each may hold a
		// hello frame's worth of memory until its hello or helloTimeout
		// (RED-100).
		busy := int(h.helloing.Load()) >= h.cfg.MaxInbound
		if full || busy || !h.tr.Status(remote, time.Now()).Allowed() {
			h.tr.Connection(remote, "refused", time.Now())
			c.Close()
			continue
		}
		h.helloing.Add(1)
		if !h.spawn(func() { h.runInbound(c) }) {
			h.helloing.Add(-1)
			c.Close()
			return
		}
	}
}

// fullLocked reports whether a new connection, inbound or outbound, would
// pass a cap. h.mu is held.
func (h *Host) fullLocked(outbound bool) bool {
	if len(h.peers) >= h.cfg.MaxPeers {
		return true
	}
	if outbound {
		return false
	}
	in := 0
	for _, p := range h.peers {
		if !p.outbound {
			in++
		}
	}
	return in >= h.cfg.MaxInbound
}

// dialLoop keeps a listed peer connected, whatever the connection
// manager does.
func (h *Host) dialLoop(ctx context.Context, addr string) {
	defer h.wg.Done()
	h.mu.Lock()
	h.dialing[addr] = true
	h.mu.Unlock()
	wait := h.cfg.Redial
	for ctx.Err() == nil {
		start := time.Now()
		err := h.dial(ctx, addr)
		if err != nil {
			h.log.Info("dial failed", "addr", addr, "err", err)
		}
		if time.Since(start) > h.cfg.MaxRedial {
			wait = h.cfg.Redial // it was up for a good while; retry soon
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		if wait *= 2; wait > h.cfg.MaxRedial {
			wait = h.cfg.MaxRedial
		}
	}
}

// dial connects to addr and runs the connection until it closes.
func (h *Host) dial(ctx context.Context, addr string) error {
	if st := h.tr.Status(addr, time.Now()); !st.Allowed() {
		return fmt.Errorf("address is timed out or blocked")
	}
	d := net.Dialer{Timeout: 10 * time.Second, KeepAlive: 15 * time.Second}
	c, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	return h.runConn(c, true, addr)
}

// Connect dials addr once and runs the connection in the background. It
// returns once the peer has answered the follow requests (or failed to).
func (h *Host) Connect(addr string) error {
	h.mu.Lock()
	ctx := h.ctx
	h.mu.Unlock()
	if ctx == nil {
		return errors.New("p2p: host not running")
	}
	if st := h.tr.Status(addr, time.Now()); !st.Allowed() {
		return errBlocked
	}
	d := net.Dialer{Timeout: 10 * time.Second, KeepAlive: 15 * time.Second}
	c, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	ready := make(chan error, 1)
	if !h.spawn(func() { h.runConnNotify(c, true, addr, ready) }) {
		c.Close()
		return errors.New("p2p: host shutting down")
	}
	return <-ready
}

// checkLoop asks the priority peers of each pool for their stated weight;
// a heavier one goes to the chase queue like any other.
func (h *Host) checkLoop(ctx context.Context) {
	defer h.wg.Done()
	t := time.NewTicker(h.cfg.CheckEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			h.creditCheck(time.Now())
			h.versionsCheck()
		}
	}
}

// PeerInfo describes a connected peer.
type PeerInfo struct {
	ID       string `json:"id"`
	Addr     string `json:"addr"`
	Key      string `json:"key"`
	Outbound bool   `json:"outbound"`
	Agent    string `json:"agent"`
	// Release and ClaimedFeatures are what the peer's hello says it runs
	// and supports (D186): its own claim, left out when it sent none, and
	// never used to choose, rank or refuse a peer.
	Release         string         `json:"release,omitempty"`
	ClaimedFeatures []wire.Feature `json:"claimed_features,omitempty"`
	Listen          string         `json:"listen,omitempty"`
	// Coverage lists what the peer was verified to follow.
	Coverage []string `json:"coverage"`
	// Categories maps each of this node's scopes the peer was
	// verified for, in full text form, to its category and points.
	Categories map[string]Standing `json:"categories,omitempty"`
	Since      time.Time           `json:"since"`
	Sent       uint64              `json:"sent"`
	Received   uint64              `json:"received"`
}

// Standing is a peer's category and points for one scope.
type Standing struct {
	Category string  `json:"category"`
	Points   float64 `json:"points"`
	Partial  bool    `json:"partial,omitempty"`
}

// Peers lists the connected peers.
func (h *Host) Peers() []PeerInfo {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]PeerInfo, 0, len(h.peers))
	for _, p := range h.peers {
		out = append(out, p.info())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// peersFor returns the connected priority and backup peers whose verified
// coverage includes s, except the one named skip: the peers forwarded to.
func (h *Host) peersFor(s wire.Section, skip string) []*peer {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []*peer
	for id, p := range h.peers {
		if id != skip && p.covers(s, true) {
			out = append(out, p)
		}
	}
	return out
}

// verifiedFor returns the connected peers verified for any part of s, in
// any category.
func (h *Host) verifiedFor(s wire.Section) []*peer {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []*peer
	for _, p := range h.peers {
		if p.covers(s, false) {
			out = append(out, p)
		}
	}
	return out
}

// Book returns the peer book.
func (h *Host) Book() *peers.Book { return h.book }

// Tracker returns the tracker.
func (h *Host) Tracker() *tracking.Tracker { return h.tr }

// idCache remembers request ids for a window.
type idCache struct {
	mu     sync.Mutex
	window time.Duration
	seen   map[hash.Hash]time.Time
	last   time.Time
}

func newIDCache(window time.Duration) *idCache {
	return &idCache{window: window, seen: map[hash.Hash]time.Time{}}
}

// add records id and reports whether it was new.
func (c *idCache) add(id hash.Hash, now time.Time) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if now.Sub(c.last) > c.window/4 {
		for k, t := range c.seen {
			if now.Sub(t) > c.window {
				delete(c.seen, k)
			}
		}
		c.last = now
	}
	if _, ok := c.seen[id]; ok {
		return false
	}
	c.seen[id] = now
	return true
}

// lineCap bounds how many lines of one kind a host logs per second, so
// a debug line written for every message a peer sends cannot let a flood
// of messages, or a slow log sink, hold up every peer's read loop. Lines
// over the cap are counted, and the count is logged when the next second
// begins.
type lineCap struct {
	mu      sync.Mutex
	second  int64
	n       int
	dropped int
}

// debugReceivedPerSecond caps the debug line for received messages.
const debugReceivedPerSecond = 200

// allow reports whether one more line may be logged now, and how many
// were dropped in the second before, if this is the first line of a new
// second.
func (c *lineCap) allow(now time.Time, max int) (ok bool, dropped int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if s := now.Unix(); s != c.second {
		c.second, c.n, dropped, c.dropped = s, 0, c.dropped, 0
	}
	if c.n >= max {
		c.dropped++
		return false, dropped
	}
	c.n++
	return true, dropped
}
func (h *Host) peerByID(id string) *peer {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.peers[id]
}
