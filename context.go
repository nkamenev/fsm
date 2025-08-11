package fsm

// eventContext represents the context for an FSM event during processing.
// It holds information about the hook, event, current and next states, input,
// output, and any errors that occur.
type eventContext[E, S comparable] struct {
	hook       string
	event      E
	prev, next S
	err        error
}

// Hook returns the name of the currently executing hook.
func (c *eventContext[E, S]) Hook() string {
	return c.hook
}

// Event returns the event being processed in the context.
func (c *eventContext[E, S]) Event() E {
	return c.event
}

// Prev returns the previous (current) state of the FSM before the transition.
func (c *eventContext[E, S]) Prev() S {
	return c.prev
}

// Next returns the next state of the FSM after the transition.
func (c *eventContext[E, S]) Next() S {
	return c.next
}

// Error returns any error that occurred during event processing.
func (c *eventContext[E, S]) Error() error {
	return c.err
}

// Reject sets an error in the event context, typically used by the Guard hook to reject an event.
// This prevents further processing and triggers the OnError hook.
func (c *eventContext[E, S]) Reject(err error) {
	c.err = err
}

// beforeTransitionCtx defines the interface for context information available
// before a state transition.
type beforeTransitionContext[E, S comparable] interface {
	Hook() string
	Event() E
	Prev() S
}

// afterTransitionCtx defines the interface for context information available
// after a state transition.
type afterTransitionContext[S comparable] interface {
	Next() S
}

// GuardCtx defines the context for the Guard hook, used to validate an event
// before processing.
// It extends beforeTransitionCtx and adds the ability to reject the event with an error.
type GuardContext[E, S comparable] interface {
	beforeTransitionContext[E, S]
	Reject(err error)
}

// OnEnterEventCtx defines the context for the OnEnter event hook, called when
// an event is initiated.
// It provides access to information available before the transition.
type OnEnterEventContext[E, S comparable] interface {
	beforeTransitionContext[E, S]
}

// OnExitEventCtx defines the context for the OnExit event hook, called
// after a successful transition.
// It provides access to both pre-transition and post-transition information.
type OnExitEventContext[E, S comparable] interface {
	beforeTransitionContext[E, S]
	afterTransitionContext[S]
}

// OnExitStateCtx defines the context for the OnExit state hook, called when
// exiting the current state.
// It provides access to information available before the transition.
type OnExitStateContext[E, S comparable] interface {
	beforeTransitionContext[E, S]
}

// OnEnterStateCtx defines the context for the OnEnter state hook, called when
// entering a new state.
// It provides access to both pre-transition and post-transition information.
type OnEnterStateContext[E, S comparable] interface {
	beforeTransitionContext[E, S]
	afterTransitionContext[S]
}

// OnErrorCtx defines the context for the OnError hook, called when an error
// occurs during event processing.
// It provides access to pre-transition, post-transition (if applicable), and error information.
type OnErrorContext[E, S comparable] interface {
	beforeTransitionContext[E, S]
	afterTransitionContext[S]
	Error() error
}
