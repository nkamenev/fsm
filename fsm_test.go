package fsm_test

import (
	"testing"

	"github.com/nkamenev/fsm"
	assertion "github.com/stretchr/testify/assert"
)

type testCase struct {
	name, event, before, after string
	err                        error
}

var (
	initState          = "inactive"
	emptyStates        = fsm.States[string, string]{}
	statesWithoutHooks = fsm.States[string, string]{
		"active":   {},
		"inactive": {},
	}
	emptyEvents                      = fsm.Events[string, string]{}
	eventsWithoutTransitionsAndHooks = fsm.Events[string, string]{
		"activate":   {From: []string{"inactive"}},
		"deactivate": {From: []string{"active"}},
	}
)

func transition(state string) (string, error) {
	switch state {
	case "active":
		return "inactive", nil
	case "inactive":
		return "active", nil
	default:
		return state, fsm.InvalidStateError[string]{state}
	}
}

func TestFSM(t *testing.T) {
	assert := assertion.New(t)
	f, err := fsm.New(
		"inactive",
		statesWithoutHooks,
		eventsWithoutTransitionsAndHooks,
		fsm.Transition[string](transition),
	)

	assert.NoError(err)
	testCases := []testCase{
		{"activation", "activate", "inactive", "active", nil},
		{"deactivation", "deactivate", "active", "inactive", nil},
		{"reactivation", "activate", "inactive", "active", nil},
		{"redeactivation", "deactivate", "active", "inactive", nil},
		{"invalid event", "invalid", "inactive", "inactive", fsm.InvalidEventError[string]{"invalid"}},
		{"activation after error", "activate", "inactive", "active", nil},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(tc.before, f.Current())
			err := f.Event(tc.event)
			if tc.err == nil {
				assert.NoError(err)
			} else {
				assert.Error(err)
			}
			assert.Equal(tc.after, f.Current())
		})
	}
}

func TestFSMInvalid(t *testing.T) {
	assert := assertion.New(t)

	tests := []struct {
		name   string
		init   string
		states fsm.States[string, string]
		events fsm.Events[string, string]
		err    error
	}{
		{
			"invalid_initial_state",
			"invalid",
			statesWithoutHooks,
			eventsWithoutTransitionsAndHooks,
			fsm.InvalidStateError[string]{"invalid"},
		},
		{
			"empty_states",
			"inactive",
			emptyStates,
			eventsWithoutTransitionsAndHooks,
			fsm.EmptyStatesError,
		},
		{
			"empty_events",
			"inactive",
			statesWithoutHooks,
			emptyEvents,
			fsm.EmptyEventsError,
		},
		{
			"invalid_states_in_events",
			"inactive",
			statesWithoutHooks,
			fsm.Events[string, string]{
				"deactivate": {
					From:       []string{"invalid"},
					Transition: func(string) (string, error) { return "inactive", nil },
				},
			},
			fsm.InvalidStateError[string]{"invalid"},
		},
		{
			"no_transitions",
			"inactive",
			statesWithoutHooks,
			fsm.Events[string, string]{
				"deactivate": {From: []string{"active"}},
			},
			fsm.NoTransitionDefinedError[string]{"deactivate"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fsm, err := fsm.New(tt.init, tt.states, tt.events)
			assert.Nil(fsm)
			assert.Equal(tt.err, err)
		})
	}
}

type _Event[E, S comparable] struct {
	Event E
	From  []S
}

