package nodepolicy_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
)

// S7-02 (G17.2a, D353): the outside batch sources. By default manual
// import is on, registry batches are off and no issuer site is read; each
// can be set and round-trips through node.json; no setting turns the
// network off.
func TestS702OutsideBatchSources(t *testing.T) {
	def := nodepolicy.Default()
	if def.BatchSources.NoImport || def.BatchSources.Registry || len(def.BatchSources.IssuerSites) != 0 || def.CheckImport() != nil {
		t.Fatalf("defaults: %+v", def.BatchSources)
	}
	b, err := json.Marshal(def)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "batch_sources") {
		t.Fatal("default node.json writes batch_sources")
	}
	set := def
	set.BatchSources = nodepolicy.BatchSources{NoImport: true, Registry: true, IssuerSites: []string{"https://issuer.example/batches.json"}}
	if err := set.Validate(); err != nil {
		t.Fatal(err)
	}
	b, err = json.Marshal(set)
	if err != nil {
		t.Fatal(err)
	}
	var back nodepolicy.Policy
	if err := json.Unmarshal(b, &back); err != nil || !reflect.DeepEqual(back.BatchSources, set.BatchSources) {
		t.Fatalf("round trip: %+v %v", back.BatchSources, err)
	}
	if err := set.CheckImport(); !errors.Is(err, nodepolicy.ErrSourceOff) {
		t.Fatalf("import off: %v", err)
	}
	for _, sites := range [][]string{{" "}, make([]string, nodepolicy.MaxIssuerSites+1), {"ftp://issuer.example/b.json"}} { // RED-207: http, https or file only
		bad := def
		bad.BatchSources.IssuerSites = sites
		if err := bad.Validate(); !errors.Is(err, nodepolicy.ErrInvalid) {
			t.Fatalf("%d issuer sites: %v", len(sites), err)
		}
	}
	// The network is always on: no field of BatchSources names it.
	ty := reflect.TypeOf(nodepolicy.BatchSources{})
	for i := range ty.NumField() {
		if n := strings.ToLower(ty.Field(i).Name); strings.Contains(n, "network") || strings.Contains(n, "peer") {
			t.Fatalf("a batch source setting %s", ty.Field(i).Name)
		}
	}
}
