package backend

import (
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"sync"
	"time"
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

func (b *Backend) Serve(w http.ResponseWriter, r *http.Request) {
	b.revProxy.ServeHTTP(w, r)
}

func NewBackend(u *url.URL) *Backend {
	return &Backend{
		URL:      u,
		weight:   1,
		revProxy: httputil.NewSingleHostReverseProxy(u),
		alive:    true,
		mu:       sync.RWMutex{},
	}
}

func (b *Backend) GetHealthStatus() bool {
	dial, err := net.DialTimeout("tcp", b.URL.Host, 2*time.Second)
	if err != nil {
		return false
	}

	err = dial.Close()
	if err != nil {
		return false
	}

	return true
}
