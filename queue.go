package fsm

// multiQueue manages event queues for multiple FSM states,
// ensuring synchronized delivery/removal of "twin" events across multiple queues.
type multiQueue[E, S comparable] struct {
	queues map[S]*eQueue[E] // per-state queues
	pool   *nodePool[E]     // pool for twin node reuse
	size   int
}

// newMultiQueue creates a new multiQueue with an estimated number of states.
func newMultiQueue[E, S comparable](ln int) *multiQueue[E, S] {
	return &multiQueue[E, S]{
		queues: make(map[S]*eQueue[E], ln),
		pool:   newNodePool[E](ln),
	}
}

// has returns true if all provided states have at least one queued event.
func (mq *multiQueue[E, S]) has(states ...S) bool {
	if len(states) == 0 {
		return false
	}
	for _, state := range states {
		if q, ok := mq.queues[state]; !ok || q.isEmpty() {
			return false
		}
	}
	return true
}

// push pushes a shared event into all queues associated with the given states.
func (mq *multiQueue[E, S]) push(states []S, event E) {
	twins := mq.pool.get(event, len(states))
	for i, s := range states {
		qn := twins[i]
		qn.event = event
		q, ok := mq.queues[s]
		if !ok {
			q = &eQueue[E]{}
			mq.queues[s] = q
		}
		qn.q = q
		if q.tail == nil {
			q.head = qn
			q.tail = qn
		} else {
			q.tail.next = qn
			qn.prev = q.tail
			q.tail = qn
		}
	}
	mq.size++
}

// pop pops the front event from the queue for a given state.
// If the event was pushed to multiple queues (twins), removes all linked nodes.
func (mq *multiQueue[E, S]) pop(state S) (E, bool) {
	q, ok := mq.queues[state]
	if !ok || q.isEmpty() {
		var zero E
		return zero, false
	}
	event := q.head.event
	twins := q.head.twins
	for _, twin := range twins {
		twin.remove()
	}
	mq.pool.put(event, twins)
	mq.size--
	return event, true
}

// clear clears all state queues.
func (mq *multiQueue[E, S]) clear() {
	for state, q := range mq.queues {
		for node := q.head; node != nil; {
			next := node.next
			for _, twin := range node.twins {
				twin.remove()
			}
			mq.pool.put(node.event, node.twins)
			node = next
		}
		delete(mq.queues, state)
	}
	mq.size = 0
}

// nodePool efficiently reuses slices of qNodes (twins) for a given event type.
type nodePool[E comparable] struct {
	pool map[E][][]*qNode[E] // maps event to a list of twin batches
}

// newNodePool creates a new nodePool with a hint for expected unique events.
func newNodePool[E comparable](capHint int) *nodePool[E] {
	return &nodePool[E]{
		pool: make(map[E][][]*qNode[E], capHint),
	}
}

// get retrieves a twin slice from the pool.
func (p *nodePool[E]) get(event E, twinsSz int) []*qNode[E] {
	if twinsSz == 0 {
		twinsSz = 1
	}
	twinsPool, ok := p.pool[event]
	var twins []*qNode[E]
	if !ok || len(twinsPool) == 0 {
		return makeTwins[E](twinsSz)
	}
	twins = twinsPool[len(twinsPool)-1]
	p.pool[event] = twinsPool[:len(twinsPool)-1]
	if len(twins) < twinsSz {
		return makeTwins[E](twinsSz)
	}
	return twins
}

// put returns a slice of twin nodes back to the pool for reuse.
func (p *nodePool[E]) put(event E, twins []*qNode[E]) {
	p.pool[event] = append(p.pool[event], twins)
}

// warmup pre-warms the pool for a specific event with a number of preallocated twin batches.
func (p *nodePool[E]) warmup(event E, twinsSz, count int) {
	if twinsSz <= 0 {
		twinsSz = 1
	}
	pool := make([][]*qNode[E], 0, count)
	for i := 0; i < count; i++ {
		pool = append(pool, makeTwins[E](twinsSz))
	}
	p.pool[event] = pool
}

// makeTwins creates a twin slice of qNodes where each node points back to the shared slice.
func makeTwins[E comparable](sz int) []*qNode[E] {
	twins := make([]*qNode[E], sz)
	for i := range twins {
		twins[i] = &qNode[E]{twins: twins}
	}
	return twins
}

// eQueue is a double-linked list queue for a specific FSM state.
type eQueue[E comparable] struct {
	head, tail *qNode[E]
}

// isEmpty returns true if the queue is empty.
func (q *eQueue[E]) isEmpty() bool {
	return q.head == nil
}

// qNode represents a node in the queue. If it's part of a multi-state event,
// `twins` references all sibling nodes pushed to other queues.
type qNode[E comparable] struct {
	q          *eQueue[E]  // back-pointer to parent queue
	event      E           // event payload
	prev, next *qNode[E]   // doubly-linked list pointers
	twins      []*qNode[E] // twin nodes across other queues
}

// remove removes the node from its queue and clears its internal state.
func (n *qNode[E]) remove() {
	if n.q == nil {
		return
	}
	if n.prev == nil {
		n.q.head = n.next
	} else {
		n.prev.next = n.next
	}
	if n.next == nil {
		n.q.tail = n.prev
	} else {
		n.next.prev = n.prev
	}
	n.q = nil
	n.prev = nil
	n.next = nil

	var zeroE E
	n.event = zeroE
}
