package fsm_test

import (
	"errors"
	"testing"

	"github.com/nkamenev/fsm"
	assertion "github.com/stretchr/testify/assert"
)

type (
	fsmHooks   = fsm.FSMHooks[string, string]
	eventHooks = fsm.EventHooks[string, string]
	stateHooks = fsm.StateHooks[string, string]
	states     = fsm.States[string, string]
	events     = fsm.Events[string, string]
)

type hookCtx struct {
	hook, hookType, event, prev, next string
	err                               error
	guardFailed                       bool
}

type hooksFlow struct {
	flow     []hookCtx
	guardErr error
}

func newHooksFlow(guardErr error) *hooksFlow {
	return &hooksFlow{
		flow:     []hookCtx{},
		guardErr: guardErr,
	}
}

func (f *hooksFlow) clear() {
	f.flow = []hookCtx{}
}

func (f *hooksFlow) guard() func(fsm.GuardContext[string, string]) {
	return func(gCtx fsm.GuardContext[string, string]) {
		hc := hookCtx{
			hook:     gCtx.Hook(),
			hookType: "EventHook",
			event:    gCtx.Event(),
			prev:     gCtx.Prev(),
		}
		if hc.event == "invalid" {
			hc.err = f.guardErr
			hc.guardFailed = true
			gCtx.Reject(f.guardErr)
		}
		f.flow = append(f.flow, hc)
	}

}

func (f *hooksFlow) onEnterState() func(fsm.OnEnterStateContext[string, string]) {
	return func(sCtx fsm.OnEnterStateContext[string, string]) {
		f.flow = append(f.flow, hookCtx{
			hook:     sCtx.Hook(),
			hookType: "StateHook",
			event:    sCtx.Event(),
			prev:     sCtx.Prev(),
			next:     sCtx.Next(),
		})
	}
}

func (f *hooksFlow) onExitState() func(fsm.OnExitStateContext[string, string]) {
	return func(sCtx fsm.OnExitStateContext[string, string]) {
		f.flow = append(f.flow, hookCtx{
			hook:     sCtx.Hook(),
			hookType: "StateHook",
			event:    sCtx.Event(),
			prev:     sCtx.Prev(),
		})
	}
}

func (f *hooksFlow) onEnterEvent() func(fsm.OnEnterEventContext[string, string]) {
	return func(eCtx fsm.OnEnterEventContext[string, string]) {
		f.flow = append(f.flow, hookCtx{
			hook:     eCtx.Hook(),
			hookType: "EventHook",
			event:    eCtx.Event(),
			prev:     eCtx.Prev(),
		})
	}
}

func (f *hooksFlow) onExitEvent() func(fsm.OnExitEventContext[string, string]) {
	return func(eCtx fsm.OnExitEventContext[string, string]) {
		f.flow = append(f.flow, hookCtx{
			hook:     eCtx.Hook(),
			hookType: "EventHook",
			event:    eCtx.Event(),
			prev:     eCtx.Prev(),
			next:     eCtx.Next(),
		})
	}
}

func (f *hooksFlow) onErrorEvent() func(fsm.OnErrorContext[string, string]) {
	return func(eCtx fsm.OnErrorContext[string, string]) {
		f.flow = append(f.flow, hookCtx{
			hook:     eCtx.Hook(),
			hookType: "EventHook",
			event:    eCtx.Event(),
			prev:     eCtx.Prev(),
			next:     eCtx.Next(),
			err:      eCtx.Error(),
		})
	}
}

