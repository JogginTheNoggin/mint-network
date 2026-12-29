// Package tx implements transactions: the only authorized object in the
// protocol.
//
// A transaction belongs to exactly one credit. It spends whole portions of
// that credit and creates new portions whose amounts add up to the amount
// spent, or, with no inputs, it claims the whole supply of an unclaimed credit.
//
//	Tx {
//	    credit    : credit_id = pool_id ∥ credit_serial_id (TE 2.1)
//	    inputs    : [ (tid, index) ]       // empty only for a claim
//	    outputs   : [ (address, amount) ]  // distinct addresses, amounts >= 1
//	    witnesses : [ Witness ]            // outside the tid
//	}
//	tid = H("PO-tx" ∥ encode(credit, inputs, outputs))
//
// Validation is split in two. CheckStateless checks everything that does not
// depend on a history, including claim witnesses, since a claim's witnesses
// are checked against its own outputs. CheckAgainst checks a transaction
// against the state after a given entry: whether its inputs are unspent,
// whether the credit is claimed, conservation, and spend witnesses.
package tx

import (
	"errors"
	"fmt"
	"math/bits"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/encoding"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
)

// Errors returned by transaction checks. If any check fails the whole
// transaction is invalid; there is no partial pass.
var (
	// ErrWrongSeries: the credit_id's pool is not this series' pool of
	// its serial (series.ErrWrongPool).
	ErrWrongSeries     = series.ErrWrongPool
	ErrSerialRange     = errors.New("tx: serial out of range")
	ErrNoOutputs       = errors.New("tx: no outputs")
	ErrZeroAmount      = errors.New("tx: output amount below 1 unit")
	ErrRepeatedAddress = errors.New("tx: two outputs go to the same address")
	ErrRepeatedInput   = errors.New("tx: an input is listed twice")
	ErrOverflow        = errors.New("tx: amounts overflow")
	ErrClaimSupply     = errors.New("tx: claim outputs do not add up to the whole supply")
	// ErrClosedClaim: a claim on a closed batch must have exactly one
	// output, paying the whole supply to the batch's claim address (TE 3).
	ErrClosedClaim    = errors.New("tx: a claim on a closed batch must pay the whole supply to the batch's claim address in one output")
	ErrWitnessCount   = errors.New("tx: wrong number of witnesses")
	ErrWitness        = errors.New("tx: invalid witness")
	ErrAlreadyClaimed = errors.New("tx: credit already claimed in this history")
	ErrNotClaimed     = errors.New("tx: credit not claimed in this history")
	ErrMissingInput   = errors.New("tx: an input is not an unspent portion in this history")
	ErrWrongCredit    = errors.New("tx: an input is a portion of another credit")
	ErrConservation   = errors.New("tx: outputs do not add up to the inputs")
	// ErrWaiting: the credit's batch does not exist at this node yet. The
	// transaction is not invalid; it waits for its batch (SB 8.2).
	ErrWaiting = series.ErrWaiting
)

// Input names a portion: the tid of the transaction that created it and its
// position among that transaction's outputs.
type Input struct {
	TID   hash.Hash `json:"tid"`
	Index uint32    `json:"index"`
}

// String returns "<tid short>:<index>", the form used in the design.
func (in Input) String() string { return fmt.Sprintf("%s:%d", in.TID.Short(), in.Index) }

// Output is an address and an amount. Output i of transaction t becomes
// the portion (t, i).
type Output struct {
	Address hash.Hash `json:"address"`
	Amount  uint64    `json:"amount"`
}

// Tx is a transaction.
type Tx struct {
	Credit    series.CreditID  `json:"credit"`
	Inputs    []Input          `json:"inputs"`
	Outputs   []Output         `json:"outputs"`
	Witnesses []policy.Witness `json:"witnesses"`
}

// IsClaim reports whether t has no inputs.
func (t *Tx) IsClaim() bool { return len(t.Inputs) == 0 }

// Body returns encode(credit, inputs, outputs), the bytes the tid covers.
func (t *Tx) Body() []byte {
	w := encoding.NewWriter(48 + 36*len(t.Inputs) + 40*len(t.Outputs))
	t.writeBody(w)
	return w.Bytes()
}

// The credit is credit_id = pool_id ∥ credit_serial_id (step 4a, D241).
func (t *Tx) writeBody(w *encoding.Writer) {
	w.Raw(t.Credit.Pool[:])
	w.U64(t.Credit.Serial)
	w.Count(len(t.Inputs))
	for _, in := range t.Inputs {
		w.Raw(in.TID[:]).U32(in.Index)
	}
	w.Count(len(t.Outputs))
	for _, out := range t.Outputs {
		w.Raw(out.Address[:]).U64(out.Amount)
	}
}

