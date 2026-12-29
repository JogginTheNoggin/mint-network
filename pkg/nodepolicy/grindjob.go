package nodepolicy

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/brand"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
)

// GrindLevels are the job levels this build knows: grind.ParseLevel's
// names (a test holds the two to the same list).
var GrindLevels = []string{"pool-entry", "credit-entry", "transaction", "tx"}

// Refused jobs (W-64, W-72; D584; W-73, D589): a grind.jobs entry with a
// key this build does not know, or a level, a later target keyword or an
// hours form it does not know, is refused, that job only.
// It never runs, since dropping the key would run a different job (a
// leveled job would become a pool-wide one on the same hash). Its entry is
// kept as it was in node.json and written back in place, byte for byte, by
// Save, so a rollback and a save never delete the owner's newer job.

// Refused is why this build refuses the job ("unknown key K", "unknown
// level L", "unknown target T" or "unknown hours H"), or "" for a job it
// runs.
func (j GrindJob) Refused() string { return j.refused }

// RefusedNote is the reason poon grind jobs shows for a refused job.
func (j GrindJob) RefusedNote() string {
	switch {
	case j.refused == "":
		return ""
	case strings.HasPrefix(j.refused, noLevelRefusal):
		return "refused: " + j.refused + " (the pool-wide path it ground on is gone; give a level and pool_id)"
	}
	return "refused: " + j.refused + " (from another release, or misspelt)"
}

// noLevelRefusal starts the reason for a job whose target is tx:TID or a
// hash with no level (RED-226, D603): such a job ground on the pool-wide
// path, which no peer takes since CO-02 (D596). It is refused, that job
// only, so the node still starts and runs its other jobs.
const noLevelRefusal = "no level for target "

// noLevelTarget reports whether t is a tx:TID or a hash, the targets a
// job may name only with a level.
func noLevelTarget(t string) bool {
	if strings.HasPrefix(t, "tx:") {
		return true
	}
	_, err := hash.Parse(t)
	return err == nil
}

// UnmarshalJSON reads a job; one this build refuses keeps its raw bytes.
func (j *GrindJob) UnmarshalJSON(b []byte) error {
	type plain GrindJob
	var p plain
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		m := unknownField.FindStringSubmatch(err.Error())
		if m == nil {
			return err
		}
		// Read what it can, for the listing; it never runs.
		var q plain
		if err := json.Unmarshal(b, &q); err != nil {
			return err
		}
		*j = GrindJob(q)
		j.refused, j.raw = "unknown key "+m[1], string(b)
		return nil
	}
	*j = GrindJob(p)
	j.refused, j.raw = "", ""
	switch {
	case j.Level != "" && !slices.Contains(GrindLevels, j.Level):
		j.refused = "unknown level " + strconv.Quote(j.Level)
	case laterTarget(j.Target):
		j.refused = "unknown target " + strconv.Quote(j.Target)
	case j.Level == "" && noLevelTarget(j.Target):
		j.refused = noLevelRefusal + strconv.Quote(j.Target)
	case !hoursKnown(j.Hours):
		j.refused = "unknown hours " + strconv.Quote(j.Hours)
	}
	if j.refused != "" {
		j.raw = string(b)
	}
	return nil
}

// A later target or hours form (W-73, D589): a target this build does not
// know but that is well formed as a later keyword, and an hours value it
// cannot read, refuse that job as an unknown key does, so a node never
// stops over a newer release's job. A malformed known form (a bad TID
// after tx:, tx: without until_from, an empty target) stays an error of
// the whole file (Grind.validate).

// MaxLaterTarget bounds a target keyword this build does not know.
const MaxLaterTarget = 64

var laterTargetForm = regexp.MustCompile(`^[a-z0-9-]+(:[!-~]*)?$`)

