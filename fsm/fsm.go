package fsm

import (
	"fmt"

	"github.com/aidar31/redis/storage/memory"
)

type FSM struct {
	storage *memory.Memory
}

func (f *FSM) Apply(cmd Command) interface{} {
	switch cmd.Name {
	case "SET":
		fmt.Printf("args command: %s", cmd.Args)
	}
	return nil
}
