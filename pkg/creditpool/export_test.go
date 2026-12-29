package creditpool

// PruneAll is Prune with every pool walked, as before ORANGE-064, so a
// test can compare it with Prune skipping the pools not changed.
func (c *Series) PruneAll() Pruned {
	c.mu.Lock()
	for _, p := range c.pools {
		p.changed = true
	}
	c.mu.Unlock()
	return c.Prune()
}

// Indexed returns how many credit entries and pool entries the ask
// index names (RED-176).
func (c *Series) Indexed() (credits, pools int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.creditAt), len(c.poolAt)
}

// TouchPools makes the structs of pools 0 to n-1, as items naming them
// did before RED-176, so a test can time a lookup beside them.
func (c *Series) TouchPools(n uint64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k := uint64(0); k < n; k++ {
		if _, err := c.pool(k); err != nil {
			panic(err)
		}
	}
}

// Fresh returns how many pool entries of pool k are taken since the last
// Prune and spared by the next one (C7, RED-206).
func (c *Series) Fresh(k uint64) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	if p := c.pools[k]; p != nil {
		return len(p.fresh)
	}
	return 0
}
