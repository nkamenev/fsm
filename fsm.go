package fsm

// States is a map of state identifiers to their associated state hooks.
type States[E, S comparable] map[S]StateHooks[E, S]

// Events is a map of event identifiers to their associated event data.
type Events[E, S comparable] map[E]EventData[E, S]

type transition[S comparable] struct {
	fn func(S) (S, error)
	to S
}

func (t transition[S]) apply(s S) (S, error) {
	if t.fn == nil {
		return t.to, nil
	}
	return t.fn(s)
}

// trKey is a composite key used to index transitions in the FSM.
type trKey[E, S comparable] struct {
	event E
	state S
}

// FSM represents a finite state machine with generic types for events, states, inputs, and outputs.
// It supports the initial and current state, transition rules, and interceptors for
// handling states and events.
type FSM[E, S comparable] struct {
	transitions map[trKey[E, S]]transition[S]
	stateHooks  map[S]StateHooks[E, S]
	events      map[E]event[E, S]
	deferred    *multiQueue[E, S]
	hooks       FSMHooks[E, S]
	init, curr  S
}

// New creates a new instance of the FSM with the specified initial state, states, events,
// and parameters.
// It checks the configuration and initializes transitions and intercepts.
// Returns an error if the states or events are empty, the initial state is invalid,
// or the states are out of sync with the events.
func New[E, S comparable](init S, states States[E, S], events Events[E, S], options ...Option[E, S]) (*FSM[E, S], error) {
	if len(states) == 0 {
		return nil, EmptyStatesError
	}
	if len(events) == 0 {
		return nil, EmptyEventsError
	}
	if _, ok := states[init]; !ok {
		return nil, InvalidStateError[S]{init}
	}
	conf := &configGlobal[E, S]{}
	for _, opt := range options {
		opt(conf)
	}

	transitions := make(map[trKey[E, S]]transition[S], len(events))
	sHooks := make(map[S]StateHooks[E, S], len(states))
	for state, sData := range states {
		hooks := StateHooks[E, S]{
			OnEnter: sData.OnEnter,
			OnExit:  sData.OnExit,
		}
		if hooks.OnEnter == nil && conf.StateHooks.OnEnter != nil {
			hooks.OnEnter = conf.StateHooks.OnEnter
		}
		if hooks.OnExit == nil && conf.StateHooks.OnExit != nil {
			hooks.OnExit = conf.StateHooks.OnExit
		}
		sHooks[state] = hooks
	}

	_events := make(map[E]event[E, S], len(events))
	// Process each event and its associated data.
	for e, eData := range events {
		if eData.From == nil || len(eData.From) == 0 {
			return nil, InvalidEventError[E]{e}
		}
		trFn := eData.Transition
		// Use global transition if event-specific transition is not defined.
		if trFn == nil {
			if conf.Transition == nil {
				if _, ok := sHooks[eData.To]; !ok {
					return nil, NoTransitionDefinedError[E]{e}
				}
			} else {
				trFn = conf.Transition
			}
		}
		tr := transition[S]{fn: trFn, to: eData.To}
		// Validate states and set up transitions and hooks for each event-state pair.
		for _, state := range eData.From {
			_, ok := states[state]
			if !ok {
				return nil, InvalidStateError[S]{state}
			}
			transitions[trKey[E, S]{e, state}] = tr
		}
		// Set up event hooks, using global hooks if not defined.
		hooks := EventHooks[E, S]{
			Guard:   eData.Guard,
			OnEnter: eData.OnEnter,
			OnExit:  eData.OnExit,
			OnError: eData.OnError,
		}
		if hooks.Guard == nil && conf.EventHooks.Guard != nil {
			hooks.Guard = conf.EventHooks.Guard
		}
		if hooks.OnEnter == nil && conf.EventHooks.OnEnter != nil {
			hooks.OnEnter = conf.EventHooks.OnEnter
		}
		if hooks.OnExit == nil && conf.EventHooks.OnExit != nil {
			hooks.OnExit = conf.EventHooks.OnExit
		}
		if hooks.OnError == nil && conf.EventHooks.OnError != nil {
			hooks.OnError = conf.EventHooks.OnError
		}
		_events[e] = event[E, S]{eData.From, hooks, eData.OnUnavailable}
	}
	return &FSM[E, S]{
		transitions: transitions,
		stateHooks:  sHooks,
		events:      _events,
		deferred:    newMultiQueue[E, S](len(states)),
		hooks:       conf.FSMHooks,
		init:        init,
		curr:        init,
	}, nil
}

