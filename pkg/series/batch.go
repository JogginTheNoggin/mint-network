package series

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math/bits"
	"slices"
	"sort"
	"sync"
	"sync/atomic"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
)

// Batches and the batch chain (SB 3 to 6).
//
// A batch is a released block of consecutive pools. Batches are numbered
// from 0, and each names the batch before it, so the batches of a series
// form one chain. Its id is
//
//	batch_id = H("PO-batch" ∥ series_id ∥ batch_serial_id ∥ previous ∥
//	             pool_count ∥ start_pool_serial_id ∥ end_pool_serial_id ∥
//	             start_credit_serial_id ∥ end_credit_serial_id ∥ issuer ∥
//	             claim_address)
//
// with every number written as 8 bytes and previous 0 for batch 0. A
// batch exists when it is implied (its fields all follow and nothing needs
// to release it, SB 4.2) or when the issuer in force has released it: a
// witness over "PO-batch" ∥ batch_id (SB 6.5, B1.5), outside the id.
//
// This node holds one version of each batch number. Selecting between
// rival versions by from(batch k) comes with weight and selection (G4.6,
// G10, step 4); until then a rival version is reported, never taken.

var (
	// ErrNoBatch: the series can never have a batch with this number, or
	// no batch can ever hold this pool.
	ErrNoBatch = errors.New("series: no such batch")
	// ErrRelease marks a release that does not release a batch of the
	// series: the wrong series, a batch that breaks the series' rules or
	// the batch chain, or a witness that is not the issuer in force's.
	ErrRelease = errors.New("series: invalid release")
	// ErrBatchWaiting: the release is for a batch whose previous batch
	// this node does not hold yet. It is not invalid, only waiting.
	ErrBatchWaiting = errors.New("series: waiting for the previous batch")
	// ErrOtherVersion: a valid-looking release of a batch number this node
	// already holds another version of. It is not refused: the node takes
	// it into its batch versions (node.TakeRival, pkg/seriesver), where
	// versions are weighed and the heavier chain is run (G4.6, step 4d).
	ErrOtherVersion = errors.New("series: another version of a batch this node holds")
	// ErrOtherChain: a release of the next batch of an explicit chain
	// whose previous names a version of the batch before it that this node
	// does not hold (RED-152). It may be valid on that version's chain, so
	// it is not taken here, and it is no offence: whether it checks
	// depends on which version a node holds, not on the release alone.
	ErrOtherChain = errors.New("series: the next batch of another version of the chain")
	// ErrWrongPool: a credit_id whose pool is not the pool of its serial
	// in this series, as this node holds the batch: another series' credit,
	// or one of another version of the batch (step 4a, D241).
	ErrWrongPool = errors.New("series: the credit's pool is not this series' pool of that serial")
	// ErrNoSerial: no batch of the series can ever hold the serial.
	ErrNoSerial = errors.New("series: no batch of the series can hold this serial")
	// ErrWaiting: the credit's batch does not exist at this node yet. It is
	// never invalid: it is checked again once its batch arrives, and
	// nothing about it is kept as refused (SB 8.2).
	ErrWaiting = errors.New("series: waiting for a batch: the credit's batch is not known at this node yet")
)

// Batch is one batch of a series: the ten fields of SB 3.1. Every field is
// written out, even when it follows from the batch before.
type Batch struct {
	Series       hash.Hash `json:"series"`
	Serial       uint64    `json:"batch_serial_id"`
	Previous     hash.Hash `json:"previous"`
	PoolCount    uint64    `json:"pool_count"`
	StartPool    uint64    `json:"start_pool_serial_id"`
	EndPool      uint64    `json:"end_pool_serial_id"`
	StartCredit  uint64    `json:"start_credit_serial_id"`
	EndCredit    uint64    `json:"end_credit_serial_id"`
	Issuer       hash.Hash `json:"issuer"`
	ClaimAddress hash.Hash `json:"claim_address"`
}

// fields writes every field after the series id: the bytes batch_id hashes
// after its tag and the series id.
func (b Batch) fields(w *encoding.Writer) {
	w.U64(b.Serial).Raw(b.Previous[:]).U64(b.PoolCount)
	w.U64(b.StartPool).U64(b.EndPool).U64(b.StartCredit).U64(b.EndCredit)
	w.Raw(b.Issuer[:]).Raw(b.ClaimAddress[:])
}

// batchSize is the byte size of a batch: the series id, the fields.
const batchSize = hash.Size + 8 + hash.Size + 5*8 + 2*hash.Size

// ID returns batch_id.
func (b Batch) ID(h hash.Func) hash.Hash {
	w := encoding.NewWriter(batchSize)
	b.fields(w)
	return h(hash.TagBatch, b.Series[:], w.Bytes())
}

// Encode returns the batch's byte form: series_id, then every field.
func (b Batch) Encode(w *encoding.Writer) {
	w.Raw(b.Series[:])
	b.fields(w)
}

// DecodeBatch reads a batch written by Encode.
func DecodeBatch(r *encoding.Reader) Batch {
	var b Batch
	r.Into(b.Series[:])
	b.Serial = r.U64()
	r.Into(b.Previous[:])
	b.PoolCount = r.U64()
	b.StartPool, b.EndPool, b.StartCredit, b.EndCredit = r.U64(), r.U64(), r.U64(), r.U64()
	r.Into(b.Issuer[:])
	r.Into(b.ClaimAddress[:])
	return b
}

