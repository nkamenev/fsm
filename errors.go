package fsm

import (
	"errors"
	"fmt"
)

// EmptyStatesError indicates that no states were provided to the FSM.
var EmptyStatesError = errors.New("empty states")

// EmptyEventsError indicates that no events were provided to the FSM.
var EmptyEventsError = errors.New("empty events")

// InvalidStateError represents an error when a state is not defined in the FSM.
type InvalidStateError[S comparable] struct {
	State S
}

func (err InvalidStateError[S]) Error() string {
	return fmt.Sprintf("invalid state %v", err.State)
}

// EventGuardError represents an error when the guard hook rejects an event.
type EventGuardError[E, S comparable] struct {
	Event E
	State S
}

func (err EventGuardError[E, S]) Error() string {
	return fmt.Sprintf("event %v guard failed for state %v", err.Event, err.State)
}

// InvalidEventError represents an error when an event is not defined in the FSM.
type InvalidEventError[E comparable] struct {
	Event E
}

func (err InvalidEventError[E]) Error() string {
	return fmt.Sprintf("invalid event %v", err.Event)
}

// TransitionError represents an error when a transition fails for a state.
type TransitionError[S comparable] struct {
	State S
}

func (err TransitionError[S]) Error() string {
	return fmt.Sprintf("transition failed for state %v", err.State)
}

// NoTransitionDefinedError represents an error when no transition is defined for an event.
type NoTransitionDefinedError[E comparable] struct {
	Event E
}

func (err NoTransitionDefinedError[E]) Error() string {
	return fmt.Sprintf("no transition defined for event %v", err.Event)
}

// NoTransitionError represents an error when no transition exists for an event and state pair.
type NoTransitionError[E, S comparable] struct {
	Event E
	State S
}

func (err NoTransitionError[E, S]) Error() string {
	return fmt.Sprintf("no transition for event %v and state %v", err.Event, err.State)
}

// InvalidCurrentStateError represents an error when the current state is invalid.
type InvalidCurrentStateError[S comparable] struct {
	State S
}

func (err InvalidCurrentStateError[S]) Error() string {
	return fmt.Sprintf("invalid current state %v", err.State)
}

// InvalidNextStateError represents an error when the next state is invalid.
type InvalidNextStateError[S comparable] struct {
	State S
}

func (err InvalidNextStateError[S]) Error() string {
	return fmt.Sprintf("invalid next state %v", err.State)
}
