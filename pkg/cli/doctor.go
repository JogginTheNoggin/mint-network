package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/grind"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/node"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/p2p"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/rpc"
)

// poon doctor checks a node's setup and says what to fix (GREEN-004). It
// only reads: it never writes a file, takes the data directory's lock or
// dials anything but the node's own local addresses, so it is safe to run
// beside a running node.

// Check results.
const (
	checkOK   = "ok"
	checkWarn = "warn"
	checkFail = "fail"
	checkSkip = "skip"
)

// Check is one line of a doctor report.
type Check struct {
	Name   string `json:"name"`
	Result string `json:"result"`
	Detail string `json:"detail"`
	Fix    string `json:"fix,omitempty"`
	// FixArgs is the fix as a poon command line, when the fix is one
	// command, so a front end can offer to run exactly that (GREEN-022).
	FixArgs []string `json:"fix_args,omitempty"`
}

// DoctorReport is what poon doctor -json prints.
type DoctorReport struct {
	Dir    string  `json:"dir"`
	OK     bool    `json:"ok"` // no check failed
	Checks []Check `json:"checks"`
}

func doctorCmd(args []string, out io.Writer) error {
	fs := newFlagSet("doctor", out)
	w := addWhere(fs)
	asJSON := fs.Bool("json", false, "print the report as JSON (the same as -o json)")
	format := fs.String("o", "", "output: json, or table; default: the readable report")
	if err := fs.Parse(args); err != nil {
		return err
	}
	switch *format {
	case "", "json", "table":
	default:
		return fmt.Errorf("-o must be json or table, not %q", *format)
	}
	rep := doctor(out, w.resolve())
	// A fix run as printed must change the node policy that was checked:
	// when -root, -policy or -dir chose it, each fix_args names it by
	// -dir, or "poon grind schedule set" would change the current one
	// (GREEN-036).
	chosen := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "root" || f.Name == "policy" || f.Name == "dir" {
			chosen = true
		}
	})
	if chosen {
		for i, c := range rep.Checks {
			if len(c.FixArgs) > 0 {
				rep.Checks[i].FixArgs = append(slices.Clone(c.FixArgs), "-dir", rep.Dir)
			}
		}
	}
	if *asJSON || *format != "" {
		f := *format
		if *asJSON {
			f = "json"
		}
		wide := false
		if err := (&outputFlags{format: &f, wide: &wide}).write(out, rep); err != nil {
			return err
		}
	} else {
		fmt.Fprintf(out, "data directory %s\n", rep.Dir)
		// The name column is as wide as the longest name, so a longer one
		// (open-files, D172) keeps every detail and fix in line (GREEN-053).
		w := 8
		for _, c := range rep.Checks {
			w = max(w, len(c.Name))
		}
		for _, c := range rep.Checks {
			fmt.Fprintf(out, "%-4s  %-*s  %s\n", c.Result, w, c.Name, c.Detail)
			if c.Fix != "" {
				fmt.Fprintf(out, "%s  fix: %s\n", strings.Repeat(" ", 4+2+w), c.Fix)
			}
		}
	}
	if !rep.OK {
		return errors.New("doctor: some checks failed")
	}
	return nil
}

