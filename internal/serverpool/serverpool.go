package serverpool

import (
	"TrafficCop/internal/backend"
	"log"
	"sync/atomic"
)

type ServerPool struct {
	Servers []*backend.Backend
	current uint64
}

func (sp *ServerPool) incrementCurrent() {
	atomic.AddUint64(&sp.current, 1)
}

func (sp *ServerPool) getCurrent() uint64 {
	return atomic.LoadUint64(&sp.current)
}

func (sp *ServerPool) GetNextPeer() *backend.Backend {
	next := atomic.AddUint64(&sp.current, 1)
	l := len(sp.Servers)

	for i := 0; i < l; i++ {
		idx := int((next + uint64(i)) % uint64(l))

		if sp.Servers[idx].IsAlive() {
			return sp.Servers[idx]
		}
	}
	return nil
}

func (sp *ServerPool) HealthCheck() {
	for _, s := range sp.Servers {
		healthStatus := s.GetHealthStatus()
		if healthStatus != s.IsAlive() {
			s.SetAlive(healthStatus)
			if healthStatus == true {
				log.Printf("[INFO] %s status changed: ALIVE", s.URL)
			} else {
				log.Printf("[INFO] %s status changed: DEAD", s.URL)
			}
		}
	}
}