func TestFSMEvents(t *testing.T) {
	assert := assertion.New(t)
	sm, err := fsm.New(
		"a",
		fsm.States[string, string]{
			"a": {},
			"b": {},
		},
		fsm.Events[string, string]{
			"ab": {
				From: []string{"a"},
				To:   "b",
			},
			"ba": {
				From: []string{"b"},
				To:   "a",
			},
			"aa": {
				From: []string{"a"},
				To:   "a",
			},
			"bb": {
				From: []string{"b"},
				To:   "b",
			},
			"abab": {
				From: []string{"a", "b"},
				Transition: func(state string) (string, error) {
					if state == "a" {
						return "b", nil
					} else if state == "b" {
						return "a", nil
					}
					return "invalid", nil
				},
			},
			"invalid": {
				From: []string{"a", "b"},
				Transition: func(state string) (string, error) {
					return "invalid", nil
				},
			},
		},
	)
	assert.Nil(err)

	tests := []struct {
		name, event, curr, next string
		err                     error
	}{
		{"ab", "ab", "a", "b", nil},
		{"ba", "ba", "b", "a", nil},
		{"aa", "aa", "a", "a", nil},
		{"bb", "bb", "a", "a", fsm.NoTransitionError[string, string]{"bb", "a"}},
		{"abab", "abab", "a", "b", nil},
		{"cb", "cb", "b", "b", fsm.InvalidEventError[string]{"cb"}},
		{"abab", "abab", "b", "a", nil},
		{"invalid_next_state", "invalid", "a", "a", fsm.InvalidEventError[string]{"invalid"}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(tc.curr, sm.Current())
			err := sm.Event(tc.event)
			if tc.err == nil {
				assert.NoError(err)
			} else {
				assert.Error(err)
			}
			assert.Equal(tc.next, sm.Current())
		})
	}
}

func TestFSMEventsDeferred(t *testing.T) {
	assert := assertion.New(t)
	trOrder := make([]string, 0)
	onExit := func(ctx fsm.OnExitEventContext[string, string]) {
		trOrder = append(trOrder, ctx.Event())
	}
	sm, _ := fsm.New(
		"a",
		fsm.States[string, string]{
			"a": {},
			"b": {},
		},
		fsm.Events[string, string]{
			"ab": {
				From:          []string{"a"},
				To:            "b",
				OnUnavailable: fsm.Defer,
			},
			"ba": {
				From:          []string{"b"},
				To:            "a",
				OnUnavailable: fsm.Defer,
			},
			"aa": {
				From:          []string{"a"},
				To:            "a",
				OnUnavailable: fsm.Defer,
			},
			"bb": {
				From:          []string{"b"},
				To:            "b",
				OnUnavailable: fsm.Defer,
			},
			"abab": {
				From: []string{"a", "b"},
				Transition: func(state string) (string, error) {
					if state == "a" {
						return "b", nil
					} else if state == "b" {
						return "a", nil
					}
					return "invalid", nil
				},
				OnUnavailable: fsm.Defer,
			},
		},
		fsm.OnExitEvent(onExit),
	)
	type output struct {
		err      error
		deferred []error
	}
	tests := []struct {
		name                string
		events, eventsOrder []string
		eventOutputs        []output
	}{
		{
			"simple",
			[]string{"ba", "ab"},
			[]string{"ab", "ba"},
			[]output{
				{nil, []error{}},
				{nil, []error{nil}},
			},
		},
		{
			"deferred_only",
			[]string{"ba", "bb"},
			[]string{},
			[]output{
				{nil, []error{}},
				{nil, []error{}},
			},
		},
		{
			"complex",
			[]string{"ba", "bb", "ab", "bb", "abab", "aa"},
			[]string{"ab", "ba", "abab", "bb", "bb"},
			[]output{
				{nil, []error{}},         // ba (defer)
				{nil, []error{}},         // bb (defer)
				{nil, []error{nil}},      // ab with ba
				{nil, []error{}},         // bb (defer)
				{nil, []error{nil, nil}}, // abab with bb, bb
				{nil, []error{}},         // aa (defer)
			},
		},
	}

	for _, tc := range tests {
		trOrder = []string{}
		sm.Reset()
		t.Run(tc.name, func(t *testing.T) {
			for i, event := range tc.events {
				err, deferred := sm.EventWithDeferred(event)
				if i < len(tc.eventOutputs) {
					assert.Equal(tc.eventOutputs[i].err, err)
					assert.Equal(tc.eventOutputs[i].deferred, deferred)
				}
			}
			assert.Equal(tc.eventsOrder, trOrder)
		})
	}
}

func TestFSMMethods(t *testing.T) {
	f, _ := fsm.New(
		"a",
		fsm.States[string, string]{"a": {}, "b": {}},
		fsm.Events[string, string]{"ab": {From: []string{"a"}, To: "b"}},
	)
	assert := assertion.New(t)
	assert.Equal("a", f.Start())
	assert.Equal("a", f.Current())
	assert.True(f.Is("a"))
	assert.False(f.Is("b"))
	assert.True(f.Can("ab"))
	assert.False(f.Can("ba"))
}
