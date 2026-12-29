package p2p

import (
	"time"

	"github.com/JogginTheNoggin/crypto-mint-net/pkg/nodepolicy"
	"github.com/JogginTheNoggin/crypto-mint-net/pkg/peers"
)

// FromPolicy returns the host settings a node policy asks for. Settings the
// policy leaves out take the defaults when the host starts.
func FromPolicy(p nodepolicy.Policy) Config {
	c := Config{
		Listen:    p.P2PListenAddr(),
		Advertise: p.P2P.Advertise,

		HideRelease:       p.P2P.AnnounceVersion == "none",
		PortMap:           p.P2P.PortMap,
		PortMapGateway:    p.P2P.PortMapGateway,
		PortMapLease:      time.Duration(nodepolicy.BoundPortMapSeconds.Or(p.P2P.PortMapSeconds)) * time.Second,
		Peers:             append([]string(nil), p.P2P.Peers...),
		MaxPeers:          p.P2P.MaxPeers,
		NoEntryWeights:    p.P2P.NoEntryWeights,
		HeldReleases:      nodepolicy.BoundHeldReleases.Or(p.P2P.HeldReleases),
		WaitBytes:         nodepolicy.BoundWaitMiB.Or(p.P2P.WaitMiB) << 20,
		WaitBytesTotal:    nodepolicy.BoundWaitTotalMiB.Or(p.P2P.WaitTotalMiB) << 20,
		ChaseItemBytes:    nodepolicy.BoundChaseItemsMiB.Or(p.P2P.ChaseItemsMiB) << 20,
		ChaseItemRate:     nodepolicy.BoundChaseItemsRate.Or(p.P2P.ChaseItemsRate),
		ChaseStepRate:     nodepolicy.BoundChaseStepsRate.Or(p.P2P.ChaseStepsRate),
		DiscoverySections: nodepolicy.BoundDiscoverySections.Or(p.P2P.DiscoverySections),
		AskPace:           nodepolicy.BoundAsksPerMinute.Or(p.P2P.AsksPerMinute),
		PartsPushed:       uint64(nodepolicy.BoundPartsPushedMiB.Or(p.P2P.PartsPushedMiB)) << 20,
		PartsMemory:       uint64(nodepolicy.BoundPartsMemoryMiB.Or(p.P2P.PartsMemoryMiB)) << 20,
		PartsMinRate:      uint64(nodepolicy.BoundPartsMinRateKiB.Or(p.P2P.PartsMinRateKiB)) << 10,
		TopK:              nodepolicy.BoundTopK.Or(p.P2P.TopK),

		Registries:      append([]string(nil), p.P2P.Registries...),
		RegistryBatches: p.BatchSources.Registry,
		IssuerSites:     append([]string(nil), p.BatchSources.IssuerSites...),
		MaxOutbound:     p.P2P.MaxOutbound,
		MaxInbound:      p.P2P.MaxInbound,
		NoRelay:         p.P2P.NoRelay,
		HopLimit:        p.P2P.HopLimit,
		RequestRate:     p.P2P.RequestRate,

		AllowLocalPeers: p.P2P.AllowLocalPeers,
		NoDialImported:  p.P2P.NoDialImported,

		UnlistedConns: p.P2P.UnlistedConns,
		StrictReturn:  p.P2P.StrictReturn,
	}
	if p.P2P.RegistrySeconds > 0 {
		c.RegistryEvery = time.Duration(p.P2P.RegistrySeconds) * time.Second
	}
	if p.P2P.PrioritySlots > 0 || p.P2P.BackupSlots > 0 || p.P2P.Margin > 0 {
		c.Slots = peers.DefaultSlots()
		if p.P2P.PrioritySlots > 0 {
			c.Slots.Priority = p.P2P.PrioritySlots
		}
		if p.P2P.BackupSlots > 0 {
			c.Slots.Backup = p.P2P.BackupSlots
		}
		if p.P2P.Margin > 0 {
			c.Slots.Margin = p.P2P.Margin
		}
	}
	switch {
	case p.P2P.ReviewSeconds < 0:
		c.ReviewEvery = -1
	case p.P2P.ReviewSeconds > 0:
		c.ReviewEvery = time.Duration(p.P2P.ReviewSeconds) * time.Second
	}
	c.ChunkSize = pick(p.P2P.ChunkSize, DefaultConfig().ChunkSize)
	// The weight check is never off (D153): -1 or a value over the
	// most, as Load also reads them, is the longest interval.
	switch cs := p.P2P.CheckSeconds; {
	case cs < 0 || cs > nodepolicy.MaxCheckSeconds:
		c.CheckEvery = nodepolicy.MaxCheckSeconds * time.Second
	case cs > 0:
		c.CheckEvery = time.Duration(cs) * time.Second
	}
	switch {
	case p.P2P.PingSeconds < 0:
		c.PingEvery = -1
	case p.P2P.PingSeconds > 0:
		c.PingEvery = time.Duration(p.P2P.PingSeconds) * time.Second
	}
	return c
}

func pick(v, d uint32) uint32 {
	if v == 0 {
		return d
	}
	return v
}