// Open reports whether the batch has open claims (claim address 0).
func (b Batch) Open() bool { return b.ClaimAddress == hash.Zero }

// Credits returns how many credits the batch holds.
func (b Batch) Credits() uint64 { return b.EndCredit - b.StartCredit + 1 }

// ReleaseMessage returns the bytes a release signs: "PO-batch" ∥ batch_id
// (SB 6.5, B1.5). A batch_id preimage always holds a series id and eight
// fields, so it is longer than these 40 bytes and cannot be confused with
// them; and the tag differs from a transaction witness's.
func ReleaseMessage(batchID hash.Hash) []byte {
	m := make([]byte, 0, len(hash.TagBatch)+hash.Size)
	m = append(m, hash.TagBatch...)
	return append(m, batchID[:]...)
}

// Release is a batch with one witness by the issuer in force over
// ReleaseMessage(batch_id). Any valid witness releases the same batch.
type Release struct {
	Batch   Batch
	Witness policy.Witness
}

// Serial returns the batch number the release releases.
func (r Release) Serial() uint64 { return r.Batch.Serial }

// Encode returns the release's byte form: the batch, then the witness.
func (r Release) Encode() []byte {
	w := encoding.NewWriter(batchSize + r.Witness.Size())
	r.Batch.Encode(w)
	r.Witness.Encode(w)
	return w.Bytes()
}

// DecodeRelease reads the byte form written by Encode.
func DecodeRelease(b []byte) (Release, error) {
	rd := encoding.NewReader(b)
	var r Release
	r.Batch = DecodeBatch(rd)
	r.Witness = policy.DecodeWitness(rd)
	if err := rd.Finish(); err != nil {
		return Release{}, fmt.Errorf("%w: %v", ErrRelease, err)
	}
	return r, nil
}

// releaseJSON is a release as people and files read it: the batch, with
// its witness in hex of its byte form, as node.json writes an issuer
// witness.
type releaseJSON struct {
	Batch   Batch  `json:"batch"`
	Witness string `json:"witness"`
}

// MarshalJSON writes the release with its witness in hex.
func (r Release) MarshalJSON() ([]byte, error) {
	w := encoding.NewWriter(r.Witness.Size())
	r.Witness.Encode(w)
	return json.Marshal(releaseJSON{r.Batch, hex.EncodeToString(w.Bytes())})
}

// releaseRead is what a release file may hold: the release's own fields,
// and the batch id and units poon batch sign adds for people, which
// a reader ignores and works out again.
type releaseRead struct {
	releaseJSON
	BatchID json.RawMessage `json:"batch_id"`
	Units   json.RawMessage `json:"units"`
}

// UnmarshalJSON reads what MarshalJSON writes, and what poon batch sign
// prints. Any other key is refused (ErrUnknownKey), as in a series file,
// so a later field is unreadable here instead of dropped (RED-074).
func (r *Release) UnmarshalJSON(b []byte) error {
	var rr releaseRead
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&rr); err != nil {
		if isUnknownField(err) {
			return unknownKeyErr("release: ", err)
		}
		return err
	}
	wb, err := hex.DecodeString(rr.Witness)
	if err != nil {
		return fmt.Errorf("%w: witness: %v", ErrRelease, err)
	}
	rd := encoding.NewReader(wb)
	w := policy.DecodeWitness(rd)
	if err := rd.Finish(); err != nil {
		return fmt.Errorf("%w: witness: %v", ErrRelease, err)
	}
	*r = Release{Batch: rr.Batch, Witness: w}
	return nil
}

// batchState is what this node knows of a series' batch chain.
type batchState struct {
	mu sync.Mutex
	// exists is how many batches exist at this node: batches 0 to
	// exists − 1. It only grows; nothing withdraws a batch.
	exists atomic.Uint64
	// per is the credits in each batch when the fields follow
	// (min_pools_per_batch × pool_size); 0 when they do not, or when one
	// batch would pass 2^64 credits.
	per uint64
	// impliedMax is how many batches can ever exist when the fields
	// follow: max_batches, or fewer when later batches would hold serial
	// ids past 2^64 − 1.
	impliedMax uint64
	// explicit holds batches 0 to exists − 1 when the fields do not
	// follow, each from a release, with its id.
	explicit []Batch
	ids      []hash.Hash
	// issuers is every issuer the explicit chain has had (SB 6.2), the
	// series issuer included.
	issuers map[hash.Hash]bool
	// firsts are the indexes of the batches whose issuer is new to the
	// chain, so a view of the first n batches finds its issuers without
	// walking them (ORANGE-067).
	firsts []int
	// origin, when set, is the state whose explicit, ids and releases
	// these share (a view, Version or Extend): they are its first
	// entries. An append clears it.
	origin *batchState
	// tail, when set, is shared by every state whose explicit, ids and
	// releases share one array each: how many entries of those arrays
	// some state has taken. A state of n entries appends in place only
	// while tail is n, and takes the slot by moving it to n+1; otherwise
	// it copies (grow). So a chain of versions, each Extend of the one
	// before, shares one array rather than each copying every batch
	// before it (ORANGE-074; ORANGE-068 P2).
	tail *atomic.Int64
	// releases are the releases taken, in order: for an explicit chain
	// every one (each carries fields nothing else gives); when the fields
	// follow only the newest, which proves every batch before it.
	releases []Release
	// chain caches implied batch ids (fields follow).
	chain *idChain
	// poolIDs caches PoolID by pool serial id, for pools whose batch
	// exists here (ORANGE-060). A batch, once here, never changes in one
	// series value; another version of the chain is another value
	// (Version) with its own cache, so the cache is keyed by version
	// (Black's C4, D260). It is emptied at poolIDLimit
	// entries so a peer naming many pools cannot grow it without bound
	// (D244); poolIDCount counts its entries.
	poolIDs     sync.Map
	poolIDCount atomic.Int64
}