// doctor runs every check on the data directory dir. A check that needs an
// earlier one to pass is skipped when it did not.
func doctor(out io.Writer, dir string) DoctorReport {
	rep := DoctorReport{Dir: dir, OK: true}
	add := func(c Check) {
		rep.Checks = append(rep.Checks, c)
		if c.Result == checkFail {
			rep.OK = false
		}
	}
	skipRest := func(names ...string) {
		for _, n := range names {
			add(Check{Name: n, Result: checkSkip, Detail: "needs the checks above"})
		}
	}

	// 1. The node policy.
	path := filepath.Join(dir, nodepolicy.FileName)
	p, err := nodepolicy.Load(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		add(Check{Name: "policy", Result: checkFail, Detail: "no node policy at " + path,
			Fix: "poon init (or poon init -example to try the worked example), or pick one with -policy or -dir", FixArgs: []string{"init"}})
		skipRest("files", "series", "grind", "rpc", "p2p")
		return rep
	case err != nil:
		add(Check{Name: "policy", Result: checkFail, Detail: err.Error(), Fix: "correct " + path + "; poon node refuses it as it is"})
		skipRest("files", "series", "grind", "rpc", "p2p")
		return rep
	}
	add(Check{Name: "policy", Result: checkOK, Detail: fmt.Sprintf("%s parses and validates (series: %d, follow rules: %d)", path, len(p.Series), len(p.Follow))})
	for _, n := range p.Lowered {
		// No command writes such a field (p2p.check_seconds has none), so
		// the fix names the value to write (GREEN-044); the command form
		// went with grind.layer_rate (CO-12d, D621).
		add(Check{Name: "policy", Result: checkWarn, Detail: n.String(), Fix: fmt.Sprintf("set %s to %d in %s", n.Field, n.Now, path)})
	}
	for _, c := range unknownSettingsChecks(p) {
		add(c)
	}

	// 2. Who can read the node's files.
	add(filesCheck(dir))

	// 3. The listed series.
	accepted, refused := p.Accepted()
	switch {
	case len(refused) > 0:
		var why []string
		for _, r := range refused {
			why = append(why, fmt.Sprintf("series %d: %v", r.Index, r.Reason))
		}
		fix := "a series that is not accepted is not followed; correct or remove it in the policy"
		add(Check{Name: "series", Result: checkWarn, Detail: fmt.Sprintf("%d accepted, %d not: %s", len(accepted), len(refused), strings.Join(why, "; ")),
			Fix: fix})
	case len(accepted) == 0:
		add(Check{Name: "series", Result: checkWarn, Detail: "the policy lists no series, so the node follows nothing",
			Fix: "add a series with poon init -series FILE, then poon follow"})
	default:
		add(Check{Name: "series", Result: checkOK, Detail: fmt.Sprintf("%d accepted", len(accepted)) + builtinNote(accepted)})
	}

	// A followed series with no witness ceiling, or one above
	// CeilingLimit: one witness can take seconds to check (RED-083).
	var loose []string
	for _, a := range accepted {
		if w := nodepolicy.CeilingWarning(a.Series.Params()); w != "" {
			loose = append(loose, fmt.Sprintf("series %s: %s", a.Series.ID().Short(), w))
		}
	}
	if len(loose) > 0 {
		add(Check{Name: "ceiling", Result: checkWarn, Detail: strings.Join(loose, "; "),
			Fix: "follow such a series only on purpose; poon policy limits -set series_ceiling=N declines new ones on import"})
	}

	// One pool item log per batch version the data directory holds, and
	// room for peers, as the node counts them: a limit below that fails
	// later with "too many open files" (ORANGE-037, RED-235, D622). The
	// limit is this process's, as Go raised it at start, which is the
	// node's when it is started from the same shell or service.
	if fl := nodepolicy.CheckFileLimit(node.PoolItemLogs(dir)); fl.Low {
		add(Check{Name: "open-files", Result: checkWarn, Detail: fl.String(),
			Fix: fmt.Sprintf("raise the open file limit to at least %d (ulimit -n, or LimitNOFILE= in a systemd unit), or follow fewer series", fl.Need)})
	} else if fl.Known {
		add(Check{Name: "open-files", Result: checkOK, Detail: fmt.Sprintf("the open file limit is %d; the batch versions held need at most %d", fl.Soft, fl.Need)})
	}

	// An older build's pool logs are neither read nor changed: the owner
	// removes them (W-79, D622).
	if b, ok := node.OldPools(dir); ok {
		path := filepath.Join(dir, node.OldPoolsDirName)
		add(Check{Name: "old-pools", Result: checkWarn,
			Detail: fmt.Sprintf("%s holds an older build's pool logs (%d bytes), not read since CO-12d", path, b),
			Fix:    "remove " + path})
	}

	// A release node.json keeps that does not check is left out, and its
	// series followed with the parts proven without it (RED-073).
	var bad []string
	for _, a := range accepted {
		if a.ReleaseErr != nil {
			bad = append(bad, fmt.Sprintf("series %s: %v", a.Series.ID().Short(), a.ReleaseErr))
		}
	}
	if len(bad) > 0 {
		add(Check{Name: "releases", Result: checkWarn, Detail: "not used: " + strings.Join(bad, "; "),
			Fix: "give the node a valid release with poon batch add FILE; it replaces the one kept"})
	}

	// 4. Grinding: the devices, and the grind section's.
	add(grindCheck(p, accepted))

	// 5. The local RPC, and through it the running node.
	if p.ListenAddr() == "" {
		add(Check{Name: "rpc", Result: checkSkip, Detail: "rpc.listen is off in the policy, so no command can reach the node"})
		skipRest("p2p")
		return rep
	}
	c, running := rpcCheck(out, dir)
	add(c)
	if !running {
		skipRest("p2p")
		return rep
	}

	// 6. The running node's release and port mapping.
	if st, ok := nodeStatus(out, dir); ok {
		add(releaseCheck(st))
		if c, ok := portMapCheck(st); ok {
			add(c)
		}
	}

	// 7. Peers.
	add(p2pCheck(out, dir, p))
	return rep
}

