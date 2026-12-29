package node

import (
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/seriesver"
)

// SetVersionsConfig sets the batch versions' configuration of the nodes
// opened after it, for a test, and returns a function that puts it back.
func SetVersionsConfig(c seriesver.Config) (undo func()) {
	old := versionsConfig
	versionsConfig = c
	return func() { versionsConfig = old }
}

// PruneAged runs the pending age timer's work once (RED-206).
func PruneAged(n *Node) { n.pruneAged() }

// SetAgingEvery sets how often the pending age timer of nodes opened
// after it runs, for a test, and returns a function that puts it back.
func SetAgingEvery(d time.Duration) (undo func()) {
	old := agingEvery
	agingEvery = d
	return func() { agingEvery = old }
}

// HoldMu takes the node's lock for a test and returns its release.
func HoldMu(n *Node) (release func()) {
	n.mu.Lock()
	return n.mu.Unlock
}

// AgingStopped reports whether n's pending age timer has stopped.
func AgingStopped(n *Node) bool {
	if n.agingDone == nil {
		return true
	}
	select {
	case <-n.agingDone:
		return true
	default:
		return false
	}
}
