package application

import (
	"bufio"
	"context"
	"strings"

	"github.com/oziev02/cli/internal/domain"
)

// GrepServiceImpl implements the GrepService interface
type GrepServiceImpl struct{}

// NewGrepService creates a new grep service
func NewGrepService() domain.GrepService {
	return &GrepServiceImpl{}
}

// Search performs a grep search on the provided data
func (g *GrepServiceImpl) Search(ctx context.Context, request domain.GrepRequest) (*domain.GrepResult, error) {
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	default:
	}

	result := &domain.GrepResult{
		Matches: make([]domain.Match, 0),
		Count:   0,
	}

	pattern := request.Pattern
	if request.Options.CaseInsensitive {
		pattern = strings.ToLower(pattern)
	}

	scanner := bufio.NewScanner(strings.NewReader(string(request.Data)))
	lineNumber := 0

	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		lineNumber++
		line := scanner.Text()
		lineToMatch := line

		if request.Options.CaseInsensitive {
			lineToMatch = strings.ToLower(line)
		}

		matched := strings.Contains(lineToMatch, pattern)

		if request.Options.InvertMatch {
			matched = !matched
		}

		if matched {
			if request.Options.CountOnly {
				result.Count++
			} else {
				result.Matches = append(result.Matches, domain.Match{
					LineNumber: lineNumber,
					Line:       line,
				})
				result.Count++
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return result, nil
}