// unknownSettingsChecks reports the settings in node.json this release
// does not know (W-1, D184): kept ones as a note, and those inside list
// entries, which the next save drops, as a warning (GREEN-057).
func unknownSettingsChecks(p nodepolicy.Policy) []Check {
	var out []Check
	oldKept, u := nodepolicy.Retired(p.UnknownSettings())
	oldDropped, d := nodepolicy.Retired(p.UnknownDropped())
	if old := append(oldKept, oldDropped...); len(old) > 0 {
		// Names a rename retired, named as old rather than as written by
		// a newer release (RED-151).
		out = append(out, Check{Name: "policy", Result: checkWarn,
			Detail: fmt.Sprintf("%d %s in %s from before the renames (D233), not used: %s",
				len(old), plural(len(old), "key is an old name", "keys are old names"), nodepolicy.FileName, nodepolicy.NameSome(old, 20)),
			Fix: "write the new " + plural(len(old), "name", "names") + " in " + nodepolicy.FileName + "; there is no migration"})
	}
	if len(u) > 0 {
		// A warning, not a note (RED-225): the key does nothing here,
		// whether this release removed it, a later one added it or it is
		// misspelt. No list of removed keys (D596).
		out = append(out, Check{Name: "policy", Result: checkWarn,
			Detail: fmt.Sprintf("%d %s this release does not know (from another release, or misspelt), kept on every save but not used: %s",
				len(u), plural(len(u), "setting", "settings"), strings.Join(u, ", ")),
			Fix: "remove " + plural(len(u), "it", "them") + " from " + nodepolicy.FileName + ", or run the release that wrote " + plural(len(u), "it", "them")})
	}
	if len(d) > 0 {
		out = append(out, Check{Name: "policy", Result: checkWarn,
			Detail: fmt.Sprintf("%d %s this release does not know %s, where the next save of %s drops %s: %s",
				len(d), plural(len(d), "setting", "settings"), plural(len(d), "sits inside a list entry", "sit inside list entries"), nodepolicy.FileName, plural(len(d), "it", "them"), nodepolicy.NameSome(d, 20)),
			Fix: "if another release wrote " + plural(len(d), "it", "them") + ", run that release, or copy " + nodepolicy.FileName + " aside before changing settings with this one; if " + plural(len(d), "it is", "they are") + " misspelt, correct " + nodepolicy.FileName})
	}
	for _, n := range p.BuildNotes() {
		// W-65, W-66: taken, but not used as written.
		out = append(out, Check{Name: "policy", Result: checkWarn, Detail: n,
			Fix: "with poon policy build, set -rivals to a rule this release knows or list fewer series, pools or credits with -for; or run the newer poon that wrote it"})
	}
	if r := p.RefusedJobs(); len(r) > 0 {
		// W-64, W-72: refused alone, kept as written on every save.
		out = append(out, Check{Name: "policy", Result: checkWarn,
			// Each reason says why (an unknown key or level, or a target that
			// needs a level, RED-226); the fix names no cause (W-76).
			Detail: fmt.Sprintf("%d grind %s in %s %s refused; %s not run but kept as written on every save: %s",
				len(r), plural(len(r), "job", "jobs"), nodepolicy.FileName, plural(len(r), "is", "are"), plural(len(r), "it is", "they are"), strings.Join(r, "; ")),
			Fix: "remove " + plural(len(r), "it", "them") + " with poon grind schedule, or run the release that wrote " + plural(len(r), "it", "them")})
	}
	if f := p.FoldedSettings(); len(f) > 0 {
		out = append(out, Check{Name: "policy", Result: checkWarn,
			Detail: fmt.Sprintf("%d %s in %s %s a setting's name in another letter case, read as that setting; the next save writes its own name: %s",
				len(f), plural(len(f), "key", "keys"), nodepolicy.FileName, plural(len(f), "spells", "spell"), nodepolicy.NameSome(f, 20)),
			Fix: "write each setting once, under its own name, in " + nodepolicy.FileName})
	}
	return out
}

