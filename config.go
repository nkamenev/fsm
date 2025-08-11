package fsm

// Config defines the configuration for a finite state machine (FSM).
// It specifies the initial state, states, events, and global hooks and transitions.
// If specific hooks or transitions are not defined for events or states,
// the FSM applies the global ones.
type Config[E, S comparable] struct {
	Init       S
	States     States[E, S]
	Events     Events[E, S]
	Transition func(S) (S, error)
	StateHooks StateHooks[E, S]
	EventHooks EventHooks[E, S]
	FSMHooks   FSMHooks[E, S]
}

// New creates a new FSM instance from the configuration.
// It delegates to the package-level New function, passing the configuration's fields as arguments.
// Returns the initialized FSM or an error if the configuration is invalid.
func (c *Config[E, S]) New() (*FSM[E, S], error) {
	return New(
		c.Init,
		c.States,
		c.Events,
		Transition[E](c.Transition),
		GetStateHooks(c.StateHooks),
		GetEventHooks(c.EventHooks),
		GetFSMHooks(c.FSMHooks),
	)
}

// configGlobal holds global configuration options for the FSM.
// It stores default transition and hooks applied when specific ones are not defined.
type configGlobal[E, S comparable] struct {
	Transition func(S) (S, error)
	StateHooks StateHooks[E, S]
	EventHooks EventHooks[E, S]
	FSMHooks   FSMHooks[E, S]
}

// Option is a function type that modifies the global configuration of the FSM.
// It allows setting default transitions and hooks during FSM initialization.
type Option[E, S comparable] func(*configGlobal[E, S])

// Transition creates an Option that sets the global transition function for the FSM.
func Transition[E, S comparable](transition func(S) (S, error)) Option[E, S] {
	return func(cfg *configGlobal[E, S]) {
		cfg.Transition = transition
	}
}

// GetFSMHooks creates an Option that sets the global FSM hooks.
func GetFSMHooks[E, S comparable](fsmHooks FSMHooks[E, S]) Option[E, S] {
	return func(cfg *configGlobal[E, S]) {
		cfg.FSMHooks = fsmHooks
	}
}

// GetStateHooks creates an Option that sets the global state hooks.
func GetStateHooks[E, S comparable](stateHooks StateHooks[E, S]) Option[E, S] {
	return func(cfg *configGlobal[E, S]) {
		cfg.StateHooks = stateHooks
	}
}

// GetEventHooks creates an Option that sets the global event hooks.
func GetEventHooks[E, S comparable](eventHooks EventHooks[E, S]) Option[E, S] {
	return func(cfg *configGlobal[E, S]) {
		cfg.EventHooks = eventHooks
	}
}

// OnEnterState creates an Option that sets the global OnEnter state hook.
func OnEnterState[E, S comparable](hook func(OnEnterStateContext[E, S])) Option[E, S] {
	return func(cfg *configGlobal[E, S]) {
		cfg.StateHooks.OnEnter = hook
	}
}

// OnExitState creates an Option that sets the global OnExit state hook.
func OnExitState[E, S comparable](hook func(OnExitStateContext[E, S])) Option[E, S] {
	return func(cfg *configGlobal[E, S]) {
		cfg.StateHooks.OnExit = hook
	}
}

// Guard creates an Option that sets the global Guard hook for events.
func Guard[E, S comparable](guard func(GuardContext[E, S])) Option[E, S] {
	return func(cfg *configGlobal[E, S]) {
		cfg.EventHooks.Guard = guard
	}
}

// OnEnterEvent creates an Option that sets the global OnEnter event hook.
func OnEterEvent[E, S comparable](hook func(OnEnterEventContext[E, S])) Option[E, S] {
	return func(cfg *configGlobal[E, S]) {
		cfg.EventHooks.OnEnter = hook
	}
}

// OnExitEvent creates an Option that sets the global OnExit event hook.
func OnExitEvent[E, S comparable](hook func(OnExitEventContext[E, S])) Option[E, S] {
	return func(cfg *configGlobal[E, S]) {
		cfg.EventHooks.OnExit = hook
	}
}

// OnErrorEvent creates an Option that sets the global OnError event hook.
func OnErrorEvent[E, S comparable](hook func(OnErrorContext[E, S])) Option[E, S] {
	return func(cfg *configGlobal[E, S]) {
		cfg.EventHooks.OnError = hook
	}
}
