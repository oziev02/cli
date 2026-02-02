package network

import (
	"testing"
	"time"
)

func TestNetworkClientConnector_GetServerAddresses(t *testing.T) {
	addresses := []string{"localhost:8080", "localhost:8081"}
	connector := NewNetworkClientConnector(addresses, 5*time.Second)

	got := connector.GetServerAddresses()
	if len(got) != len(addresses) {
		t.Errorf("GetServerAddresses() length = %v, want %v", len(got), len(addresses))
	}

	for i, addr := range addresses {
		if got[i] != addr {
			t.Errorf("GetServerAddresses()[%d] = %v, want %v", i, got[i], addr)
		}
	}
}