// releaseCheck compares the running node's release with this poon's
// (W-10, D184): after an upgrade the node keeps running the old binary
// until it restarts (GREEN-057).
func releaseCheck(st rpc.StatusReply) Check {
	c := Check{Name: "release"}
	mine := node.RunningRelease()
	theirs := st.Release
	show := func(r node.Release) string {
		if r.Commit == "" {
			return r.Version
		}
		return r.Version + " (" + r.Commit + ")"
	}
	switch {
	case theirs.Version == "":
		c.Result = checkWarn
		c.Detail = "the node does not say its release, so it runs one older than this poon " + show(mine)
		c.Fix = "restart the node so it runs this release"
	case theirs.Version != mine.Version || (theirs.Commit != "" && mine.Commit != "" && theirs.Commit != mine.Commit):
		c.Result = checkWarn
		c.Detail = "the node runs " + show(theirs) + ", but this poon is " + show(mine)
		c.Fix = "if this poon is the upgrade, restart the node so it runs it; otherwise use the poon that matches the node"
	default:
		c.Result = checkOK
		c.Detail = "the node runs " + show(theirs) + ", as this poon does"
	}
	return c
}

// nodeStatus asks the running node for its status.
func nodeStatus(out io.Writer, dir string) (rpc.StatusReply, bool) {
	cl, err := dialNode(out, dir)
	if err != nil {
		return rpc.StatusReply{}, false
	}
	st, err := cl.Status()
	return st, err == nil
}

