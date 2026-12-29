package policy

import "sort"

// IsQuantumSafe reports whether a is a post-quantum algorithm: the
// ML-DSA (FIPS 204) and SLH-DSA (FIPS 205) sets.
func IsQuantumSafe(a AlgID) bool {
	switch a {
	case AlgMLDSA44, AlgMLDSA65, AlgMLDSA87, AlgSLHDSASHA2128s, AlgSLHDSASHA2256s:
		return true
	}
	return false
}

// KeyOptions returns the key algorithms of allowed that this build knows,
// in alphabetical order of their names. A key option's id, as tools take
// and show it, is its position in this list, from 0, and option 0 is the
// default for a new key (D217). The order is the tools' only: a series
// still lists its algorithms by number, and the bytes are unchanged.
func KeyOptions(allowed []AlgID) []KeyAlg {
	var out []KeyAlg
	seen := map[AlgID]bool{}
	for _, id := range allowed {
		if a, ok := Default().Alg(id); ok && !seen[id] {
			seen[id] = true
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out
}
