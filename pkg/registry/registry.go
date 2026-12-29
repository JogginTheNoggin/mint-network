// Package registry reads address registries: public lists of node
// addresses for scopes, where a node with no connections finds its
// first candidates (the design's "Address Registries"). A registry is a
// JSON document at a URL; the design leaves its format open, so this one
// is provisional (decision D44):
//
//	{
//	  "format": 1,
//	  "nodes": [
//	    {"addr": "203.0.113.5:7733", "follows": ["<issuer hex>/<series hex>/*/*"]}
//	  ]
//	}
//
// "follows" uses the text form of wire.Section. Everything read is a
// candidate only: the node checks each address with a follow request
// before peering with it.
package registry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/series"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/wire"
)

// Format is the registry format this package reads.
const Format = 1

// BatchFormat is the batch file format this package reads. It moves
// separately from Format (W-60).
const BatchFormat = 1

// MaxSize bounds a registry document.
const MaxSize = 1 << 20

// MaxBatchSize bounds a batch file.
const MaxBatchSize = 4 << 20

// MaxReleases bounds the releases read from one batch file.
const MaxReleases = 4096

// Entry is one listed node.
type Entry struct {
	Addr    string         `json:"addr"`
	Follows []wire.Section `json:"-"`
	Text    []string       `json:"follows"`
}

type document struct {
	Format  int     `json:"format"`
	Batches string  `json:"batches,omitempty"`
	Nodes   []Entry `json:"nodes"`
}

// Registry is a registry document read in full: its entries, and the
// location of its batch file, resolved against the registry's own, or ""
// when it names none or names one this node will not open. BatchErr says
// why such a location was refused; the entries are kept either way
// (W-59).
type Registry struct {
	Entries  []Entry
	Batches  string
	BatchErr error
}

// Fetch loads the registry at loc: an http or https URL, or a file path
// (file:// or plain). Entries with a bad address or section are skipped;
// a document that is not a registry is an error. A "batches" key is not
// looked at, so no value of it costs an address (W-59).
func Fetch(ctx context.Context, c *http.Client, loc string) ([]Entry, error) {
	data, err := read(ctx, c, loc, MaxSize)
	if err != nil {
		return nil, err
	}
	return Parse(data)
}

// FetchRegistry is Fetch with the batch file's location too, resolved
// against loc (Resolve). A location Resolve refuses leaves Batches empty
// and is reported in BatchErr; the entries are returned all the same.
func FetchRegistry(ctx context.Context, c *http.Client, loc string) (Registry, error) {
	data, err := read(ctx, c, loc, MaxSize)
	if err != nil {
		return Registry{}, err
	}
	d, entries, err := parse(data)
	if err != nil {
		return Registry{}, err
	}
	out := Registry{Entries: entries}
	if d.Batches != "" {
		if b, err := Resolve(loc, d.Batches); err != nil {
			out.BatchErr = err
		} else {
			out.Batches = b
		}
	}
	return out, nil
}

// ErrBatchLocation marks a batch file location a registry may not name.
var ErrBatchLocation = errors.New("registry: batch file location not allowed")

// Resolve returns the batch file location ref, named by the registry at
// loc, as a location of its own: an absolute http or https URL is kept;
// a relative one is taken against loc. A registry read over http or https
// may only name an http or https location, so a registry on the web never
// makes a node open a file on its own machine; a registry read from a file
// may name a file path too, relative to its own folder.
func Resolve(loc, ref string) (string, error) {
	web := strings.HasPrefix(loc, "http://") || strings.HasPrefix(loc, "https://")
	if strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") {
		return ref, nil
	}
	if strings.Contains(ref, "://") || strings.HasPrefix(ref, "file:") {
		if web {
			return "", fmt.Errorf("%w: %q from a registry on the web", ErrBatchLocation, ref)
		}
		if !strings.HasPrefix(ref, "file://") {
			return "", fmt.Errorf("%w: %q", ErrBatchLocation, ref)
		}
		return ref, nil
	}
	if web {
		base, err := url.Parse(loc)
		if err != nil {
			return "", err
		}
		r, err := url.Parse(ref)
		if err != nil || (r.Scheme != "" && r.Scheme != "http" && r.Scheme != "https") {
			return "", fmt.Errorf("%w: %q", ErrBatchLocation, ref)
		}
		return base.ResolveReference(r).String(), nil
	}
	if filepath.IsAbs(ref) {
		return ref, nil
	}
	return filepath.Join(filepath.Dir(strings.TrimPrefix(loc, "file://")), ref), nil
}

