package series

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/policy"
)

// ErrUnknownKey is returned for series JSON with a key this poon does not
// know: a series made by another poon, which must be unreadable here
// rather than read as another series (RED-071). A key a rename retired is
// named with what replaced it (RED-151).
var ErrUnknownKey = errors.New("series: a key this poon does not know (a series from another version?)")

// limit is a u64 limit in JSON: the number, or "none" for 2^64 − 1
// (NoLimit), which is how it is written. A number that large does not
// survive a reader that keeps numbers as floating point (JavaScript, or
// a map[string]any), so "none" keeps a file the same through any tool.
// The byte form, and so the id, always holds the number.
type limit uint64

func (l limit) MarshalJSON() ([]byte, error) {
	if l == NoLimit {
		return []byte(`"none"`), nil
	}
	return strconv.AppendUint(nil, uint64(l), 10), nil
}

func (l *limit) UnmarshalJSON(b []byte) error {
	if string(b) == `"none"` {
		*l = NoLimit
		return nil
	}
	v, err := strconv.ParseUint(string(b), 10, 64)
	if err != nil {
		return fmt.Errorf("%w: a limit is a whole number from 0 to 2^64 − 1, or \"none\"; got %s", ErrInvalid, b)
	}
	*l = limit(v)
	return nil
}

// paramsJSON is Params as JSON writes it, with the limits as limit.
type paramsJSON struct {
	Alias            string          `json:"alias,omitempty"`
	HashID           hash.ID         `json:"hash"`
	Supply           uint64          `json:"supply_per_credit"`
	PoolSize         uint64          `json:"pool_size"`
	MinLayerStrength uint16          `json:"min_layer_strength"`
	MinEntryStrength uint16          `json:"min_entry_strength"`
	PolicyTypes      []policy.TypeID `json:"policy_types"`
	KeyAlgs          []policy.AlgID  `json:"key_algorithms"`
	MaxWitness       limit           `json:"max_witness_size"`
	MinPools         uint64          `json:"min_pools_per_batch"`
	MaxPools         limit           `json:"max_pools_per_batch"`
	MaxBatches       limit           `json:"max_batches"`
	AllowOpen        bool            `json:"allow_open"`
	AllowClosed      bool            `json:"allow_closed"`
	AllowIssuer      bool            `json:"allow_issuer"`
	AllowRotation    bool            `json:"allow_rotation"`
	Issuer           hash.Hash       `json:"issuer,omitzero"`
	Test             bool            `json:"test,omitempty"`
}

// MarshalJSON writes the series with each limit of 2^64 − 1 as "none".
func (p Params) MarshalJSON() ([]byte, error) {
	return json.Marshal(paramsJSON{
		p.Alias, p.HashID, p.Supply, p.PoolSize, p.MinLayerStrength, p.MinEntryStrength, p.PolicyTypes, p.KeyAlgs,
		limit(p.MaxWitness), p.MinPools, limit(p.MaxPools), limit(p.MaxBatches),
		p.AllowOpen, p.AllowClosed, p.AllowIssuer, p.AllowRotation, p.Issuer, p.Test,
	})
}

// UnmarshalJSON reads a series as MarshalJSON writes it; a limit may also
// be given as the number 18446744073709551615. A key it does not know is
// an error, so a later extension is unreadable here, never misread.
func (p *Params) UnmarshalJSON(b []byte) error {
	var in paramsJSON
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if err := d.Decode(&in); err != nil {
		if isUnknownField(err) {
			return unknownKeyErr("", err)
		}
		return err
	}
	*p = Params{
		in.Alias, in.HashID, in.Supply, in.PoolSize, in.MinLayerStrength, in.MinEntryStrength, in.PolicyTypes, in.KeyAlgs,
		uint64(in.MaxWitness), in.MinPools, uint64(in.MaxPools), uint64(in.MaxBatches),
		in.AllowOpen, in.AllowClosed, in.AllowIssuer, in.AllowRotation, in.Issuer, in.Test,
	}
	return nil
}