// TID returns H("PO-tx" ∥ body). Witnesses are left out, so adding or
// replacing a witness never changes the tid.
func (t *Tx) TID(h hash.Func) hash.Hash { return h(hash.TagTx, t.Body()) }

// Encode returns the full transaction: the body followed by the witnesses.
func (t *Tx) Encode() []byte {
	w := encoding.NewWriter(t.Size())
	t.EncodeTo(w)
	return w.Bytes()
}

// Size returns len(t.Encode()) without building it (ORANGE-017).
func (t *Tx) Size() int {
	c := encoding.NewCounter()
	t.EncodeTo(c)
	return c.Len()
}

// EncodeTo writes the full transaction to w.
func (t *Tx) EncodeTo(w *encoding.Writer) {
	t.writeBody(w)
	w.Count(len(t.Witnesses))
	for _, wit := range t.Witnesses {
		wit.Encode(w)
	}
}

// Decode reads a full transaction written by Encode.
func Decode(b []byte) (*Tx, error) {
	r := encoding.NewReader(b)
	t := DecodeFrom(r)
	if err := r.Finish(); err != nil {
		return nil, fmt.Errorf("tx: decode: %w", err)
	}
	return t, nil
}

// DecodeFrom reads one full transaction from r. Check r.Err afterwards.
//
// No count is capped: a valid transaction may hold any number of inputs,
// outputs and witnesses (consensus audit C2, D117). Reader.Count refuses a
// count the bytes left could not hold, so what is allocated stays in
// proportion to the bytes received.
func DecodeFrom(r *encoding.Reader) *Tx {
	return decodeFrom(r)
}

func decodeFrom(r *encoding.Reader) *Tx {
	t := &Tx{}
	r.Into(t.Credit.Pool[:])
	t.Credit.Serial = r.U64()
	n := r.Count(0, 36)
	if n > 0 {
		t.Inputs = make([]Input, n)
		for i := range t.Inputs {
			r.Into(t.Inputs[i].TID[:])
			t.Inputs[i].Index = r.U32()
		}
	}
	n = r.Count(0, 40)
	t.Outputs = make([]Output, n)
	for i := range t.Outputs {
		r.Into(t.Outputs[i].Address[:])
		t.Outputs[i].Amount = r.U64()
	}
	n = r.Count(0, 20)
	t.Witnesses = make([]policy.Witness, 0, n)
	for i := 0; i < n && r.Err() == nil; i++ {
		t.Witnesses = append(t.Witnesses, policy.DecodeWitness(r))
	}
	return t
}

// CheckCredit checks that m is a credit of s that exists at this node:
// ErrSerialRange when no batch can ever hold it, ErrWaiting when its batch
// does not exist here yet (SB 8.2).
func CheckCredit(s *series.Series, m series.CreditID) error {
	err := s.CheckCredit(m)
	if errors.Is(err, series.ErrNoSerial) {
		return fmt.Errorf("%w: %v", ErrSerialRange, err)
	}
	return err
}

// OutputSum returns the sum of the output amounts.
func (t *Tx) OutputSum() (uint64, error) {
	var sum uint64
	for _, o := range t.Outputs {
		var carry uint64
		sum, carry = bits.Add64(sum, o.Amount, 0)
		if carry != 0 {
			return 0, ErrOverflow
		}
	}
	return sum, nil
}

// CheckStateless checks the rules that do not depend on any history. For a
// claim it also checks the witnesses, one per output, against each output's
// address. tid must be t.TID(s.Hash()).
func CheckStateless(s *series.Series, t *Tx, tid hash.Hash) error {
	if err := CheckForm(s, t); err != nil {
		return err
	}
	if t.IsClaim() {
		return checkWitnesses(s, t, tid, ClaimOwners(t), "output")
	}
	return nil
}

// CheckForm is CheckStateless without a claim's witnesses: only rules
// that cost no signature check.
func CheckForm(s *series.Series, t *Tx) error {
	if err := CheckCredit(s, t.Credit); err != nil {
		return err
	}
	if len(t.Outputs) == 0 {
		return ErrNoOutputs
	}
	addrs := make(map[hash.Hash]struct{}, len(t.Outputs))
	for _, o := range t.Outputs {
		if o.Amount == 0 {
			return ErrZeroAmount
		}
		if _, dup := addrs[o.Address]; dup {
			return ErrRepeatedAddress
		}
		addrs[o.Address] = struct{}{}
	}
	sum, err := t.OutputSum()
	if err != nil {
		return err
	}
	if t.IsClaim() {
		if sum != s.Supply() {
			return ErrClaimSupply
		}
		// The batch exists here: CheckCredit waits for it otherwise.
		if b, ok := s.BatchOfPool(s.PoolOf(t.Credit.Serial)); !ok {
			return ErrWaiting
		} else if !b.Open() && (len(t.Outputs) != 1 || t.Outputs[0].Address != b.ClaimAddress) {
			return ErrClosedClaim
		}
		if len(t.Witnesses) != len(t.Outputs) {
			return ErrWitnessCount
		}
		return nil
	}
	seen := make(map[Input]struct{}, len(t.Inputs))
	for _, in := range t.Inputs {
		if _, dup := seen[in]; dup {
			return ErrRepeatedInput
		}
		seen[in] = struct{}{}
	}
	if len(t.Witnesses) != len(t.Inputs) {
		return ErrWitnessCount
	}
	return nil
}