// FetchBatches loads the batch file at loc (a location FetchRegistry
// resolved) and returns its releases, unchecked. A release that does not
// decode is skipped; a document that is not a batch file is an error.
func FetchBatches(ctx context.Context, c *http.Client, loc string) ([]series.Release, error) {
	data, err := read(ctx, c, loc, MaxBatchSize)
	if err != nil {
		return nil, err
	}
	return ParseBatches(data)
}

// read loads loc, an http or https URL or a file path, refusing one over
// max bytes.
func read(ctx context.Context, c *http.Client, loc string, max int) ([]byte, error) {
	var body io.ReadCloser
	switch {
	case strings.HasPrefix(loc, "http://") || strings.HasPrefix(loc, "https://"):
		req, err := http.NewRequestWithContext(ctx, "GET", loc, nil)
		if err != nil {
			return nil, err
		}
		resp, err := c.Do(req)
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return nil, fmt.Errorf("registry %s: %s", loc, resp.Status)
		}
		body = resp.Body
	default:
		f, err := openRegular(strings.TrimPrefix(loc, "file://"))
		if err != nil {
			return nil, err
		}
		body = f
	}
	defer body.Close()
	data, err := io.ReadAll(io.LimitReader(body, int64(max)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > max {
		return nil, fmt.Errorf("registry %s: larger than %d bytes", loc, max)
	}
	return data, nil
}

// ErrFormat marks a document that is not a registry this node reads.
var ErrFormat = errors.New("registry: not a registry of a known format")

// Parse reads a registry document's entries. A "batches" key is left
// alone, as a reader from before D353 leaves it.
func Parse(data []byte) ([]Entry, error) {
	_, out, err := parse(data)
	return out, err
}

func parse(data []byte) (document, []Entry, error) {
	var d document
	if err := json.Unmarshal(data, &d); err != nil {
		return d, nil, fmt.Errorf("%w: %v", ErrFormat, err)
	}
	if d.Format != Format {
		return d, nil, fmt.Errorf("%w: format %d", ErrFormat, d.Format)
	}
	var out []Entry
	for _, e := range d.Nodes {
		if wire.CheckAddr(e.Addr) != nil {
			continue
		}
		for _, t := range e.Text {
			if s, err := wire.ParseSection(t); err == nil {
				e.Follows = append(e.Follows, s)
			}
		}
		if len(e.Follows) > 0 {
			out = append(out, e)
		}
	}
	return d, out, nil
}

type batchFile struct {
	Format   int               `json:"format"`
	Releases []json.RawMessage `json:"releases"`
}

// ParseBatches reads a batch file: its releases, unchecked, at most
// MaxReleases. A release that does not decode is skipped.
func ParseBatches(data []byte) ([]series.Release, error) {
	var d batchFile
	if err := json.Unmarshal(data, &d); err != nil {
		return nil, fmt.Errorf("%w: batch file: %v", ErrFormat, err)
	}
	if d.Format != BatchFormat {
		return nil, fmt.Errorf("%w: batch file format %d", ErrFormat, d.Format)
	}
	var out []series.Release
	for _, raw := range d.Releases {
		if len(out) == MaxReleases {
			break
		}
		var r series.Release
		if json.Unmarshal(raw, &r) == nil {
			out = append(out, r)
		}
	}
	return out, nil
}

// EncodeBatches writes a batch file listing rs.
func EncodeBatches(rs []series.Release) ([]byte, error) {
	d := batchFile{Format: BatchFormat, Releases: []json.RawMessage{}}
	for _, r := range rs {
		b, err := json.Marshal(r)
		if err != nil {
			return nil, err
		}
		d.Releases = append(d.Releases, b)
	}
	return json.MarshalIndent(d, "", "  ")
}

// Encode writes a registry document listing entries (by their Follows).
func Encode(entries []Entry) ([]byte, error) {
	return EncodeWithBatches(entries, "")
}

// EncodeWithBatches is Encode naming a batch file at batches ("" for
// none), relative to the registry's own location or absolute.
func EncodeWithBatches(entries []Entry, batches string) ([]byte, error) {
	d := document{Format: Format, Batches: batches, Nodes: []Entry{}}
	for _, e := range entries {
		e.Text = nil
		for _, s := range e.Follows {
			e.Text = append(e.Text, s.Text())
		}
		d.Nodes = append(d.Nodes, e)
	}
	return json.MarshalIndent(d, "", "  ")
}
