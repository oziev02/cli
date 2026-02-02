package network

import (
	"context"
	"encoding/gob"
	"fmt"
	"net"
	"time"

	"github.com/oziev02/cli/internal/application"
	"github.com/oziev02/cli/internal/domain"
)

// NetworkClientConnector implements ServerConnector using network connections
type NetworkClientConnector struct {
	serverAddresses []string
	timeout         time.Duration
}

// NewNetworkClientConnector creates a new network client connector
func NewNetworkClientConnector(serverAddresses []string, timeout time.Duration) application.ServerConnector {
	return &NetworkClientConnector{
		serverAddresses: serverAddresses,
		timeout:         timeout,
	}
}

// GetServerAddresses returns the list of server addresses
func (n *NetworkClientConnector) GetServerAddresses() []string {
	return n.serverAddresses
}

// SendRequest sends a grep request to a server and returns the result
func (n *NetworkClientConnector) SendRequest(ctx context.Context, serverAddr string, request domain.GrepRequest) (*domain.GrepResult, error) {
	dialer := net.Dialer{
		Timeout: n.timeout,
	}

	conn, err := dialer.DialContext(ctx, "tcp", serverAddr)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrServerUnavailable, err)
	}
	defer conn.Close()

	// Set deadline for the connection
	if deadline, ok := ctx.Deadline(); ok {
		if err := conn.SetDeadline(deadline); err != nil {
			return nil, fmt.Errorf("failed to set deadline: %w", err)
		}
	}

	encoder := gob.NewEncoder(conn)
	if err := encoder.Encode(request); err != nil {
		return nil, fmt.Errorf("failed to encode request: %w", err)
	}

	var result domain.GrepResult
	decoder := gob.NewDecoder(conn)
	if err := decoder.Decode(&result); err != nil {
		return nil, fmt.Errorf("%w: %v", domain.ErrInvalidResponse, err)
	}

	if result.Error != nil {
		return nil, result.Error
	}

	return &result, nil
}