// Portion is an unspent output as a history state holds it.
type Portion struct {
	Serial  uint64    `json:"serial"`
	Address hash.Hash `json:"address"`
	Amount  uint64    `json:"amount"`
}

// View is the state a transaction is checked against: the claims made and
// the portions left unspent in the history that ends at some entry.
type View interface {
	// Unspent returns the portion named by in, if it is unspent.
	Unspent(in Input) (Portion, bool)
	// Claimed reports whether the credit with this serial has a claim.
	Claimed(serial uint64) bool
}

// CheckAgainst checks the rules that depend on the state v. It assumes
// CheckStateless has passed. Witness signatures are checked last, since they
// are the most expensive step.
func CheckAgainst(s *series.Series, v View, t *Tx, tid hash.Hash) error {
	owners, err := Owners(v, t)
	if err != nil || t.IsClaim() {
		return err // a claim's witnesses are CheckStateless's
	}
	return checkWitnesses(s, t, tid, owners, "input")
}

// Owners runs CheckAgainst's rules short of the witnesses and returns the
// address each witness must satisfy: each input's for a spend, each
// output's for a claim. It assumes CheckForm has passed and verifies no
// signature.
func Owners(v View, t *Tx) ([]hash.Hash, error) {
	if t.IsClaim() {
		if v.Claimed(t.Credit.Serial) {
			return nil, ErrAlreadyClaimed
		}
		return ClaimOwners(t), nil
	}
	if !v.Claimed(t.Credit.Serial) {
		return nil, ErrNotClaimed
	}
	owners := make([]hash.Hash, len(t.Inputs))
	var in uint64
	for i, input := range t.Inputs {
		p, ok := v.Unspent(input)
		if !ok {
			return nil, fmt.Errorf("%w: %s", ErrMissingInput, input)
		}
		if p.Serial != t.Credit.Serial {
			return nil, ErrWrongCredit
		}
		var carry uint64
		in, carry = bits.Add64(in, p.Amount, 0)
		if carry != 0 {
			return nil, ErrOverflow
		}
		owners[i] = p.Address
	}
	out, err := t.OutputSum()
	if err != nil {
		return nil, err
	}
	if in != out {
		return nil, ErrConservation
	}
	return owners, nil
}

// ClaimOwners returns the address each of a claim's witnesses must
// satisfy: each output's. It reads no state, since CheckStateless checks a
// claim's witnesses before any state rule (RED-233, decision D618).
func ClaimOwners(t *Tx) []hash.Hash {
	owners := make([]hash.Hash, len(t.Outputs))
	for i, o := range t.Outputs {
		owners[i] = o.Address
	}
	return owners
}

// checkWitnesses checks witness i against owners[i] in order and stops at
// the first that fails.
func checkWitnesses(s *series.Series, t *Tx, tid hash.Hash, owners []hash.Hash, what string) error {
	if len(owners) != len(t.Witnesses) {
		return ErrWitnessCount
	}
	if i, err := s.CheckWitnesses(t.Witnesses, owners, tid); err != nil {
		return fmt.Errorf("%w: %s %d: %v", ErrWitness, what, i, err)
	}
	return nil
}

// Preverify checks t's witnesses against owners, the addresses Owners
// returned, ahead of Check, and has the series remember each that passes,
// so Check, which may run under a node's lock, does not verify them again.
// It stops at the first witness that fails and returns that error: a
// witness never satisfies an address it does not match, so only items
// that passed every cheaper rule cost signature checks, and a bad one
// costs one (RED-009, decision D107). It never changes what Check returns.
func Preverify(s *series.Series, t *Tx, tid hash.Hash, owners []hash.Hash) error {
	what := "input"
	if t.IsClaim() {
		what = "output"
	}
	return checkWitnesses(s, t, tid, owners, what)
}

// Check runs CheckStateless and then CheckAgainst.
func Check(s *series.Series, v View, t *Tx, tid hash.Hash) error {
	if err := CheckStateless(s, t, tid); err != nil {
		return err
	}
	return CheckAgainst(s, v, t, tid)
}