// laterTarget reports whether t is not a target this build knows (tip,
// pending, tx:TID, an entry hash) but is well formed as a later keyword:
// lower-case letters, digits and dashes, optionally ":" and a value of
// printable ASCII, at most MaxLaterTarget bytes.
func laterTarget(t string) bool {
	switch {
	case t == "tip", t == "pending", strings.HasPrefix(t, "tx:"), len(t) > MaxLaterTarget:
		return false
	}
	if _, err := hash.Parse(t); err == nil {
		return false
	}
	return laterTargetForm.MatchString(t)
}

// hoursKnown reports whether h is an hours window this build reads.
func hoursKnown(h string) bool {
	_, _, err := ParseHours(h)
	return err == nil
}

// MarshalJSON writes a refused job's entry as it was read, and any other
// job from its fields.
func (j GrindJob) MarshalJSON() ([]byte, error) {
	if j.raw != "" {
		return []byte(j.raw), nil
	}
	type plain GrindJob
	return json.Marshal(plain(j))
}

// RefusedJobs returns the index and reason of each job p's grind section
// refuses, for the log line at start and poon doctor.
func (p Policy) RefusedJobs() []string {
	if p.Grind == nil {
		return nil
	}
	var out []string
	for i, j := range p.Grind.Jobs {
		if j.refused != "" {
			out = append(out, fmt.Sprintf("grind.jobs[%d]: %s", i, j.RefusedNote()))
		}
	}
	return out
}

// keepRefusedRaw gives q's refused jobs p's raw bytes, where a copy
// through JSON (clone) compacted them.
func keepRefusedRaw(p, q *Policy) {
	if p.Grind == nil || q.Grind == nil || len(p.Grind.Jobs) != len(q.Grind.Jobs) {
		return
	}
	for i := range q.Grind.Jobs {
		if q.Grind.Jobs[i].raw != "" && SameJob(p.Grind.Jobs[i], q.Grind.Jobs[i]) {
			q.Grind.Jobs[i].raw = p.Grind.Jobs[i].raw
		}
	}
}

// placeRefused writes each refused job of p into b, an indented node.json,
// as its raw bytes: Save marshals them as placeholders first, so the
// indenting never touches their bytes.
func placeRefused(p Policy, marshal func(Policy) ([]byte, error)) ([]byte, error) {
	if p.Grind == nil || !slices.ContainsFunc(p.Grind.Jobs, func(j GrindJob) bool { return j.raw != "" }) {
		return marshal(p)
	}
	g := *p.Grind
	g.Jobs = slices.Clone(g.Jobs)
	var pairs []string
	for i, j := range g.Jobs {
		if j.raw == "" {
			continue
		}
		mk := strconv.Quote(fmt.Sprintf("%srefused-job-%d-%d", keptMarker(), i, len(pairs)))
		pairs = append(pairs, mk, j.raw)
		g.Jobs[i].raw = mk
	}
	p.Grind = &g
	b, err := marshal(p)
	if err != nil {
		return nil, err
	}
	return []byte(strings.NewReplacer(pairs...).Replace(string(b))), nil
}

// keptMarker is a random prefix no node.json holds, for placeholders.
func keptMarker() string {
	var nonce [16]byte
	_, _ = rand.Read(nonce[:])
	return brand.TempPrefix + "kept-" + hex.EncodeToString(nonce[:]) + "-"
}

// CheckReplaced refuses a whole new grind section that adds a job this
// build refuses: only a refused job next already held in cur, unchanged,
// may stay (W-72), and it takes cur's bytes, since the copy a client read
// and sent back was compacted. A person or front end that types a job
// hears at once.
func CheckReplaced(cur Grind, next *Grind) error {
	for i, j := range next.Jobs {
		if j.refused == "" {
			continue
		}
		k := slices.IndexFunc(cur.Jobs, func(k GrindJob) bool { return k.raw != "" && SameJob(j, k) })
		if k < 0 {
			return fmt.Errorf("%w: job %d: %s: this release does not know it", ErrInvalid, i+1, j.refused)
		}
		next.Jobs[i].raw = cur.Jobs[k].raw
	}
	return nil
}
