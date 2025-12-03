package serverpool

import (
	"TrafficCop/internal/backend"
	"net/url"
	"testing"
)

func TestServerPool_GetNextPeer(t *testing.T) {
	// Setup: 3 Backends, one is dead.
	u, _ := url.Parse("http://localhost:8080")
	b1 := &backend.Backend{URL: u}
	b1.SetAlive(true)

	b2 := &backend.Backend{URL: u}
	b2.SetAlive(false) // This one should be skipped

	b3 := &backend.Backend{URL: u}
	b3.SetAlive(true)

	sp := &ServerPool{
		Servers: []*backend.Backend{b1, b2, b3},
	}

	// First call -> Should get b1
	peer := sp.GetNextPeer()
	if peer != b1 {
		t.Errorf("Expected b1, got %v", peer)
	}

	// Second call -> Should skip b2 and get b3
	peer = sp.GetNextPeer()
	if peer != b3 {
		t.Errorf("Expected b3, got %v", peer)
	}

	// Third call -> Should wrap around to b1
	peer = sp.GetNextPeer()
	if peer != b1 {
		t.Errorf("Expected %v, got %v", &b1, &peer)
	}
}