func TestHooksState(t *testing.T) {
	hooksFlow := newHooksFlow(nil)
	// Затем проверяем все хуки вместе
	defaultFlow := func(fsm *fsm.FSM[string, string]) {
		err := fsm.Event("activate")
		if err != nil {
			t.Fatalf("event activate error: %v", err)
		}
		err = fsm.Event("deactivate")
		if err != nil {
			t.Fatalf("event deactivate error: %v", err)
		}
	}

	testsStateHooks := []struct {
		name       string
		stateHooks stateHooks
		hooks      []hookCtx
		flow       func(fsm *fsm.FSM[string, string])
	}{
		{
			name:       "OnEnter",
			stateHooks: stateHooks{OnEnter: hooksFlow.onEnterState()},
			hooks: []hookCtx{
				{
					hook:     "OnEnter",
					hookType: "StateHook",
					event:    "activate",
					prev:     "inactive",
					next:     "active",
				},
				{
					hook:     "OnEnter",
					hookType: "StateHook",
					event:    "deactivate",
					prev:     "active",
					next:     "inactive",
				},
			},
			flow: defaultFlow,
		},
		{
			name:       "OnExit",
			stateHooks: stateHooks{OnExit: hooksFlow.onExitState()},
			hooks: []hookCtx{
				{
					hook:     "OnExit",
					hookType: "StateHook",
					event:    "activate",
					prev:     "inactive",
				},
				{
					hook:     "OnExit",
					hookType: "StateHook",
					event:    "deactivate",
					prev:     "active",
				},
			},
			flow: defaultFlow,
		},
		{
			name:       "OnExit_and_onEnter",
			stateHooks: stateHooks{OnExit: hooksFlow.onExitState(), OnEnter: hooksFlow.onEnterState()},
			hooks: []hookCtx{
				{
					hook:     "OnExit",
					hookType: "StateHook",
					event:    "activate",
					prev:     "inactive",
				},
				{
					hook:     "OnEnter",
					hookType: "StateHook",
					event:    "activate",
					prev:     "inactive",
					next:     "active",
				},
				{
					hook:     "OnExit",
					hookType: "StateHook",
					event:    "deactivate",
					prev:     "active",
				},
				{
					hook:     "OnEnter",
					hookType: "StateHook",
					event:    "deactivate",
					prev:     "active",
					next:     "inactive",
				},
			},
			flow: defaultFlow,
		},
	}
	assert := assertion.New(t)
	for _, tc := range testsStateHooks {
		hooksFlow.clear()
		t.Run(tc.name, func(t *testing.T) {
			fsm, _ := fsm.New(
				initState,
				statesWithoutHooks,
				eventsWithoutTransitionsAndHooks,
				fsm.Transition[string](transition),
				fsm.GetStateHooks(tc.stateHooks),
			)
			tc.flow(fsm)
			assert.Equal(tc.hooks, hooksFlow.flow)
		})
	}
}

