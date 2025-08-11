//go:build ignore

package main

import (
	"fmt"

	"github.com/nkamenev/fsm"
)

type LightState string
type LightEvent string

const (
	On     LightState = "On"
	Off    LightState = "Off"
	Toggle LightEvent = "Toggle"
)

func main() {
	fsm, err := fsm.New(
		Off,
		fsm.States[LightEvent, LightState]{On: {}, Off: {}},
		fsm.Events[LightEvent, LightState]{
			Toggle: {
				From: []LightState{On, Off},
				Transition: func(curr LightState) (LightState, error) {
					if curr == On {
						return Off, nil
					}
					return On, nil
				},
			},
		},
	)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(fsm.Current())

	if err = fsm.Event(Toggle); err != nil {
		fmt.Println(err)
	}

	fmt.Println(fsm.Current())
}
