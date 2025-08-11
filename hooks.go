package fsm

import "context"

// FSMHooks defines global hooks for the FSM.
type FSMHooks[E, S comparable] struct {
	OnError func(OnErrorContext[E, S])
}

// onError executes the OnError hook for the FSM if defined, setting the hook name in the context.
func (h FSMHooks[E, S]) onError(c *eventContext[E, S]) {
	c.hook = "OnError"
	if h.OnError != nil {
		h.OnError(c)
	}
}

// StateHooks defines hooks for state transitions, triggered when entering or exiting a state.
type StateHooks[E, S comparable] struct {
	OnEnter    func(OnEnterStateContext[E, S]) // Hook called when entering a state.
	OnExit     func(OnExitStateContext[E, S])  // Hook called when exiting a state.
	OnEnterCtx func(context.Context, OnEnterStateContext[E, S])
	OnExitCtx  func(context.Context, OnExitStateContext[E, S])
}

// onEnter executes the OnEnter state hook if defined, setting the hook name in the context.
func (h StateHooks[E, S]) onEnter(c *eventContext[E, S]) {
	c.hook = "OnEnter"
	if h.OnEnter != nil {
		h.OnEnter(c)
	}
}

// onExit executes the OnExit state hook if defined, setting the hook name in the context.
func (h StateHooks[E, S]) onExit(c *eventContext[E, S]) {
	c.hook = "OnExit"
	if h.OnExit != nil {
		h.OnExit(c)
	}
}

// EventHooks defines hooks for event processing, covering validation, entry, exit, and error handling.
type EventHooks[E, S comparable] struct {
	Guard      func(GuardContext[E, S])
	OnEnter    func(OnEnterEventContext[E, S])
	OnExit     func(OnExitEventContext[E, S])
	OnError    func(OnErrorContext[E, S])
	GuardCtx   func(context.Context, GuardContext[E, S])
	OnEnterCtx func(context.Context, OnEnterEventContext[E, S])
	OnExitCtx  func(context.Context, OnExitEventContext[E, S])
	OnErrorCtx func(context.Context, OnErrorContext[E, S])
}

// guard executes the Guard hook if defined, setting the hook name in the context.
func (h EventHooks[E, S]) guard(c *eventContext[E, S]) {
	c.hook = "Guard"
	if h.Guard != nil {
		h.Guard(c)
	}
}

// onEnter executes the OnEnter event hook if defined, setting the hook name in the context.
func (h EventHooks[E, S]) onEnter(c *eventContext[E, S]) {
	c.hook = "OnEnter"
	if h.OnEnter != nil {
		h.OnEnter(c)
	}
}

// onError executes the OnError event hook if defined, setting the hook name in the context.
func (h EventHooks[E, S]) onError(c *eventContext[E, S]) {
	c.hook = "OnError"
	if h.OnError != nil {
		h.OnError(c)
	}
}

// onExit executes the OnExit event hook if defined, setting the hook name in the context.
func (h EventHooks[E, S]) onExit(c *eventContext[E, S]) {
	c.hook = "OnExit"
	if h.OnExit != nil {
		h.OnExit(c)
	}
}