func TestHooksEvent(t *testing.T) {
	guardErr := errors.New("invalid input")
	hooksFlow := newHooksFlow(guardErr)
	defaultFlow := func(fsm *fsm.FSM[string, string]) {
		fsm.Event("activate")
		fsm.Event("deactivate")
	}
	events := fsm.Events[string, string]{
		"activate":   {From: []string{"inactive"}},
		"deactivate": {From: []string{"active"}},
		"invalid":    {From: []string{"active", "inactive"}},
	}

	testsEventHooks := []struct {
		name       string
		eventHooks eventHooks
		fsmHooks   fsm.FSMHooks[string, string]
		transition func(string) (string, error)
		hooks      []hookCtx
		flow       func(fsm *fsm.FSM[string, string])
	}{
		{
			name:       "Guard_sucess",
			eventHooks: eventHooks{Guard: hooksFlow.guard()},
			hooks: []hookCtx{
				{
					hook:     "Guard",
					hookType: "EventHook",
					event:    "activate",
					prev:     "inactive",
				},
				{
					hook:     "Guard",
					hookType: "EventHook",
					event:    "deactivate",
					prev:     "active",
				},
			},
			flow: defaultFlow,
		},
		{
			name:       "Guard_fail",
			eventHooks: eventHooks{Guard: hooksFlow.guard()},
			hooks: []hookCtx{
				{
					hook:     "Guard",
					hookType: "EventHook",
					event:    "activate",
					prev:     "inactive",
				},
				{
					hook:        "Guard",
					hookType:    "EventHook",
					event:       "invalid",
					prev:        "active",
					guardFailed: true,
					err:         guardErr,
				},
			},
			flow: func(fsm *fsm.FSM[string, string]) {
				fsm.Event("activate")
				fsm.Event("invalid")
			},
		},
		{
			name:       "OnEnter",
			eventHooks: eventHooks{OnEnter: hooksFlow.onEnterEvent()},
			hooks: []hookCtx{
				{
					hook:     "OnEnter",
					hookType: "EventHook",
					event:    "activate",
					prev:     "inactive",
				},
				{
					hook:     "OnEnter",
					hookType: "EventHook",
					event:    "deactivate",
					prev:     "active",
				},
			},
			flow: defaultFlow,
		},
		{
			name:       "OnExit",
			eventHooks: eventHooks{OnExit: hooksFlow.onExitEvent()},
			hooks: []hookCtx{
				{
					hook:     "OnExit",
					hookType: "EventHook",
					event:    "activate",
					prev:     "inactive",
					next:     "active",
				},
				{
					hook:     "OnExit",
					hookType: "EventHook",
					event:    "deactivate",
					prev:     "active",
					next:     "inactive",
				},
			},
			flow: defaultFlow,
		},
		{
			name:     "OnError_FSM",
			fsmHooks: fsmHooks{OnError: hooksFlow.onErrorEvent()},
			hooks: []hookCtx{
				{
					hook:     "OnError",
					hookType: "EventHook",
					event:    "invalid event",
					prev:     "active",
					err:      fsm.InvalidEventError[string]{"invalid event"},
				},
			},
			flow: func(fsm *fsm.FSM[string, string]) {
				fsm.Event("activate")
				fsm.Event("invalid event")
				fsm.Event("deactivate")
			},
		},
		{
			name:       "OnError_Guard_fail",
			eventHooks: eventHooks{Guard: hooksFlow.guard(), OnError: hooksFlow.onErrorEvent()},
			hooks: []hookCtx{
				{
					hook:        "Guard",
					hookType:    "EventHook",
					event:       "invalid",
					prev:        "inactive",
					err:         hooksFlow.guardErr,
					guardFailed: true,
				},
				{
					hook:     "OnError",
					hookType: "EventHook",
					event:    "invalid",
					prev:     "inactive",
					err:      guardErr,
				},
			},
			flow: func(fsm *fsm.FSM[string, string]) {
				fsm.Event("invalid")
			},
		},
		{
			name:       "OnError_no_transition",
			eventHooks: eventHooks{OnError: hooksFlow.onErrorEvent()},
			hooks: []hookCtx{
				{
					hook:     "OnError",
					hookType: "EventHook",
					event:    "deactivate",
					prev:     "inactive",
					err:      fsm.NoTransitionError[string, string]{"deactivate", "inactive"},
				},
			},
			flow: func(fsm *fsm.FSM[string, string]) {
				fsm.Event("deactivate")
			},
		},
		{
			name:       "OnError_invalid_next_state",
			eventHooks: eventHooks{OnError: hooksFlow.onErrorEvent()},
			transition: func(string) (string, error) {
				return "invalid", nil
			},
			hooks: []hookCtx{
				{
					hook:     "OnError",
					hookType: "EventHook",
					event:    "activate",
					prev:     "inactive",
					err:      fsm.InvalidNextStateError[string]{"invalid"},
				},
			},
			flow: func(fsm *fsm.FSM[string, string]) {
				fsm.Event("activate")
			},
		},
	}
	assert := assertion.New(t)
	for _, tc := range testsEventHooks {
		hooksFlow.clear()
		t.Run(tc.name, func(t *testing.T) {
			var tr func(string) (string, error)
			if tc.transition != nil {
				tr = tc.transition
			} else {
				tr = transition
			}
			fsm, _ := fsm.New(
				initState,
				statesWithoutHooks,
				events,
				fsm.Transition[string](tr),
				fsm.GetEventHooks(tc.eventHooks),
				fsm.GetFSMHooks(tc.fsmHooks),
			)
			tc.flow(fsm)
			assert.Equal(tc.hooks, hooksFlow.flow)
		})
	}
}

