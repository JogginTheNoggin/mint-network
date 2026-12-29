package rpc

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/filter"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/hash"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/watch"
)

func withSeries(v url.Values, series *hash.Hash) url.Values {
	if series != nil {
		v.Set("series", series.String())
	}
	return v
}

// Follows returns what the node policy follows and what the node follows
// now.
func (c *Client) Follows() (FollowReply, error) {
	var out FollowReply
	return out, c.do("GET", "/v1/follow", nil, &out)
}

// Follow changes the node policy's follow list and, unless NoReload, makes
// the node apply it. The node's interface restarts while it does, so the
// next call may need to wait for it (Dial again once rpc.addr is back).
func (c *Client) Follow(req FollowRequest) (FollowReply, error) {
	var out FollowReply
	return out, c.do("POST", "/v1/follow", req, &out)
}

// Reload makes the node apply its node policy again.
func (c *Client) Reload() error {
	var out map[string]bool
	return c.do("POST", "/v1/reload", struct{}{}, &out)
}

// Watch streams the events f selects to fn until ctx is done, fn returns
// an error, or the node ends the stream. Stream notices (hello, ping, end,
// missed) are passed to fn too; their Kind is not one of filter.Kinds. It
// returns nil when the node ended the stream (for instance to reload) and
// ctx's error when ctx was cancelled.
func (c *Client) Watch(ctx context.Context, f filter.Filter, fn func(watch.Event) error) error {
	req, err := http.NewRequestWithContext(ctx, "GET", c.base+"/v1/watch?"+f.Values().Encode(), nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := (&http.Client{}).Do(req) // no timeout: the stream is long-lived
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		e := &Error{Status: resp.StatusCode}
		if err := json.NewDecoder(resp.Body).Decode(e); err != nil || e.Code == "" {
			return fmt.Errorf("rpc: watch: HTTP %d", resp.StatusCode)
		}
		return e
	}
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 64<<10), 16<<20)
	for sc.Scan() {
		var ev watch.Event
		if err := json.Unmarshal(sc.Bytes(), &ev); err != nil {
			return fmt.Errorf("rpc: watch: %w", err)
		}
		if err := fn(ev); err != nil {
			return err
		}
		if ev.Kind == "end" {
			return nil
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return sc.Err()
}