// portMapCheck reports the port mapping (p2p.port_map, D182), when the
// policy asks for one.
func portMapCheck(st rpc.StatusReply) (Check, bool) {
	pm := st.PortMap
	if pm == nil || pm.Mode == p2p.PortMapOff {
		return Check{}, false
	}
	c := Check{Name: "port-map"}
	switch pm.State {
	case p2p.PortMapAdvertised:
		c.Result = checkOK
		life := "until the node stops"
		if pm.LeaseSeconds > 0 {
			life = fmt.Sprintf("leased for %s and renewed", time.Duration(pm.LeaseSeconds)*time.Second)
		}
		c.Detail = fmt.Sprintf("the router forwards %s (%s, %s); a dial to it reached this node, so peers are offered it", pm.Advertised, pm.Method, life)
	case p2p.PortMapSkipped:
		c.Result = checkOK
		// The one reason that holds, when the node says which (GREEN-056).
		why := pm.Reason
		if why == "" {
			why = "p2p.advertise is set by hand, which always wins, or the node accepts no peers (p2p.listen is off)"
		}
		c.Detail = "p2p.port_map is set but not used: " + why
	case p2p.PortMapTrying:
		c.Result = checkOK
		c.Detail = "asking the router for a mapping"
	case p2p.PortMapUnconfirmed:
		c.Result = checkWarn
		c.Detail = fmt.Sprintf("the router mapped %s, but a dial to it did not reach this node, so it is not offered and the mapping was removed", pm.External) + nextTry(pm)
		c.Fix = "many routers cannot loop a connection back to their own address; if " + pm.External + " reaches this node from outside, set p2p.advertise to it"
	case p2p.PortMapNotPublic:
		c.Result = checkWarn
		c.Detail = fmt.Sprintf("the router's external address %s is not public: this network is behind another NAT, such as carrier-grade NAT, so no mapping can reach this node", pm.External) + nextTry(pm)
		c.Fix = "the node works with outbound connections only; for inbound ones ask the provider for a public address, or run it where it has one"
	default:
		c.Result = checkWarn
		// Name the router asked, and when the node asks again, so a
		// runner who fixes the router knows whether to wait or reload
		// (GREEN-056).
		asked := "no gateway was found"
		if pm.Gateway != "" {
			asked = "asked the router at " + pm.Gateway
		}
		c.Detail = "the router gave no mapping (" + asked + "): " + pm.Error + nextTry(pm)
		c.Fix = "turn on NAT-PMP, PCP or UPnP in the router, or set p2p.port_map_gateway if that is not your router; otherwise forward the port by hand and set p2p.advertise. The node keeps trying, and poon reload tries again at once"
	}
	return c, true
}

// nextTry says when the node asks the router again, if it said.
func nextTry(pm *p2p.PortMapStatus) string {
	if pm.NextTry.IsZero() {
		return ""
	}
	in := time.Until(pm.NextTry).Round(time.Second)
	if in < 0 {
		in = 0
	}
	return fmt.Sprintf("; it asks again in %s", in)
}

// grindCheck reports the devices this machine grinds on, a device the
// grind section names that is not there, and a hash of the followed
// series that only the generic grinder can grind (package grind, M11).
func grindCheck(p nodepolicy.Policy, accepted []nodepolicy.Accepted) Check {
	devs := grind.Default.Detect()
	want := ""
	if p.Grind != nil {
		want = p.Grind.Device
		for _, j := range p.Grind.Jobs {
			if j.Device != "" && j.Device != grind.Auto && want == "" {
				want = j.Device
			}
		}
	}
	ids := make([]string, len(devs))
	for i, d := range devs {
		ids[i] = d.ID
	}
	var slow []string
	for _, a := range accepted {
		id := a.Series.Params().HashID
		pl, err := grind.Default.Choose(devs, id, want, 0)
		if err != nil {
			return Check{Name: "grind", Result: checkFail, Detail: err.Error(),
				Fix: "set grind.device in the policy to auto or one of: " + strings.Join(ids, ", ")}
		}
		if pl.Fallback {
			slow = append(slow, pl.Reason)
		}
	}
	if len(slow) > 0 {
		return Check{Name: "grind", Result: checkWarn, Detail: strings.Join(slow, "; "),
			Fix: "grinding works but slower; poon grind bench shows how fast"}
	}
	jobs := 0
	if p.Grind != nil {
		jobs = len(p.Grind.Jobs)
	}
	// Devices found but without a grinder are named apart, so a GPU
	// that cannot grind is not read as one that can (the owner's finding 11).
	var grinds, idle []string
	gpu := false
	for _, d := range devs {
		if len(d.Hashes) > 0 || d.Generic {
			grinds = append(grinds, d.ID)
			gpu = gpu || d.Kind == grind.GPU
		} else {
			idle = append(idle, d.ID)
		}
	}
	detail := fmt.Sprintf("grinds on: %s; jobs in the policy: %d", strings.Join(grinds, ", "), jobs)
	if !gpu {
		// Say why no GPU grinds, even when none was found to name
		// (GREEN-066).
		detail += "; " + grind.OpenCLStatus()
	}
	if len(idle) > 0 {
		detail += fmt.Sprintf("; found but no grinder runs on: %s (poon grind devices says why)", strings.Join(idle, ", "))
	}
	return Check{Name: "grind", Result: checkOK, Detail: detail}
}

