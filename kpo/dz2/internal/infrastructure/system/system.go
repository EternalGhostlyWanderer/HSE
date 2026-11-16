// Package system — адаптеры к окружению: часы и генератор id.
package system

import (
	"fmt"
	"sync"
	"time"
)

type Clock struct{}

func (Clock) Now() time.Time { return time.Now() }

// SequentialIDGenerator создает читаемые id: S1, S2, C1, E1
type SequentialIDGenerator struct {
	mu       sync.Mutex
	counters map[string]int
}

func NewSequentialIDGenerator() *SequentialIDGenerator {
	return &SequentialIDGenerator{counters: make(map[string]int)}
}

func (g *SequentialIDGenerator) Next(prefix string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.counters[prefix]++
	return fmt.Sprintf("%s%d", prefix, g.counters[prefix])
}
