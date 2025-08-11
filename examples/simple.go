//go:build ignore

package main

import (
	"fmt"

	"github.com/nkamenev/fsm"
)

func main() {
	fsm, err := fsm.New(
		"inactive",
		fsm.States[string, string]{
			"inactive": {},
			"active":   {},
		},
		fsm.Events[string, string]{
			"activate":   {From: []string{"inactive"}, To: "active"},
			"deactivate": {From: []string{"active"}, To: "inactive"},
		},
	)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(fsm.Current())

	if err = fsm.Event("activate"); err != nil {
		fmt.Println(err)
	}

	fmt.Println(fsm.Current())
}