// filesCheck reports a data directory or token others can read.
func filesCheck(dir string) Check {
	if runtime.GOOS == "windows" {
		return Check{Name: "files", Result: checkSkip, Detail: "permission bits are not checked on Windows"}
	}
	var loose []string
	for _, f := range []string{dir, filepath.Join(dir, rpc.TokenFile), filepath.Join(dir, rpc.ViewTokenFile)} {
		st, err := os.Stat(f)
		if err != nil {
			continue // a token is made on first start
		}
		if st.Mode().Perm()&0o077 != 0 {
			loose = append(loose, fmt.Sprintf("%s is %v", f, st.Mode().Perm()))
		}
	}
	if len(loose) > 0 {
		return Check{Name: "files", Result: checkWarn, Detail: "others can read: " + strings.Join(loose, ", "),
			Fix: "chmod 700 " + dir + "; chmod 600 " + filepath.Join(dir, "rpc.*token")}
	}
	return Check{Name: "files", Result: checkOK, Detail: "only the node's user can read the data directory and tokens"}
}

// rpcCheck reports whether the node answers, and so whether it runs.
func rpcCheck(out io.Writer, dir string) (Check, bool) {
	addrPath := filepath.Join(dir, rpc.AddrFile)
	if _, err := os.Stat(addrPath); errors.Is(err, fs.ErrNotExist) {
		return Check{Name: "rpc", Result: checkWarn, Detail: "the node is not running (no " + rpc.AddrFile + ")", Fix: "poon node", FixArgs: []string{"node"}}, false
	}
	cl, err := dialNode(out, dir)
	if errors.Is(err, rpc.ErrNoProof) {
		return Check{Name: "rpc", Result: checkFail, Detail: "something that is not this node answers at the address in " + rpc.AddrFile + ": it could not prove it knows " + rpc.TokenFile + ", so the token was not sent",
			Fix: "another program may hold the node's port; stop it, or set rpc.listen to another address, and start the node"}, false
	}
	var dial *net.OpError
	if errors.As(err, &dial) {
		return Check{Name: "rpc", Result: checkFail, Detail: rpc.AddrFile + " is left over: nothing answers at its address (" + dial.Error() + ")",
			Fix: "the node stopped without cleaning up; start it with poon node, which rewrites the file"}, false
	}
	if err != nil {
		return Check{Name: "rpc", Result: checkFail, Detail: err.Error(), Fix: "restart the node; it writes a new token if " + rpc.TokenFile + " is missing"}, false
	}
	st, err := cl.Status()
	var re *rpc.Error
	var ne net.Error
	var oe *net.OpError
	switch {
	case err == nil && st.PolicyChanged:
		return Check{Name: "rpc", Result: checkWarn, Detail: fmt.Sprintf("the node answers, following %d series, but %s has changed since it loaded it, and the change waits for a reload", len(st.Series), nodepolicy.FileName),
			Fix: "poon reload", FixArgs: []string{"reload"}}, true
	case err == nil:
		return Check{Name: "rpc", Result: checkOK, Detail: fmt.Sprintf("the node answers, following %d series", len(st.Series))}, true
	case errors.As(err, &re) && re.Code == rpc.CodeUnauthorized:
		return Check{Name: "rpc", Result: checkFail, Detail: "the node refuses " + rpc.TokenFile, Fix: "another node may be listening on that address; check " + addrPath}, false
	case errors.As(err, &oe) && oe.Op == "dial", errors.As(err, &ne):
		return Check{Name: "rpc", Result: checkFail, Detail: rpc.AddrFile + " is left over: nothing answers at its address (" + err.Error() + ")",
			Fix: "the node stopped without cleaning up; start it with poon node, which rewrites the file"}, false
	default:
		return Check{Name: "rpc", Result: checkFail, Detail: err.Error()}, false
	}
}

