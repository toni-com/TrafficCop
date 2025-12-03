package backend

import (
	"net/http/httputil"
	"net/url"
	"sync"
)

type Backend struct {
	URL      *url.URL
	weight   int
	revProxy *httputil.ReverseProxy
	alive    bool
	mu       sync.RWMutex
}

func (b *Backend) IsAlive() bool {
	b.mu.RLock()
	defer b.mu.RUnlock()
	return b.alive
}

func (b *Backend) SetAlive(status bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.alive = status
}
