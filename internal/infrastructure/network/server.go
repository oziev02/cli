package network

import (
	"context"
	"encoding/gob"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	"github.com/oziev02/cli/internal/domain"
)

// GrepServer handles incoming grep requests
type GrepServer struct {
	address      string
	serverService domain.ServerService
	listener     net.Listener
	wg           sync.WaitGroup
	ctx          context.Context
	cancel       context.CancelFunc
}

// NewGrepServer creates a new grep server
func NewGrepServer(address string, serverService domain.ServerService) *GrepServer {
	ctx, cancel := context.WithCancel(context.Background())
	return &GrepServer{
		address:       address,
		serverService: serverService,
		ctx:           ctx,
		cancel:        cancel,
	}
}

// Start starts the server
func (s *GrepServer) Start() error {
	listener, err := net.Listen("tcp", s.address)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", s.address, err)
	}
	s.listener = listener

	log.Printf("Server listening on %s", s.address)

	s.wg.Add(1)
	go s.acceptConnections()

	return nil
}

// acceptConnections accepts incoming connections
func (s *GrepServer) acceptConnections() {
	defer s.wg.Done()

	for {
		select {
		case <-s.ctx.Done():
			return
		default:
		}

		conn, err := s.listener.Accept()
		if err != nil {
			select {
			case <-s.ctx.Done():
				return
			default:
				log.Printf("Error accepting connection: %v", err)
				continue
			}
		}

		s.wg.Add(1)
		go s.handleConnection(conn)
	}
}

// handleConnection handles a single client connection
func (s *GrepServer) handleConnection(conn net.Conn) {
	defer s.wg.Done()
	defer conn.Close()

	// Set read/write deadlines
	conn.SetDeadline(time.Now().Add(30 * time.Second))

	decoder := gob.NewDecoder(conn)
	var request domain.GrepRequest

	if err := decoder.Decode(&request); err != nil {
		log.Printf("Error decoding request: %v", err)
		return
	}

	// Process the request
	result, err := s.serverService.ProcessChunk(s.ctx, request)
	if err != nil {
		result = &domain.GrepResult{
			Error: err,
		}
	}

	// Send response
	encoder := gob.NewEncoder(conn)
	if err := encoder.Encode(result); err != nil {
		log.Printf("Error encoding response: %v", err)
		return
	}
}

// Stop gracefully stops the server
func (s *GrepServer) Stop() error {
	s.cancel()

	if s.listener != nil {
		if err := s.listener.Close(); err != nil {
			return fmt.Errorf("error closing listener: %w", err)
		}
	}

	// Wait for all connections to finish
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()

	select {
	case <-done:
		log.Printf("Server stopped gracefully")
		return nil
	case <-time.After(10 * time.Second):
		return fmt.Errorf("timeout waiting for server to stop")
	}
}