// p2pCheck reports whether the running node accepts peers and has, or can
// find, any.
func p2pCheck(out io.Writer, dir string, p nodepolicy.Policy) Check {
	if p.P2PListenAddr() == "" && len(p.P2P.Peers) == 0 && len(p.P2P.Registries) == 0 {
		return Check{Name: "p2p", Result: checkWarn, Detail: "p2p listen is off and no peers or registries are set, so the node is alone",
			Fix: "add p2p.peers or p2p.registries (poon init -peer ADDR), or set p2p.listen"}
	}
	cl, err := dialNode(out, dir)
	if err != nil {
		return Check{Name: "p2p", Result: checkFail, Detail: err.Error()}
	}
	pr, err := cl.Peers()
	if err != nil {
		return Check{Name: "p2p", Result: checkWarn, Detail: "the node reports no p2p host: " + err.Error()}
	}
	var notes []string
	result := checkOK
	if pr.Listen != "" {
		_, port, _ := net.SplitHostPort(pr.Listen)
		conn, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", port), 2*time.Second)
		if err != nil {
			result = checkWarn
			notes = append(notes, "nothing accepts on "+pr.Listen+" from loopback")
		} else {
			conn.Close()
			notes = append(notes, "accepting on "+pr.Listen)
		}
	}
	notes = append(notes, fmt.Sprintf("%d connected, %d in the peer book", len(pr.Peers), len(pr.Book)))
	fix := ""
	if cr, err := cl.Chases(); err == nil {
		warn, more, f := chasesNotes(cr)
		if warn {
			result = checkWarn
		}
		notes, fix = append(notes, more...), f
	}
	c := Check{Name: "p2p", Result: result, Detail: strings.Join(notes, "; "), Fix: fix}
	if len(pr.Peers) == 0 && len(p.P2P.Peers) == 0 && len(p.P2P.Registries) == 0 {
		c.Result = checkWarn
		c.Fix = "no peers are set; add p2p.peers or p2p.registries so the node can find others"
	}
	return c
}

// chasesNotes reads GET /v1/chases for doctor: whether the node should
// warn, the notes to add and the fix to give. An item sent in parts
// waiting on disk space (the credit path's disk wait since CO-02, C49
// term 6) is not a healthy node (Black's RED-022 condition, D124; C50.3).
func chasesNotes(cr rpc.ChasesReply) (warn bool, notes []string, fix string) {
	if cr.DiskWaitSince != nil {
		warn = true
		notes = append(notes, fmt.Sprintf("%s since %s", p2p.WaitDisk, cr.DiskWaitSince.Format(time.RFC3339)))
	}
	if warn {
		fix = "free disk space where the node keeps its data (its parts directory); the item is taken in by itself once there is room"
	}
	return warn, notes, fix
}

// builtinNote names the built-in series among accepted, so doctor says
// which network a node policy is for: a test node and a real node look
// alike otherwise (GREEN-069).
func builtinNote(accepted []nodepolicy.Accepted) string {
	var names []string
	for _, a := range accepted {
		switch rpc.Builtin(a.Series.ID()) {
		case rpc.BuiltinTestnet:
			names = append(names, "the built-in testnet series (its coins are worth nothing)")
		case rpc.BuiltinQuickTestnet:
			names = append(names, "the built-in quick testnet series (its coins are worth nothing)")
		case rpc.BuiltinDefault:
			names = append(names, "the built-in default series")
		}
	}
	if len(names) == 0 {
		return ""
	}
	return ", " + strings.Join(names, " and ")
}
