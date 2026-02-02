package domain

import (
	"context"
	"io"
)

// GrepRequest represents a grep search request
type GrepRequest struct {
	Pattern string
	Data    []byte
	Options GrepOptions
}

// GrepOptions contains grep search options
type GrepOptions struct {
	CaseInsensitive bool
	InvertMatch     bool
	LineNumbers     bool
	CountOnly       bool
}

// GrepResult represents the result of a grep search
type GrepResult struct {
	Matches []Match
	Count   int
	Error   error
}

// Match represents a single match found by grep
type Match struct {
	LineNumber int
	Line       string
}

// GrepService defines the interface for grep operations
type GrepService interface {
	Search(ctx context.Context, request GrepRequest) (*GrepResult, error)
}

// ServerService defines the interface for server operations
type ServerService interface {
	ProcessChunk(ctx context.Context, request GrepRequest) (*GrepResult, error)
}

// ClientService defines the interface for client operations
type ClientService interface {
	DistributeWork(ctx context.Context, data io.Reader, pattern string, options GrepOptions) (*GrepResult, error)
}

// QuorumService defines the interface for quorum management
type QuorumService interface {
	CheckQuorum(totalServers, successfulServers int) bool
	GetRequiredQuorum(totalServers int) int
}

