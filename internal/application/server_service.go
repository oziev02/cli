package application

import (
	"context"

	"github.com/oziev02/cli/internal/domain"
)

// ServerServiceImpl implements the ServerService interface
type ServerServiceImpl struct {
	grepService domain.GrepService
}

// NewServerService creates a new server service
func NewServerService(grepService domain.GrepService) domain.ServerService {
	return &ServerServiceImpl{
		grepService: grepService,
	}
}

// ProcessChunk processes a chunk of data on the server
func (s *ServerServiceImpl) ProcessChunk(ctx context.Context, request domain.GrepRequest) (*domain.GrepResult, error) {
	return s.grepService.Search(ctx, request)
}

