package memory

import (
	"sync"
)

type Value struct {
	Type string
	Data interface{}
}

type Memory struct {
	mu sync.RWMutex
	kv map[string]Value
}

func (mem *Memory) Set(key string, value Value) {
	mem.mu.Lock()
	defer mem.mu.Unlock()
	mem.kv[key] = value
}