func TestHooksCombined(t *testing.T) {
	guardErr := errors.New("Guard failed")
	hooksFlow := newHooksFlow(guardErr)
	events := fsm.Events[string, string]{
		"activate":   {From: []string{"inactive"}},
		"deactivate": {From: []string{"active"}},
		"invalid":    {From: []string{"active", "inactive"}},
	}
	testsCombinedHooks := []struct {
		name       string
		transition func(string) (string, error)
		fsmHooks   fsmHooks
		eventHooks eventHooks
		stateHooks stateHooks
		hooks      []hookCtx
		flow       func(fsm *fsm.FSM[string, string])
	}{
		{
			name:     "successful",
			fsmHooks: fsmHooks{OnError: hooksFlow.onErrorEvent()},
			eventHooks: eventHooks{
				Guard:   hooksFlow.guard(),
				OnEnter: hooksFlow.onEnterEvent(),
				OnExit:  hooksFlow.onExitEvent(),
				OnError: hooksFlow.onErrorEvent(),
			},
			stateHooks: stateHooks{
				OnEnter: hooksFlow.onEnterState(),
				OnExit:  hooksFlow.onExitState(),
			},
			hooks: []hookCtx{
				// activate
				{
					hook:     "Guard",
					hookType: "EventHook",
					event:    "activate",
					prev:     "inactive",
				},
				{
					hook:     "OnEnter",
					hookType: "EventHook",
					event:    "activate",
					prev:     "inactive",
				},
				{
					hook:     "OnExit",
					hookType: "StateHook",
					event:    "activate",
					prev:     "inactive",
				},
				{
					hook:     "OnEnter",
					hookType: "StateHook",
					event:    "activate",
					prev:     "inactive",
					next:     "active",
				},
				{
					hook:     "OnExit",
					hookType: "EventHook",
					event:    "activate",
					prev:     "inactive",
					next:     "active",
				},
				// deacivate
				{
					hook:     "Guard",
					hookType: "EventHook",
					event:    "deactivate",
					prev:     "active",
				},
				{
					hook:     "OnEnter",
					hookType: "EventHook",
					event:    "deactivate",
					prev:     "active",
				},
				{
					hook:     "OnExit",
					hookType: "StateHook",
					event:    "deactivate",
					prev:     "active",
				},
				{
					hook:     "OnEnter",
					hookType: "StateHook",
					event:    "deactivate",
					prev:     "active",
					next:     "inactive",
				},
				{
					hook:     "OnExit",
					hookType: "EventHook",
					event:    "deactivate",
					prev:     "active",
					next:     "inactive",
				},
			},
			flow: func(fsm *fsm.FSM[string, string]) {
				fsm.Event("activate")
				fsm.Event("deactivate")
			},
		},
		{
			name:     "Guard_fail",
			fsmHooks: fsmHooks{OnError: hooksFlow.onErrorEvent()},
			eventHooks: eventHooks{
				Guard:   hooksFlow.guard(),
				OnEnter: hooksFlow.onEnterEvent(),
				OnExit:  hooksFlow.onExitEvent(),
				OnError: hooksFlow.onErrorEvent(),
			},
			stateHooks: stateHooks{
				OnEnter: hooksFlow.onEnterState(),
				OnExit:  hooksFlow.onExitState(),
			},
			hooks: []hookCtx{
				{
					hook:        "Guard",
					hookType:    "EventHook",
					event:       "invalid",
					prev:        "inactive",
					guardFailed: true,
					err:         guardErr,
				},
				{
					hook:     "OnError",
					hookType: "EventHook",
					event:    "invalid",
					prev:     "inactive",
					err:      guardErr,
				},
			},
			flow: func(fsm *fsm.FSM[string, string]) {
				fsm.Event("invalid")
			},
		},
		{
			name:     "invalid_event",
			fsmHooks: fsmHooks{OnError: hooksFlow.onErrorEvent()},
			eventHooks: eventHooks{
				Guard:   hooksFlow.guard(),
				OnEnter: hooksFlow.onEnterEvent(),
				OnExit:  hooksFlow.onExitEvent(),
				OnError: hooksFlow.onErrorEvent(),
			},
			stateHooks: stateHooks{
				OnEnter: hooksFlow.onEnterState(),
				OnExit:  hooksFlow.onExitState(),
			},
			hooks: []hookCtx{
				{
					hook:     "OnError",
					hookType: "EventHook",
					event:    "invalid event",
					prev:     "inactive",
					err:      fsm.InvalidEventError[string]{"invalid event"},
				},
			},
			flow: func(fsm *fsm.FSM[string, string]) {
				fsm.Event("invalid event")
			},
		},
		{
			name:     "no_transition",
			fsmHooks: fsmHooks{OnError: hooksFlow.onErrorEvent()},
			eventHooks: eventHooks{
				Guard:   hooksFlow.guard(),
				OnEnter: hooksFlow.onEnterEvent(),
				OnExit:  hooksFlow.onExitEvent(),
				OnError: hooksFlow.onErrorEvent(),
			},
			stateHooks: stateHooks{
				OnEnter: hooksFlow.onEnterState(),
				OnExit:  hooksFlow.onExitState(),
			},
			hooks: []hookCtx{
				{
					hook:     "OnError",
					hookType: "EventHook",
					event:    "deactivate",
					prev:     "inactive",
					err:      fsm.NoTransitionError[string, string]{"deactivate", "inactive"},
				},
			},
			flow: func(fsm *fsm.FSM[string, string]) {
				fsm.Event("deactivate")
			},
		},
		{
			name:     "invalid_next_state",
			fsmHooks: fsmHooks{OnError: hooksFlow.onErrorEvent()},
			eventHooks: eventHooks{
				Guard:   hooksFlow.guard(),
				OnEnter: hooksFlow.onEnterEvent(),
				OnExit:  hooksFlow.onExitEvent(),
				OnError: hooksFlow.onErrorEvent(),
			},
			stateHooks: stateHooks{
				OnEnter: hooksFlow.onEnterState(),
				OnExit:  hooksFlow.onExitState(),
			},
			transition: func(string) (string, error) {
				return "invalid", nil
			},
			hooks: []hookCtx{
				{
					hook:     "Guard",
					hookType: "EventHook",
					event:    "activate",
					prev:     "inactive",
				},
				{
					hook:     "OnEnter",
					hookType: "EventHook",
					event:    "activate",
					prev:     "inactive",
				},
				{
					hook:     "OnExit",
					hookType: "StateHook",
					event:    "activate",
					prev:     "inactive",
				},
				{
					hook:     "OnError",
					hookType: "EventHook",
					event:    "activate",
					prev:     "inactive",
					err:      fsm.InvalidNextStateError[string]{"invalid"},
				},
			},
			flow: func(fsm *fsm.FSM[string, string]) {
				fsm.Event("activate")
			},
		},
	}
	assert := assertion.New(t)
	for _, tc := range testsCombinedHooks {
		hooksFlow.clear()
		var tr func(string) (string, error)
		if tc.transition != nil {
			tr = tc.transition
		} else {
			tr = transition
		}
		t.Run(tc.name, func(t *testing.T) {
			fsm, _ := fsm.New(
				initState,
				statesWithoutHooks,
				events,
				fsm.Transition[string](tr),
				fsm.GetStateHooks(tc.stateHooks),
				fsm.GetEventHooks(tc.eventHooks),
				fsm.GetFSMHooks(tc.fsmHooks),
			)
			tc.flow(fsm)
			assert.Equal(tc.hooks, hooksFlow.flow)
		})
	}
}
