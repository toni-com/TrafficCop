package serverpool

import (
	"TrafficCop/internal/backend"
	"sync/atomic"
)

type ServerPool struct {
	Servers []*backend.Backend
	current uint64
}

func (s *ServerPool) incrementCurrent() {
	atomic.AddUint64(&s.current, 1)
}

func (s *ServerPool) getCurrent() uint64 {
	return atomic.LoadUint64(&s.current)
}

func (s *ServerPool) GetNextPeer() *backend.Backend {
	next := atomic.AddUint64(&s.current, 1)
	l := len(s.Servers)

	for i := 0; i < l; i++ {
		idx := int((next + uint64(i)) % uint64(l))

		if s.Servers[idx].IsAlive() {
			return s.Servers[idx]
		}
		next++
	}
	return nil
}
