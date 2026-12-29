package node

// RED-172 (D273): a batch version's pool ids are worked out lazily, at
// most IndexPools of them when its release is taken (RED-166), so a pool
// entry or layer of a later pool of a wide batch, even one the node runs,
// would be Unknown, not weighed, and ask the network for a batch the node
// holds. The node works out the rest in the background, one IndexStep at
// a time (bounded work under the versions' lock, none under the node's),
// the running chain's versions first; meanwhile such items are Unknown
// with Indexing set and ask for nothing.

// startIndexing starts the worker that indexes the pool ids of every
// held batch version, and gives it a first round.
func (n *Node) startIndexing() {
	n.indexKick = make(chan struct{}, 1)
	n.indexStop = make(chan struct{})
	n.indexDone = make(chan struct{})
	n.indexKick <- struct{}{}
	go n.runIndexing()
}

// kickIndexing wakes the worker after a batch version was taken in.
func (n *Node) kickIndexing() {
	if n.indexKick == nil {
		return // not started yet: startIndexing gives a first round
	}
	select {
	case n.indexKick <- struct{}{}:
	default:
	}
}

// stopIndexing stops the worker and waits for it.
func (n *Node) stopIndexing() {
	if n.indexStop == nil {
		return
	}
	close(n.indexStop)
	<-n.indexDone
}

func (n *Node) runIndexing() {
	defer close(n.indexDone)
	for {
		select {
		case <-n.indexStop:
			return
		case <-n.indexKick:
		}
		for _, id := range n.verIDs {
			hd, ok := n.eng.Versions(id)
			if !ok {
				continue
			}
			for hd.IndexStep(n.runningTip(id)) {
				select {
				case <-n.indexStop:
					return
				default:
				}
			}
		}
	}
}