// Event handles an incoming event and performs a state transition if one is defined.
//
// Execution flow:
//  1. Checks if the event is registered.
//  2. Checks if a transition exists for the current state and the event.
//  3. Executes the event's Guard hook (if defined). If it returns an error, the transition is aborted.
//  4. Executes the event's OnEnter hook (if defined).
//  5. Executes the OnExit hook of the current state (if defined).
//  6. Executes the transition function, which returns the next state. If nil, the transition is direct.
//  7. If the transition fails, calls the event's OnError hook (if defined) and returns the error.
//     In this case, the FSM remains in the current state.
//  8. Updates the current state of the FSM.
//  9. Executes the OnEnter hook of the new state (if defined).
//
// 10. Executes the event's OnExit hook (if defined).
//
// Error handling:
//   - If any step fails (unknown event, no transition, guard failure, transition error, etc.),
//     the corresponding OnError hook is invoked (if defined), and the FSM state is not changed.
func (fsm *FSM[E, S]) Event(event E) (err error) {
	// Initialize event context with current state and input.
	eCtx := &eventContext[E, S]{
		event: event,
		prev:  fsm.curr,
	}
	// Check if the event exists.
	e, ok := fsm.events[event]
	if !ok {
		eCtx.err = InvalidEventError[E]{event}
		fsm.hooks.onError(eCtx)
		return eCtx.err
	}
	// Check if a transition exists for the current state and event.
	transition, ok := fsm.transitions[trKey[E, S]{event, fsm.curr}]
	if !ok {
		switch e.onUnavailable {
		case Reject:
			eCtx.err = NoTransitionError[E, S]{event, fsm.curr}
			e.onError(eCtx)
			return eCtx.err
		case Ignore:
			return nil
		case Defer:
			fsm.deferred.push(e.from, event)
			return nil
		}
	}

	// Perform a security interception for custom event validation.
	e.guard(eCtx)
	if eCtx.err != nil {
		e.onError(eCtx)
		return eCtx.err
	}
	// Execute event entry hook.
	e.onEnter(eCtx)
	// Check if the current state has valid hook.
	oldHooks, ok := fsm.stateHooks[fsm.curr]
	if !ok {
		eCtx.err = InvalidCurrentStateError[S]{fsm.curr}
		e.onError(eCtx)
		return eCtx.err
	}
	// Execute state exit hook for the current state.
	oldHooks.onExit(eCtx)
	// Perform the transition to compute the next state and output.
	next, err := transition.apply(fsm.curr)
	if err != nil {
		e.onError(eCtx)
		return err
	}
	// Validate the next state.
	newHooks, ok := fsm.stateHooks[next]
	if !ok {
		eCtx.err = InvalidNextStateError[S]{next}
		e.onError(eCtx)
		return eCtx.err
	}
	// Update the event context and current state.
	eCtx.next = next
	fsm.curr = next
	// Execute state entry hook for the next state.
	newHooks.onEnter(eCtx)
	// Execute event exit hook.
	e.onExit(eCtx)
	return nil
}

func (fsm *FSM[E, S]) EventWithDeferred(event E) (error, []error) {
	err := fsm.Event(event)
	return err, fsm.Deferred()
}

// ProcessDeferred обрабатывает отложенные события, если таковые есть, для текущего состояния.
// Возвращает true, если хотя бы одно событие было обработано.
func (fsm *FSM[E, S]) Deferred() []error {
	deferred := make([]error, 0, fsm.deferred.size)
	for fsm.deferred.has(fsm.curr) {
		event, ok := fsm.deferred.pop(fsm.curr)
		if !ok {
			break
		}
		err := fsm.Event(event)
		deferred = append(deferred, err)
	}
	return deferred
}

func (fsm *FSM[E, S]) HasDeferred() bool {
	return fsm.deferred.has(fsm.curr)
}

// Start returns the FSM's init state.
func (fsm *FSM[E, S]) Start() S {
	return fsm.init
}

// Can checks if the given event is valid for the current state.
func (fsm *FSM[E, S]) Can(event E) bool {
	_, ok := fsm.transitions[trKey[E, S]{event, fsm.curr}]
	return ok
}

// Is checks if the FSM is currently in the specified state.
func (fsm *FSM[E, S]) Is(state S) bool {
	return fsm.curr == state
}

// Current returns the current state of the FSM.
func (fsm *FSM[E, S]) Current() S {
	return fsm.curr
}

func (fsm *FSM[E, S]) Reset() {
	fsm.deferred.clear()
	fsm.curr = fsm.init
}
