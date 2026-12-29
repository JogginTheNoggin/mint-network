package rpc

import (
	"fmt"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/brand"
	"io"
	"net/http"
	"sort"
	"strings"
)

// Metrics: GET /v1/metrics serves what /v1/status and /v1/peers report as
// Prometheus text exposition format 0.0.4, so a node can be scraped and
// graphed without a sidecar. It needs the token like every endpoint (a
// scraper sends it as a bearer token). It reports only what the node
// already reports; it adds no counters of its own (GREEN-002).

const metricsContentType = "text/plain; version=0.0.4; charset=utf-8"

// metric is one family: its name, help, type and samples.
type metric struct {
	name, help, kind string
	samples          []sample
}

type sample struct {
	labels string // already formatted: {a="b",c="d"}, or empty
	value  float64
}

func (m *metric) add(labels string, v float64) { m.samples = append(m.samples, sample{labels, v}) }

func writeMetrics(w io.Writer, ms []*metric) {
	for _, m := range ms {
		fmt.Fprintf(w, "# HELP %s %s\n# TYPE %s %s\n", m.name, m.help, m.name, m.kind)
		for _, s := range m.samples {
			fmt.Fprintf(w, "%s%s %v\n", m.name, s.labels, s.value)
		}
	}
}

// labelValue escapes a label value as the text format requires.
func labelValue(s string) string {
	return strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`).Replace(s)
}

func (h *Handler) metrics(w http.ResponseWriter, r *http.Request) {
	g := func(name, help string) *metric {
		return &metric{name: brand.MetricPrefix + name, help: help, kind: "gauge"}
	}
	// One gauge a followed series, as the status's series rows (CO-12d,
	// D621).
	pending := g("series_pending", "Pending transactions the series' sets per credit hold.")
	for _, st := range h.seriesStatus() {
		pending.add(fmt.Sprintf(`{series="%s"}`, st.Series), float64(st.Pending))
	}
	ms := []*metric{pending}
	if h.host != nil {
		ps := h.host.Peers()
		conn := g("peers_connected", "Connected peers, by direction.")
		var in, out float64
		cats := map[string]float64{}
		sent := &metric{name: brand.MetricPrefix + "peer_sent_total", help: "Messages sent to connected peers.", kind: "counter"}
		recv := &metric{name: brand.MetricPrefix + "peer_received_total", help: "Messages received from connected peers.", kind: "counter"}
		var s, rc float64
		for _, p := range ps {
			if p.Outbound {
				out++
			} else {
				in++
			}
			for _, st := range p.Categories {
				cats[st.Category]++
			}
			s += float64(p.Sent)
			rc += float64(p.Received)
		}
		conn.add(`{direction="inbound"}`, in)
		conn.add(`{direction="outbound"}`, out)
		sent.add("", s)
		recv.add("", rc)
		cat := g("peer_categories", "Connected peers per category, counted once per scope they were verified for.")
		names := make([]string, 0, len(cats))
		for c := range cats {
			names = append(names, c)
		}
		sort.Strings(names)
		for _, c := range names {
			cat.add(fmt.Sprintf(`{category="%s"}`, labelValue(c)), cats[c])
		}
		book := g("peer_book_records", "Nodes in the peer book.")
		book.add("", float64(len(h.host.Book().Records())))
		disk := g("chases_waiting_disk", "1 while an item sent in parts waits for disk space (C49 term 6).")
		nd := 0
		if _, ok := h.host.DiskWaitSince(); ok {
			nd++
		}
		disk.add("", float64(nd))
		ms = append(ms, conn, cat, sent, recv, book, disk)
	}
	ms = append(ms, h.grindMetrics()...)
	w.Header().Set("Content-Type", metricsContentType)
	writeMetrics(w, ms)
}
