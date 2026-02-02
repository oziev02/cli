package application

import (
	"context"
	"testing"

	"github.com/oziev02/cli/internal/domain"
)

func TestGrepService_Search(t *testing.T) {
	service := NewGrepService()
	ctx := context.Background()

	tests := []struct {
		name    string
		request domain.GrepRequest
		want    int
	}{
		{
			name: "simple match",
			request: domain.GrepRequest{
				Pattern: "test",
				Data:    []byte("line1\ntest line\nline3"),
				Options: domain.GrepOptions{},
			},
			want: 1,
		},
		{
			name: "case insensitive",
			request: domain.GrepRequest{
				Pattern: "TEST",
				Data:    []byte("line1\ntest line\nline3"),
				Options: domain.GrepOptions{
					CaseInsensitive: true,
				},
			},
			want: 1,
		},
		{
			name: "invert match",
			request: domain.GrepRequest{
				Pattern: "test",
				Data:    []byte("line1\ntest line\nline3"),
				Options: domain.GrepOptions{
					InvertMatch: true,
				},
			},
			want: 2,
		},
		{
			name: "multiple matches",
			request: domain.GrepRequest{
				Pattern: "test",
				Data:    []byte("test1\ntest2\ntest3\nother"),
				Options: domain.GrepOptions{},
			},
			want: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := service.Search(ctx, tt.request)
			if err != nil {
				t.Fatalf("Search() error = %v", err)
			}
			if result.Count != tt.want {
				t.Errorf("Search() count = %v, want %v", result.Count, tt.want)
			}
		})
	}
}

