package application

import (
	"context"
	"fmt"
	"io"
	"sync"

	"github.com/oziev02/cli/internal/domain"
)

// ClientServiceImpl implements the ClientService interface
type ClientServiceImpl struct {
	serverConnector ServerConnector
	quorumService  domain.QuorumService
	grepService    domain.GrepService
}

// ServerConnector defines interface for connecting to servers
type ServerConnector interface {
	SendRequest(ctx context.Context, serverAddr string, request domain.GrepRequest) (*domain.GrepResult, error)
	GetServerAddresses() []string
}

// NewClientService creates a new client service
func NewClientService(
	serverConnector ServerConnector,
	quorumService domain.QuorumService,
	grepService domain.GrepService,
) domain.ClientService {
	return &ClientServiceImpl{
		serverConnector: serverConnector,
		quorumService:   quorumService,
		grepService:     grepService,
	}
}

// DistributeWork distributes work across multiple servers and aggregates results
func (c *ClientServiceImpl) DistributeWork(
	ctx context.Context,
	data io.Reader,
	pattern string,
	options domain.GrepOptions,
) (*domain.GrepResult, error) {
	// Read all data
	dataBytes, err := io.ReadAll(data)
	if err != nil {
		return nil, fmt.Errorf("failed to read data: %w", err)
	}

	servers := c.serverConnector.GetServerAddresses()
	if len(servers) == 0 {
		// No servers, process locally
		request := domain.GrepRequest{
			Pattern: pattern,
			Data:    dataBytes,
			Options: options,
		}
		return c.grepService.Search(ctx, request)
	}

	// Split data into chunks for each server
	chunks := splitData(dataBytes, len(servers))

	// Process chunks concurrently
	type resultWithServer struct {
		serverAddr string
		result     *domain.GrepResult
		err        error
	}

	resultChan := make(chan resultWithServer, len(servers))
	var wg sync.WaitGroup

	for i, serverAddr := range servers {
		if i >= len(chunks) {
			break
		}

		wg.Add(1)
		go func(addr string, chunk []byte) {
			defer wg.Done()

			request := domain.GrepRequest{
				Pattern: pattern,
				Data:    chunk,
				Options: options,
			}

			result, err := c.serverConnector.SendRequest(ctx, addr, request)
			resultChan <- resultWithServer{
				serverAddr: addr,
				result:     result,
				err:        err,
			}
		}(serverAddr, chunks[i])
	}

	// Close channel when all goroutines complete
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	var results []resultWithServer
	for res := range resultChan {
		results = append(results, res)
	}

	// Check quorum
	successfulCount := 0
	for _, res := range results {
		if res.err == nil && res.result != nil {
			successfulCount++
		}
	}

	if !c.quorumService.CheckQuorum(len(servers), successfulCount) {
		return nil, domain.ErrQuorumNotReached
	}

	// Aggregate successful results
	aggregated := &domain.GrepResult{
		Matches: make([]domain.Match, 0),
		Count:   0,
	}

	lineOffset := 0
	for _, res := range results {
		if res.err != nil || res.result == nil {
			continue
		}

		if options.CountOnly {
			aggregated.Count += res.result.Count
		} else {
			for _, match := range res.result.Matches {
				aggregated.Matches = append(aggregated.Matches, domain.Match{
					LineNumber: match.LineNumber + lineOffset,
					Line:       match.Line,
				})
			}
			aggregated.Count += res.result.Count
		}

		// Estimate line offset for next chunk (rough approximation)
		chunkLines := countLines(res.result.Matches)
		lineOffset += chunkLines
	}

	return aggregated, nil
}

// splitData splits data into approximately equal chunks
func splitData(data []byte, numChunks int) [][]byte {
	if numChunks <= 0 {
		return [][]byte{data}
	}

	if numChunks == 1 {
		return [][]byte{data}
	}

	chunks := make([][]byte, 0, numChunks)
	chunkSize := len(data) / numChunks

	for i := 0; i < numChunks; i++ {
		start := i * chunkSize
		end := start + chunkSize

		if i == numChunks-1 {
			end = len(data)
		} else {
			// Try to split at newline boundary
			for end < len(data) && data[end] != '\n' {
				end++
			}
			if end < len(data) {
				end++ // Include the newline
			}
		}

		if start < len(data) {
			chunks = append(chunks, data[start:end])
		}
	}

	return chunks
}

// countLines estimates the number of lines in matches
func countLines(matches []domain.Match) int {
	if len(matches) == 0 {
		return 0
	}
	maxLine := 0
	for _, m := range matches {
		if m.LineNumber > maxLine {
			maxLine = m.LineNumber
		}
	}
	return maxLine
}

