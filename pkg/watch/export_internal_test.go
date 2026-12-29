package watch

import "github.com/JogginTheNoggin/crypto-mint-net/pkg/node"

// ObservePools hands ev to the hub as the node would, for a benchmark
// that replays recorded credit-path events (O12.2).
func (h *Hub) ObservePools(ev node.PoolEvent) { h.observePools(ev) }
