package rpc

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/grind"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/tx"
)

// Client calls a node's interface.
type Client struct {
	base  string
	token string
	http  *http.Client
}

// NewClient returns a client for the node at addr (host:port).
func NewClient(addr, token string) *Client {
	return &Client{base: "http://" + addr, token: token, http: &http.Client{Timeout: 5 * time.Minute}}
}

// ErrNotRunning is what Dial returns, wrapped, when no node runs on the
// data directory (no rpc.addr).
var ErrNotRunning = errors.New("rpc: is the node running?")

// Dial returns a client for the node running on dir, reading its address
// and token from the data directory. It sends the token only after the
// server at that address proves it knows it (HelloPath, RED-066).
func Dial(dir string) (*Client, error) {
	a, err := os.ReadFile(filepath.Join(dir, AddrFile))
	if err != nil {
		return nil, fmt.Errorf("%w %w", ErrNotRunning, err)
	}
	t, err := os.ReadFile(filepath.Join(dir, TokenFile))
	if err != nil {
		return nil, err
	}
	return dialProved(strings.TrimSpace(string(a)), strings.TrimSpace(string(t)))
}

// DialView is Dial with the view token, which only reads: every call that
// changes something fails with CodeForbidden.
func DialView(dir string) (*Client, error) {
	a, err := os.ReadFile(filepath.Join(dir, AddrFile))
	if err != nil {
		return nil, fmt.Errorf("%w %w", ErrNotRunning, err)
	}
	t, err := os.ReadFile(filepath.Join(dir, ViewTokenFile))
	if err != nil {
		return nil, err
	}
	return dialProved(strings.TrimSpace(string(a)), strings.TrimSpace(string(t)))
}

func (c *Client) do(method, path string, body, out any) error {
	return c.doHeader(method, path, nil, body, out)
}

// doHeader is do with extra request headers.
func (c *Client) doHeader(method, path string, header map[string]string, body, out any) error {
	var rd io.Reader = bytes.NewReader(nil)
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	return c.doReader(method, path, header, rd, -1, body != nil, out)
}

// doReader is doHeader with the body's JSON already made, read from rd.
func (c *Client) doReader(method, path string, header map[string]string, rd io.Reader, length int64, isJSON bool, out any) error {
	req, err := http.NewRequest(method, c.base+path, rd)
	if err != nil {
		return err
	}
	if length >= 0 {
		// A reader Go cannot size goes out chunked, with no length; the
		// caller that knows it says so, and the node sizes its buffer by
		// it once (RED-040, D148).
		req.ContentLength = length
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if isJSON {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		e := &Error{Status: resp.StatusCode}
		if err := json.NewDecoder(resp.Body).Decode(e); err != nil || e.Code == "" {
			return fmt.Errorf("rpc: %s %s: HTTP %d", method, path, resp.StatusCode)
		}
		return e
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// Status returns every followed pool.
func (c *Client) Status() (StatusReply, error) {
	var r StatusReply
	return r, c.do("GET", "/v1/status", nil, &r)
}

// Peers returns the node's connected peers.
func (c *Client) Peers() (PeersReply, error) {
	var r PeersReply
	return r, c.do("GET", "/v1/peers", nil, &r)
}

// PeerCounts returns the node's connections and its peer book's counts,
// without the book's records.
func (c *Client) PeerCounts() (PeersReply, error) {
	var r PeersReply
	return r, c.do("GET", "/v1/peers?counts=1", nil, &r)
}

// Series returns the known series that are followed.
func (c *Client) Series() ([]SeriesInfo, error) {
	var r []SeriesInfo
	return r, c.do("GET", "/v1/series", nil, &r)
}

// SubmitTx submits a transaction.
func (c *Client) SubmitTx(t *tx.Tx) (TxReply, error) {
	var r TxReply
	return r, c.do("POST", "/v1/tx", TxRequest{Tx: hex.EncodeToString(t.Encode())}, &r)
}

// GrindDevices returns the node's devices.
func (c *Client) GrindDevices() (DevicesReply, error) {
	var r DevicesReply
	return r, c.do("GET", "/v1/grind/devices", nil, &r)
}

// GrindJobs returns the node's grind jobs.
func (c *Client) GrindJobs() ([]grind.Job, error) {
	var r []grind.Job
	return r, c.do("GET", "/v1/grind", nil, &r)
}

// GrindJob returns one grind job.
func (c *Client) GrindJob(id int) (grind.Job, error) {
	var r grind.Job
	return r, c.do("GET", fmt.Sprintf("/v1/grind/%d", id), nil, &r)
}

// GrindStart starts a grind job.
func (c *Client) GrindStart(s grind.Spec) (grind.Job, error) {
	var r grind.Job
	return r, c.do("POST", "/v1/grind", s, &r)
}

// GrindStop stops a grind job and returns how it ended.
func (c *Client) GrindStop(id int) (grind.Job, error) {
	var r grind.Job
	return r, c.do("DELETE", fmt.Sprintf("/v1/grind/%d", id), nil, &r)
}

// GrindStopAll stops every grind job made by source ("" for all).
func (c *Client) GrindStopAll(source string) ([]grind.Job, error) {
	var r []grind.Job
	path := "/v1/grind"
	if source != "" {
		path += "?source=" + url.QueryEscape(source)
	}
	return r, c.do("DELETE", path, nil, &r)
}

// GrindRenew renews job id's lease.
func (c *Client) GrindRenew(id int) (grind.Job, error) {
	var r grind.Job
	return r, c.do("POST", "/v1/grind/"+strconv.Itoa(id)+"/renew", nil, &r)
}

// GrindSchedule returns node.json's grind section.
func (c *Client) GrindSchedule() (ScheduleReply, error) {
	var r ScheduleReply
	return r, c.do("GET", "/v1/grind/schedule", nil, &r)
}

// GrindSetSchedule replaces node.json's grind section; the node applies
// it at once. A change made meanwhile by another client is lost: use
// GrindEditSchedule, or GrindReplaceSchedule with the version read.
func (c *Client) GrindSetSchedule(g nodepolicy.Grind) (ScheduleReply, error) {
	var r ScheduleReply
	return r, c.do("PUT", "/v1/grind/schedule", g, &r)
}

// GrindReplaceSchedule replaces node.json's grind section only if it is
// still at version, as GrindSchedule reported it; otherwise it fails with
// CodeConflict (GUI-014, D125).
func (c *Client) GrindReplaceSchedule(g nodepolicy.Grind, version string) (ScheduleReply, error) {
	var r ScheduleReply
	return r, c.doHeader("PUT", "/v1/grind/schedule", map[string]string{"If-Match": `"` + version + `"`}, g, &r)
}

// GrindEditSchedule applies e to node.json's grind section on the node,
// under its lock, so changes made at once all take effect; the node
// applies the result at once. A stale removal fails with CodeConflict
// (GUI-014, D125).
func (c *Client) GrindEditSchedule(e nodepolicy.GrindEdit) (ScheduleReply, error) {
	var r ScheduleReply
	return r, c.do("POST", "/v1/grind/schedule/edit", e, &r)
}

func creditQuery(series hash.Hash, serial uint64) url.Values {
	return url.Values{"series": {series.String()}, "serial": {strconv.FormatUint(serial, 10)}}
}

// ImportPolicy merges a node policy from a bundle into the node's, or with
// req.DryRun only says what it would change (nodepolicy.Merge, D149).
func (c *Client) ImportPolicy(req PolicyImportRequest) (PolicyImportReply, error) {
	var out PolicyImportReply
	return out, c.do("POST", "/v1/policy/import", req, &out)
}
