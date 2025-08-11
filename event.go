package fsm

type unavailablePolicy uint

const (
	Reject unavailablePolicy = iota
	Ignore
	Defer
)

// EventData defines the configuration for an event in the FSM.
type EventData[E, S comparable] struct {
	From          []S
	To            S
	Transition    func(S) (S, error)
	Guard         func(GuardContext[E, S])
	OnEnter       func(OnEnterEventContext[E, S])
	OnExit        func(OnExitEventContext[E, S])
	OnError       func(OnErrorContext[E, S])
	OnUnavailable unavailablePolicy
}

type event[E, S comparable] struct {
	from []S
	EventHooks[E, S]
	onUnavailable unavailablePolicy
}
