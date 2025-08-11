//go:build ignore

package main

import (
	"fmt"

	"github.com/nkamenev/fsm"
)

type OrderState string
type OrderEvent string

const (
	Placed    OrderState = "Placed"
	Confirmed OrderState = "Confirmed"
	Shipped   OrderState = "Shipped"
	Confirm   OrderEvent = "Confirm"
	Ship      OrderEvent = "Ship"
)

func onEnterState(stateCtx fsm.OnEnterStateContext[OrderEvent, OrderState]) {
	fmt.Printf("entered: %v\n", stateCtx.Next())
}

func main() {
	states := fsm.States[OrderEvent, OrderState]{
		Placed:    {OnEnter: onEnterState},
		Confirmed: {OnEnter: onEnterState},
		Shipped:   {OnEnter: onEnterState},
	}

	events := fsm.Events[OrderEvent, OrderState]{
		Confirm: {From: []OrderState{Placed}, To: Confirmed},
		Ship: {
			From: []OrderState{Confirmed},
			To:   Shipped,
			OnError: func(ctx fsm.OnErrorContext[OrderEvent, OrderState]) {
				fmt.Println("onError: cannot ship an unconfirmed order")
			},
		},
	}

	fsm, err := fsm.New(Placed, states, events)
	if err != nil {
		fmt.Printf("error: %v\n", err)
	}

	fmt.Printf("current: %s\n", fsm.Current())

	if err = fsm.Event(Ship); err != nil {
		fmt.Printf("error: %v\n", err)
	}

	fmt.Printf("current: %s\n", fsm.Current())

	if err = fsm.Event(Confirm); err != nil {
		fmt.Printf("error: %v\n", err)
	}

	fmt.Printf("current: %s\n", fsm.Current())

	if err = fsm.Event(Ship); err != nil {
		fmt.Printf("error: %v\n", err)
	}

	fmt.Printf("current: %s\n", fsm.Current())
}
