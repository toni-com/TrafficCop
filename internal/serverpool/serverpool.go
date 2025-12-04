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
	visited := make(map[string]bool)

	for _, s := range sp.Servers {
		if visited[s.URL.String()] {
			continue
		}
		visited[s.URL.String()] = true

		healthStatus := s.GetHealthStatus()
		if healthStatus != s.IsAlive() {
			s.SetAlive(healthStatus)
			status := "DEAD"
			if healthStatus {
				status = "ALIVE"
			}
			log.Printf("[INFO] %s status changed: %s", s.URL, status)
		}
	}
}
