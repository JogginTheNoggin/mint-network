package cli

import (
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/creditpool"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// policyBuildCmd is poon policy build (S9-03, D480): the building choices
// of node.json's build section (D367), each spelled out with its default
// and bounds, so a front end shows them on a fresh node too; with a
// change flag it changes them: through the running node, which saves and
// reloads, or in node.json under its lock when no node runs. The
// choices say only what this node builds (G17.4).
func policyBuildCmd(args []string, out io.Writer) error {
	fs := newFlagSet("policy build", out)
	w := addWhere(fs)
	off := fs.String("off", "", "on: build no credit or pool entries (follow only); off: build again")
	creditEntries := fs.String("credit-entries", "", "off: build no credit entries; on: build them again")
	poolEntries := fs.String("pool-entries", "", "off: build no pool entries; on: build them again")
	rivals := fs.String("rivals", "", "the rule among rival pending credit entries on one head that the node's pool entries name: "+strings.Join(ruleNames(), ", "))
	var fors stringList
	fs.Var(&fors, "for", fmt.Sprintf("build only for this, replacing the list: SERIES, or SERIES/pools=K,K/credits=N,N (repeatable; at most %d, each list at most %d; all: everything followed)", nodepolicy.MaxBuildScopes, nodepolicy.MaxBuildList))
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 0 {
		return errors.New("usage: poon policy build [-off on|off] [-credit-entries on|off] [-pool-entries on|off] [-rivals RULE] [-for SERIES[/pools=K,..][/credits=N,..] | all]... [-policy NAME | -dir DIR]")
	}
	var c nodepolicy.BuildChange
	var err error
	if c.Off, err = onOff("off", *off, false); err != nil {
		return err
	}
	if c.NoCreditEntries, err = onOff("credit-entries", *creditEntries, true); err != nil {
		return err
	}
	if c.NoPoolEntries, err = onOff("pool-entries", *poolEntries, true); err != nil {
		return err
	}
	if flagSet(fs, "rivals") {
		if _, err := creditpool.ParseRule(*rivals); err != nil || *rivals == "" {
			return fmt.Errorf("-rivals takes %s, not %q", strings.Join(ruleNames(), ", "), *rivals)
		}
		c.Rivals = rivals
	}
	if len(fors) > 0 {
		list, err := parseBuildFors(fors)
		if err != nil {
			return err
		}
		c.For = &list
	}
	dir := w.resolve()
	path := filepath.Join(dir, nodepolicy.FileName)
	if c.Empty() {
		p, err := nodepolicy.Load(path)
		if err != nil {
			return err
		}
		return writeJSON(out, rpc.BuildPolicyReply{Build: p.BuildView()})
	}
	if viewOnlyOf(out) {
		return errViewOnly("policy build with a change")
	}
	var nodeErr error
	if cl, err := dialThroughReload(out, dir); err == nil {
		req := rpc.BuildPolicyRequest{Change: c}
		r, err := callThroughReload(out, dir, cl, func(c *rpc.Client) (rpc.BuildPolicyReply, error) { return c.SetBuildPolicy(req) })
		if err == nil {
			return writeJSON(out, r)
		}
		var re *rpc.Error
		if errors.As(err, &re) {
			return err
		}
		nodeErr = err
	}
	unlock, err := lockPolicy(dir, "node policy", nodeErr)
	if err != nil {
		return err
	}
	defer unlock()
	p, err := nodepolicy.Load(path)
	if err != nil {
		return err
	}
	changed, err := p.ChangeBuild(c)
	if err != nil {
		return err
	}
	if changed {
		if err := nodepolicy.Save(path, p); err != nil {
			return err
		}
	}
	return writeJSON(out, rpc.BuildPolicyReply{Build: p.BuildView(), Saved: changed})
}

// ruleNames are the rival rules, the default first.
func ruleNames() []string {
	var out []string
	for _, r := range creditpool.Rules {
		out = append(out, string(r))
	}
	return out
}

// onOff reads an on/off flag value; "" leaves the choice unchanged. A
// "no_" choice (invert) is true when the flag says off.
func onOff(name, v string, invert bool) (*bool, error) {
	var on bool
	switch strings.ToLower(v) {
	case "":
		return nil, nil
	case "on", "true", "yes":
		on = true
	case "off", "false", "no":
	default:
		return nil, fmt.Errorf("-%s takes on or off, not %q", name, v)
	}
	b := on != invert
	return &b, nil
}

// parseBuildFors reads the -for values: all alone for everything followed,
// else each SERIES[/pools=K,..][/credits=N,..].
func parseBuildFors(fors []string) ([]nodepolicy.BuildFor, error) {
	if len(fors) == 1 && fors[0] == "all" {
		return []nodepolicy.BuildFor{}, nil
	}
	var list []nodepolicy.BuildFor
	for _, f := range fors {
		parts := strings.Split(f, "/")
		id, err := hash.Parse(parts[0])
		if err != nil {
			return nil, fmt.Errorf("-for %q: the series: %w (all, alone, builds for everything followed)", f, err)
		}
		bf := nodepolicy.BuildFor{Series: id}
		for _, p := range parts[1:] {
			key, vals, ok := strings.Cut(p, "=")
			var dst *[]uint64
			switch {
			case ok && key == "pools" && bf.Pools == nil:
				dst = &bf.Pools
			case ok && key == "credits" && bf.Credits == nil:
				dst = &bf.Credits
			default:
				return nil, fmt.Errorf("-for %q: %q is not pools=K,K or credits=N,N (each once)", f, p)
			}
			*dst = []uint64{}
			for _, v := range strings.Split(vals, ",") {
				n, err := strconv.ParseUint(strings.TrimSpace(v), 10, 64)
				if err != nil {
					return nil, fmt.Errorf("-for %q: %q is not a number", f, v)
				}
				*dst = append(*dst, n)
			}
		}
		list = append(list, bf)
	}
	return list, nil
}