func newBatchState(s *Series) *batchState {
	p := s.params
	st := &batchState{}
	if p.FieldsFollow() {
		hi, per := bits.Mul64(p.MinPools, p.PoolSize)
		if hi == 0 {
			st.per = per
			// Batch k holds serials k×per to (k+1)×per − 1, so at most
			// 2^64 / per batches fit below 2^64.
			fit := uint64(NoLimit)
			if per > 1 {
				fit, _ = bits.Div64(1, 0, per)
			}
			st.impliedMax = min(p.MaxBatches, fit)
		}
		st.chain = chainFor(s.id)
		switch {
		case !p.AllowIssuer:
			st.exists.Store(st.impliedMax)
		case st.impliedMax > 0:
			st.exists.Store(1) // batch 0 is implied whenever its fields follow
		}
	} else {
		st.issuers = map[hash.Hash]bool{}
		if p.AllowIssuer {
			st.issuers[p.Issuer] = true
		}
	}
	return st
}

// Batches returns how many batches exist at this node: batches 0 to
// Batches() − 1, each implied or released.
func (s *Series) Batches() uint64 { return s.batches.exists.Load() }

// Credits returns how many credits exist at this node: the credits of
// every batch it knows to exist. A series of 2^64 credits reports
// 2^64 − 1.
func (s *Series) Credits() uint64 {
	st := s.batches
	n := st.exists.Load()
	if n == 0 {
		return 0
	}
	if st.chain != nil {
		hi, c := bits.Mul64(n, st.per)
		if hi != 0 {
			return NoLimit
		}
		return c
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	end := st.explicit[n-1].EndCredit
	if end == NoLimit {
		return NoLimit
	}
	return end + 1
}

// impliedBatch returns batch k's fields when the fields follow (SB 4.2),
// with previous given.
func (s *Series) impliedBatch(k uint64, previous hash.Hash) Batch {
	p, per := s.params, s.batches.per
	b := Batch{Series: s.id, Serial: k, Previous: previous, PoolCount: p.MinPools}
	b.StartPool = k * p.MinPools
	b.EndPool = b.StartPool + p.MinPools - 1
	b.StartCredit = k * per
	b.EndCredit = b.StartCredit + per - 1
	if p.AllowIssuer {
		b.Issuer = p.Issuer
	}
	return b
}

// Batch returns batch k when it exists at this node.
func (s *Series) Batch(k uint64) (Batch, bool) {
	b, _, ok := s.batchAndID(context.Background(), k)
	return b, ok
}

// BatchID returns the id of batch k when it exists at this node.
func (s *Series) BatchID(k uint64) (hash.Hash, bool) {
	_, id, ok := s.batchAndID(context.Background(), k)
	return id, ok
}

func (s *Series) batchAndID(ctx context.Context, k uint64) (Batch, hash.Hash, bool) {
	st := s.batches
	if k >= st.exists.Load() {
		return Batch{}, hash.Zero, false
	}
	if st.chain == nil {
		st.mu.Lock()
		defer st.mu.Unlock()
		return st.explicit[k], st.ids[k], true
	}
	var prev hash.Hash
	if k > 0 {
		var err error
		if prev, err = s.impliedID(ctx, k-1); err != nil {
			return Batch{}, hash.Zero, false
		}
	}
	b := s.impliedBatch(k, prev)
	return b, b.ID(s.h), true
}

// BatchOfPool returns the batch that holds pool k, when it exists at
// this node.
func (s *Series) BatchOfPool(k uint64) (Batch, bool) {
	st := s.batches
	if st.chain != nil {
		return s.Batch(k / s.params.MinPools)
	}
	st.mu.Lock()
	n := st.exists.Load()
	i := sort.Search(int(n), func(i int) bool { return st.explicit[i].EndPool >= k })
	if i == int(n) {
		st.mu.Unlock()
		return Batch{}, false
	}
	b := st.explicit[i]
	st.mu.Unlock()
	return b, true
}

// PoolID returns pool k's id, H("PO-pool" ∥ batch_id ∥ pool_serial_id ∥
// start_credit_serial_id ∥ end_credit_serial_id) (SB 3.4): the parent of
// its first entry. It is hash.Zero when the batch that holds the pool
// does not exist at this node.
func (s *Series) PoolID(k uint64) hash.Hash {
	if id, ok := s.batches.poolIDs.Load(k); ok {
		return id.(hash.Hash)
	}
	id := s.poolID(k)
	if id != hash.Zero {
		if s.batches.poolIDCount.Add(1) > poolIDLimit {
			s.batches.poolIDs.Clear()
			s.batches.poolIDCount.Store(1)
		}
		s.batches.poolIDs.Store(k, id)
	}
	return id
}

// poolIDLimit bounds the pool id cache of a series (D244).
const poolIDLimit = 1 << 16

func (s *Series) poolID(k uint64) hash.Hash {
	b, ok := s.BatchOfPool(k)
	if !ok {
		return hash.Zero
	}
	var bid hash.Hash
	if s.batches.chain != nil {
		var err error
		if b.Serial == 0 {
			bid = b.ID(s.h)
		} else if bid, err = s.impliedID(context.Background(), b.Serial); err != nil {
			return hash.Zero
		}
	} else {
		bid = b.ID(s.h)
	}
	return PoolIDIn(s.h, bid, k, s.params.PoolSize)
}

// PoolIDIn returns pool k's id in the batch with id batchID, for a series
// of pool size size.
func PoolIDIn(h hash.Func, batchID hash.Hash, k, size uint64) hash.Hash {
	first := k * size
	w := encoding.NewWriter(24).U64(k).U64(first).U64(first + size - 1)
	return h(hash.TagPool, batchID[:], w.Bytes())
}

// issuerInForce returns the issuer that must sign batch k: the series
// issuer for batch 0, else the issuer batch k − 1 names (SB 6.1). prev is
// batch k − 1, nil for batch 0.
func (s *Series) issuerInForce(prev *Batch) hash.Hash {
	if prev == nil {
		if !s.params.AllowIssuer {
			return hash.Zero
		}
		return s.params.Issuer
	}
	return prev.Issuer
}

// checkFields checks batch b against the series and b's previous batch
// prev (nil for batch 0): SB 3.3 apart from the release. issuers is every
// issuer the chain below b has had, the series issuer included (B1.1: the
// set of the chain b names, never one set for the series).
func (s *Series) checkFields(b Batch, prev *Batch, prevID hash.Hash, issuers map[hash.Hash]bool) error {
	p := s.params
	bad := func(format string, a ...any) error {
		return fmt.Errorf("%w: batch %d: %s", ErrRelease, b.Serial, fmt.Sprintf(format, a...))
	}
	if b.Series != s.id {
		return bad("it names series %s", b.Series.Short())
	}
	if b.Serial >= p.MaxBatches {
		return bad("the series has at most %d batches", p.MaxBatches)
	}
	if b.PoolCount < p.MinPools || b.PoolCount > p.MaxPools {
		return bad("pool_count %d is outside %d to %d", b.PoolCount, p.MinPools, p.MaxPools)
	}
	// Continuous serial ids (SB 3.2), with no id past 2^64 − 1.
	var wantSerial, wantPool, wantCredit uint64
	var wantPrev hash.Hash
	if prev != nil {
		if prev.EndPool == NoLimit || prev.EndCredit == NoLimit {
			return bad("the batch before it ends at the last serial id")
		}
		wantSerial, wantPool, wantCredit, wantPrev = prev.Serial+1, prev.EndPool+1, prev.EndCredit+1, prevID
	}
	switch {
	case b.Serial != wantSerial:
		return bad("batch_serial_id must be %d", wantSerial)
	case b.Previous != wantPrev:
		return bad("previous must be the batch before it, %s", wantPrev.Short())
	case b.StartPool != wantPool:
		return bad("start_pool_serial_id must be %d", wantPool)
	case b.StartCredit != wantCredit:
		return bad("start_credit_serial_id must be %d", wantCredit)
	}
	end, carry := bits.Add64(b.StartPool, b.PoolCount-1, 0)
	if carry != 0 || b.EndPool != end {
		return bad("end_pool_serial_id must be start_pool_serial_id + pool_count − 1")
	}
	if h, sc := bits.Mul64(b.StartPool, p.PoolSize); h != 0 || b.StartCredit != sc {
		return bad("start_credit_serial_id must be start_pool_serial_id × pool_size")
	}
	// (end_pool + 1) × pool_size, in 128 bits: at most 2^64, so the last
	// credit serial id is at most 2^64 − 1.
	hi, lo := bits.Mul64(b.EndPool, p.PoolSize)
	lo, carry = bits.Add64(lo, p.PoolSize, 0)
	hi += carry
	if hi > 1 || (hi == 1 && lo != 0) {
		return bad("its credit serial ids pass 2^64 − 1")
	}
	if b.EndCredit != lo-1 {
		return bad("end_credit_serial_id must be (end_pool_serial_id + 1) × pool_size − 1")
	}
	if b.Open() && !p.AllowOpen {
		return bad("claim address 0 (open claims), and the series does not allow open batches")
	}
	if !b.Open() && !p.AllowClosed {
		return bad("a claim address, and the series does not allow closed batches")
	}
	before := s.issuerInForce(prev)
	if b.Issuer != before {
		if !p.AllowRotation {
			return bad("it names issuer %s, and the series does not allow rotation", b.Issuer.Short())
		}
		if b.Issuer != hash.Zero && issuers[b.Issuer] {
			return bad("issuer %s was an issuer of the series before (SB 6.2)", b.Issuer.Short())
		}
	}
	return nil
}

// witnessChecks counts the release witnesses this process checked.
var witnessChecks atomic.Uint64

// WitnessChecks returns how many release witnesses this process has
// checked, so a test can see that taking one release costs a constant
// number of checks however long the chain (RED-154).
func WitnessChecks() uint64 { return witnessChecks.Load() }

// checkWitness checks a release's witness: by the issuer in force over
// "PO-batch" ∥ batch_id.
func (s *Series) checkWitness(r Release, prev *Batch) error {
	witnessChecks.Add(1)
	iss := s.issuerInForce(prev)
	if iss == hash.Zero {
		return fmt.Errorf("%w: batch %d: no issuer is in force to sign it (issuer 0 closed the series)", ErrRelease, r.Batch.Serial)
	}
	if err := s.reg.CheckMessage(s.h, s, r.Witness, iss, ReleaseMessage(r.Batch.ID(s.h))); err != nil {
		return fmt.Errorf("%w: batch %d: witness: %v", ErrRelease, r.Batch.Serial, err)
	}
	return nil
}

// NextBatch builds the next batch of an explicit chain, Batches(), with
// the pool count, issuer and claim address given, for the issuer in force
// to sign. Its fields are checked.
func (s *Series) NextBatch(poolCount uint64, issuer, claim hash.Hash) (Batch, error) {
	st := s.batches
	if st.chain != nil {
		return Batch{}, fmt.Errorf("%w: the series' batches follow from it; use Unsigned", ErrRelease)
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	k := st.exists.Load()
	var prev *Batch
	var prevID hash.Hash
	b := Batch{Series: s.id, Serial: k, PoolCount: poolCount, Issuer: issuer, ClaimAddress: claim}
	if k > 0 {
		prev, prevID = &st.explicit[k-1], st.ids[k-1]
		b.Previous, b.StartPool, b.StartCredit = prevID, prev.EndPool+1, prev.EndCredit+1
	}
	if poolCount > 0 {
		b.EndPool = b.StartPool + poolCount - 1
	}
	b.EndCredit = (b.EndPool+1)*s.params.PoolSize - 1
	if err := s.checkFields(b, prev, prevID, st.issuers); err != nil {
		return Batch{}, err
	}
	return b, nil
}

// Unsigned returns batch k without its release, for the issuer to sign,
// when the series' batches follow from it (SB 4.2).
func (s *Series) Unsigned(k uint64) (Batch, error) {
	return s.UnsignedContext(context.Background(), k)
}

// UnsignedContext is Unsigned that stops when ctx is done.
func (s *Series) UnsignedContext(ctx context.Context, k uint64) (Batch, error) {
	st := s.batches
	if st.chain == nil {
		return Batch{}, fmt.Errorf("%w: the series' batches do not follow from it; build one with NextBatch", ErrRelease)
	}
	if k >= st.impliedMax {
		return Batch{}, fmt.Errorf("%w: batch %d; the series can have at most %d", ErrNoBatch, k, st.impliedMax)
	}
	var prev hash.Hash
	if k > 0 {
		var err error
		if prev, err = s.impliedID(ctx, k-1); err != nil {
			return Batch{}, err
		}
	}
	return s.impliedBatch(k, prev), nil
}

// NeedsRelease reports whether batch k needs a release to exist: false
// for an implied batch.
func (s *Series) NeedsRelease(k uint64) bool {
	if s.batches.chain == nil {
		return true
	}
	return s.params.AllowIssuer && k > 0
}

// CheckRelease checks that r releases a batch of this series, as
// AddRelease would, without taking it.
func (s *Series) CheckRelease(r Release) error {
	return s.CheckReleaseContext(context.Background(), r)
}

// CheckReleaseContext is CheckRelease that stops when ctx is done, with
// ctx's error, which says nothing of whether r is valid.
func (s *Series) CheckReleaseContext(ctx context.Context, r Release) error {
	_, err := s.addRelease(ctx, r, false)
	return err
}

// AddRelease adds a release this node has received. A release of a batch
// already held is known and returns false. A later one is checked in full
// and, when valid, the batch exists from then on; it returns true.
// Validity never depends on when a release arrives: a release whose
// previous batch is not held yet returns ErrBatchWaiting.
func (s *Series) AddRelease(r Release) (bool, error) {
	return s.addRelease(context.Background(), r, true)
}

func (s *Series) addRelease(ctx context.Context, r Release, take bool) (bool, error) {
	st, p, k := s.batches, s.params, r.Batch.Serial
	if r.Batch.Series != s.id {
		return false, fmt.Errorf("%w: it names series %s", ErrRelease, r.Batch.Series.Short())
	}
	if st.chain != nil {
		// The fields follow: batch k is worked out from the series.
		if !p.AllowIssuer || k == 0 {
			return false, fmt.Errorf("%w: batch %d is implied and needs no release", ErrRelease, k)
		}
		if k >= st.impliedMax {
			return false, fmt.Errorf("%w: batch %d; the series can have at most %d", ErrRelease, k, st.impliedMax)
		}
		if k < st.exists.Load() && ReleaseChecked(r) {
			return false, nil
		}
		enc := r.Encode()
		if !wasVerified(s.reg, s.id, enc) {
			// The witness first, from the release's own fields, so only the
			// issuer can make a node work out a long chain of ids.
			if err := s.checkWitness(r, &Batch{Issuer: p.Issuer}); err != nil {
				return false, err
			}
			want, err := s.UnsignedContext(ctx, k)
			if err != nil {
				return false, err
			}
			if want != r.Batch {
				return false, fmt.Errorf("%w: batch %d's fields follow from the series, and these differ", ErrRelease, k)
			}
			noteVerified(s.reg, s.id, enc)
		}
		noteChecked(r)
		if !take {
			return false, nil
		}
		st.mu.Lock()
		defer st.mu.Unlock()
		if k < st.exists.Load() {
			return false, nil
		}
		st.exists.Store(k + 1)
		st.releases = append(st.releases[:0], r)
		return true, nil
	}
	st.mu.Lock()
	defer st.mu.Unlock()
	n := st.exists.Load()
	if k < n {
		if r.Batch == st.explicit[k] {
			if take {
				return false, nil
			}
			var prev *Batch
			if k > 0 {
				prev = &st.explicit[k-1]
			}
			return false, s.checkWitness(r, prev)
		}
		return false, fmt.Errorf("%w: batch %d", ErrOtherVersion, k)
	}
	if k > n {
		return false, fmt.Errorf("%w: batch %d, and this node holds batches up to %d", ErrBatchWaiting, k, int64(n)-1)
	}
	var prev *Batch
	var prevID hash.Hash
	if k > 0 {
		prev, prevID = &st.explicit[k-1], st.ids[k-1]
		if r.Batch.Previous != prevID {
			// Built on another version of batch k − 1: its other fields
			// and its issuer in force follow from that version, not from
			// the one held, so nothing more is checked here (RED-152).
			return false, fmt.Errorf("%w: batch %d names previous %s, and this node holds %s", ErrOtherChain, k, r.Batch.Previous.Short(), prevID.Short())
		}
	}
	if err := s.checkFields(r.Batch, prev, prevID, st.issuers); err != nil {
		return false, err
	}
	if err := s.checkWitness(r, prev); err != nil {
		return false, err
	}
	if !take {
		return false, nil
	}
	st.grow()
	st.explicit = append(st.explicit, r.Batch)
	st.ids = append(st.ids, r.Batch.ID(s.h))
	st.origin = nil
	if !st.issuers[r.Batch.Issuer] {
		st.firsts = append(st.firsts, int(k))
	}
	st.issuers[r.Batch.Issuer] = true
	st.releases = append(st.releases, r)
	st.exists.Store(k + 1)
	return true, nil
}

// grow makes room for one more batch in st's explicit, ids and releases,
// with st.mu held: in place when st holds the arrays' last slot taken,
// else in arrays of st's own, grown as append grows them.
func (st *batchState) grow() {
	n := len(st.explicit)
	if st.tail == nil {
		return // never shared since its arrays were its own
	}
	if cap(st.explicit) > n && cap(st.ids) > n && cap(st.releases) > n && st.tail.CompareAndSwap(int64(n), int64(n+1)) {
		return
	}
	// Copied as append copies a full slice, with its room to grow.
	st.explicit = slices.Grow(st.explicit[:n:n], 1)
	st.ids = slices.Grow(st.ids[:n:n], 1)
	st.releases = slices.Grow(st.releases[:n:n], 1)
	st.tail = nil
}

// Releases returns the releases this node holds and passes on: every one
// of an explicit chain, or the newest when the fields follow, which proves
// every batch before it.
func (s *Series) Releases() []Release {
	st := s.batches
	st.mu.Lock()
	defer st.mu.Unlock()
	return append([]Release(nil), st.releases...)
}

// ReleaseOf returns the release of batch k this node holds and passes
// on (Releases), without copying them: of an explicit chain, the one of
// batch k; when the fields follow, only the newest is held, so it is
// returned for k only when it is batch k (RED-189).
func (s *Series) ReleaseOf(k uint64) (Release, bool) {
	st := s.batches
	st.mu.Lock()
	defer st.mu.Unlock()
	rs := st.releases
	if k < uint64(len(rs)) && rs[k].Batch.Serial == k {
		return rs[k], true
	}
	// Held in batch order; search when they do not start at batch 0.
	i := sort.Search(len(rs), func(i int) bool { return rs[i].Batch.Serial >= k })
	if i < len(rs) && rs[i].Batch.Serial == k {
		return rs[i], true
	}
	return Release{}, false
}

// NewestRelease returns the newest release taken, if any.
func (s *Series) NewestRelease() (Release, bool) {
	st := s.batches
	st.mu.Lock()
	defer st.mu.Unlock()
	if len(st.releases) == 0 {
		return Release{}, false
	}
	return st.releases[len(st.releases)-1], true
}

// CheckCredit checks that m names a credit of this series that exists at
// this node. It returns ErrNoSerial, invalid at every node, when no batch
// can ever hold the serial; ErrWaiting, which only says this node has not
// seen its batch yet; and ErrWrongPool when the batch is here and its pool
// is not m's: the credit is of another series, or of another version of
// the batch (step 4a, D241).
func (s *Series) CheckCredit(m CreditID) error {
	if m.Serial < s.Credits() {
		if s.PoolID(s.PoolOf(m.Serial)) != m.Pool {
			return fmt.Errorf("%w: serial %d", ErrWrongPool, m.Serial)
		}
		return nil
	}
	if !s.CanHold(m.Serial) {
		return fmt.Errorf("%w: serial %d", ErrNoSerial, m.Serial)
	}
	return fmt.Errorf("%w (serial %d; %d credits known)", ErrWaiting, m.Serial, s.Credits())
}

// CanHold reports whether some batch of the series could ever hold
// serial. It is false past the series' ceiling, and past the last batch
// when every batch is implied or the fields follow.
func (s *Series) CanHold(serial uint64) bool {
	st := s.batches
	if st.chain != nil {
		hi, end := bits.Mul64(st.impliedMax, st.per)
		return hi != 0 || serial < end
	}
	if c, ok := s.params.Ceiling(); ok {
		return serial < c
	}
	return true
}

// idChain caches implied batch ids; it never changes a result. It keeps a
// mark (one id) every stride batches and the newest id worked out, and,
// when the marks pass maxMarks, drops every other one and doubles the
// stride. So its memory never passes maxMarks ids (2 MiB) however far
// out a batch is asked for, and batch k up to the newest costs at most
// stride hashes from its mark (ORANGE-034, RED-070, D165). The stride
// starts at 1, so the first maxMarks ids are each held.
type idChain struct {
	mu     sync.Mutex
	stride uint64      // batches between two marks
	marks  []hash.Hash // marks[j] is batch_id(j×stride)
	next   uint64      // how many ids are worked out (0: none)
	at     hash.Hash   // batch_id(next − 1)
	lastK  uint64      // the last batch answered, plus 1 (0: none)
	last   hash.Hash   // batch_id(lastK − 1)
	// trustK and trust are one id this node worked out in an earlier
	// process, from its own cache (TrustRelease, RED-075): batch_id(trustK
	// − 1) is trust. 0: none.
	trustK uint64
	trust  hash.Hash
	// recent holds up to recentIDs ids worked out from a mark, by batch,
	// so transactions and entries spread over pools of many far batches
	// pay the walk from a mark once per batch, not once each (RED-158).
	recent map[uint64]hash.Hash
	// walked counts the hashes worked out from a mark (tests).
	walked uint64
}

// chains holds one idChain per series id this process has built whose
// fields follow. Implied ids are a function of the series id alone, so
// every Series built from the same params shares them (ORANGE-035).
var chains sync.Map // hash.Hash → *idChain

func chainFor(id hash.Hash) *idChain {
	if c, ok := chains.Load(id); ok {
		return c.(*idChain)
	}
	c, _ := chains.LoadOrStore(id, &idChain{})
	return c.(*idChain)
}

// The chain's sizes; variables only so tests can make them small.
var (
	// maxMarks bounds the marks a series keeps.
	maxMarks = 1 << 16
	// idChunk is how many ids impliedID works out at a time while holding
	// the chain's lock, so a call far out never holds it for long.
	idChunk uint64 = 1 << 14
	// recentIDs bounds the ids a chain keeps by batch beyond its marks
	// (about 1 MiB): when full, one is let go to make room.
	recentIDs = 1 << 14
)

func (s *Series) nextID(k uint64, prev hash.Hash) hash.Hash {
	return s.impliedBatch(k, prev).ID(s.h)
}

// extendLocked works the newest id out towards batch to − 1, at most
// idChunk batches further, keeping marks as it passes them.
func (s *Series) extendLocked(c *idChain, to uint64) {
	if c.next == 0 {
		c.stride = 1
		c.at, c.next = s.nextID(0, hash.Zero), 1
		c.marks = append(c.marks[:0], c.at)
	}
	for end := min(to, c.next+idChunk); c.next < end; {
		c.at = s.nextID(c.next, c.at)
		if c.next == uint64(len(c.marks))*c.stride {
			c.marks = append(c.marks, c.at)
			if len(c.marks) > maxMarks {
				kept := c.marks[:0]
				for i := 0; i < len(c.marks); i += 2 {
					kept = append(kept, c.marks[i])
				}
				clear(c.marks[len(kept):])
				c.marks, c.stride = kept, c.stride*2
			}
		}
		c.next++
	}
}

// impliedID returns batch_id(k) when the fields follow. Working out batch
// k takes k hashes the first time, in time and never in memory, and no
// call holds the chain's lock for more than idChunk hashes. A batch far
// out is never refused for being far: that would make nodes with the same
// release disagree on whether it is valid. It stops when ctx is done,
// between two chunks, keeping what was worked out (GUI-028).
func (s *Series) impliedID(ctx context.Context, k uint64) (hash.Hash, error) {
	c := s.batches.chain
	c.mu.Lock()
	if k+1 == c.trustK && c.next <= k {
		id := c.trust
		c.mu.Unlock()
		return id, nil
	}
	for c.next <= k {
		s.extendLocked(c, k+1)
		if c.next <= k {
			c.mu.Unlock()
			if err := ctx.Err(); err != nil {
				return hash.Zero, err
			}
			c.mu.Lock()
		}
	}
	if k+1 == c.next {
		id := c.at
		c.mu.Unlock()
		return id, nil
	}
	if k+1 == c.lastK {
		id := c.last
		c.mu.Unlock()
		return id, nil
	}
	if id, ok := c.recent[k]; ok {
		c.mu.Unlock()
		return id, nil
	}
	j := k / c.stride
	n, id := j*c.stride, c.marks[j]
	if c.lastK > 0 && c.lastK-1 > n && c.lastK-1 < k {
		n, id = c.lastK-1, c.last
	}
	c.mu.Unlock()
	walked := k - n
	for ; n < k; n++ {
		if (n+1)%idChunk == 0 && ctx.Err() != nil {
			return hash.Zero, ctx.Err()
		}
		id = s.nextID(n+1, id)
	}
	c.mu.Lock()
	c.lastK, c.last = k+1, id
	c.walked += walked
	if c.recent == nil {
		c.recent = map[uint64]hash.Hash{}
	}
	if len(c.recent) >= recentIDs {
		for j := range c.recent {
			delete(c.recent, j)
			break
		}
	}
	c.recent[k] = id
	c.mu.Unlock()
	return id, nil
}

// checked holds, for each series id, the newest release this process
// checked in full or took from its own cache (TrustRelease). A node writes
// it beside node.json so its next process need not work the chain out
// again (RED-075).
var (
	checkedMu sync.Mutex
	checked   = map[hash.Hash]Release{}
)

func noteChecked(r Release) {
	checkedMu.Lock()
	defer checkedMu.Unlock()
	if old, ok := checked[r.Batch.Series]; !ok || r.Batch.Serial >= old.Batch.Serial {
		checked[r.Batch.Series] = r
	}
}

// ReleaseChecked reports whether this process checked r's batch in full,
// or took it from the node's own cache, so its chain need not be worked
// out again.
func ReleaseChecked(r Release) bool {
	checkedMu.Lock()
	defer checkedMu.Unlock()
	c, ok := checked[r.Batch.Series]
	return ok && c.Batch == r.Batch
}

// TrustRelease takes r's previous id as batch_id(k − 1) without working
// the chain out, because this node checked r in full in an earlier process
// and kept it in its own cache (RED-075). It is read only from the node's
// own directory, never from a file another node wrote, and the witness is
// still checked.
func TrustRelease(r Release) {
	k := r.Batch.Serial
	if k < 1 {
		return
	}
	c := chainFor(r.Batch.Series)
	c.mu.Lock()
	if c.next < k {
		c.trustK, c.trust = k, r.Batch.Previous
	}
	c.mu.Unlock()
	noteChecked(r)
}

// verified holds, for each series id, the last few releases this process
// checked in full, byte for byte, with the registry that checked them
// (ORANGE-036): the same bytes check again with no witness verify.
var verified = map[hash.Hash][]verifiedRelease{}

const verifiedKeep = 4

type verifiedRelease struct {
	reg *policy.Registry
	enc []byte
}

func wasVerified(reg *policy.Registry, id hash.Hash, enc []byte) bool {
	checkedMu.Lock()
	defer checkedMu.Unlock()
	for _, v := range verified[id] {
		if v.reg == reg && bytes.Equal(v.enc, enc) {
			return true
		}
	}
	return false
}

func noteVerified(reg *policy.Registry, id hash.Hash, enc []byte) {
	checkedMu.Lock()
	defer checkedMu.Unlock()
	l := verified[id]
	if len(l) == verifiedKeep {
		l = append(l[:0:0], l[1:]...)
	}
	verified[id] = append(l, verifiedRelease{reg, enc})
}

// Grows reports whether the series can gain batches after it is built:
// false when every batch is implied, so its supply is fixed by the
// definition (SB 4.3), or when its only batch is batch 0 and implied.
func (s *Series) Grows() bool {
	st := s.batches
	if st.chain != nil {
		return s.params.AllowIssuer && st.impliedMax > 1
	}
	return true
}

// CheckReleaseSigned checks r's witness, and its fields when that needs
// no chain of ids: one signature check, no hashing of a chain. Only the
// issuer in force can make a release pass it, so a node may hold such a
// release a moment before taking it (RED-078); it is not yet known to
// check in full. A release for a batch past the next one of an explicit
// chain returns ErrBatchWaiting.
func (s *Series) CheckReleaseSigned(r Release) error {
	st, p, k := s.batches, s.params, r.Batch.Serial
	if r.Batch.Series != s.id {
		return fmt.Errorf("%w: it names series %s", ErrRelease, r.Batch.Series.Short())
	}
	if st.chain != nil {
		if !p.AllowIssuer || k == 0 {
			return fmt.Errorf("%w: batch %d is implied and needs no release", ErrRelease, k)
		}
		if k >= st.impliedMax {
			return fmt.Errorf("%w: batch %d; the series can have at most %d", ErrRelease, k, st.impliedMax)
		}
		if wasVerified(s.reg, s.id, r.Encode()) {
			return nil
		}
		return s.checkWitness(r, &Batch{Issuer: p.Issuer})
	}
	_, err := s.addRelease(context.Background(), r, false)
	return err
}

// Newest returns the number of the newest batch that exists at this node,
// and false when none does.
func (s *Series) Newest() (uint64, bool) {
	n := s.batches.exists.Load()
	if n == 0 {
		return 0, false
	}
	return n - 1, true
}

// Holds reports whether this node holds the very batch r releases (the
// same fields), so r is nothing new; it works out no chain of ids beyond
// what is cached.
func (s *Series) Holds(r Release) bool {
	b, ok := s.Batch(r.Batch.Serial)
	return ok && b == r.Batch
}
