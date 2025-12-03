package backend

import (
	"net/url"
	"testing"
)

func TestBackend_Alive(t *testing.T) {
	u, _ := url.Parse("http://localhost:8080")
	b := &Backend{
		URL:   u,
		alive: true,
	}

	// 1. Check initial state
	if !b.IsAlive() {
		t.Error("expected backend to be alive")
	}

	// 2. Modify state
	b.SetAlive(false)

	// 3. Check modified state
	if b.IsAlive() {
		t.Error("expected backend to be dead")
	}
}
