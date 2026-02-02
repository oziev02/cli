package examples

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/oziev02/cli/internal/application"
	"github.com/oziev02/cli/internal/domain"
)

// MockServerConnector для тестирования без реальных серверов
type MockServerConnector struct {
	addresses []string
	results   map[string]*domain.GrepResult
}

func (m *MockServerConnector) GetServerAddresses() []string {
	return m.addresses
}

func (m *MockServerConnector) SendRequest(ctx context.Context, serverAddr string, request domain.GrepRequest) (*domain.GrepResult, error) {
	if result, ok := m.results[serverAddr]; ok {
		return result, nil
	}
	return &domain.GrepResult{}, nil
}

func TestDistributedGrep_Integration(t *testing.T) {
	// Подготовка данных
	testData := "line1\ntest line\nline3\ntest again\nfinal line"
	
	// Создание mock серверов
	server1 := "localhost:8080"
	server2 := "localhost:8081"
	server3 := "localhost:8082"

	// Результаты от каждого сервера
	mockConnector := &MockServerConnector{
		addresses: []string{server1, server2, server3},
		results: map[string]*domain.GrepResult{
			server1: {
				Matches: []domain.Match{
					{LineNumber: 2, Line: "test line"},
				},
				Count: 1,
			},
			server2: {
				Matches: []domain.Match{
					{LineNumber: 4, Line: "test again"},
				},
				Count: 1,
			},
			server3: {
				Matches: []domain.Match{},
				Count:   0,
			},
		},
	}

	// Создание сервисов
	grepService := application.NewGrepService()
	quorumService := domain.NewQuorumCalculator()
	clientService := application.NewClientService(mockConnector, quorumService, grepService)

	// Тест с кворумом
	ctx := context.Background()
	options := domain.GrepOptions{}

	result, err := clientService.DistributeWork(ctx, strings.NewReader(testData), "test", options)
	if err != nil {
		t.Fatalf("DistributeWork() error = %v", err)
	}

	// Проверка результата
	expectedCount := 2 // server1 + server2
	if result.Count != expectedCount {
		t.Errorf("DistributeWork() count = %v, want %v", result.Count, expectedCount)
	}
}

func TestDistributedGrep_QuorumFailure(t *testing.T) {
	// Тест с недостаточным количеством успешных ответов
	grepService := application.NewGrepService()
	quorumService := domain.NewQuorumCalculator()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Модифицируем mock чтобы один сервер возвращал ошибку
	mockConnectorWithError := &MockServerConnectorWithError{
		addresses: []string{"localhost:8080", "localhost:8081", "localhost:8082"},
		failOn:    map[string]bool{"localhost:8081": true, "localhost:8082": true},
		results: map[string]*domain.GrepResult{
			"localhost:8080": {
				Matches: []domain.Match{{LineNumber: 1, Line: "test"}},
				Count:   1,
			},
		},
	}

	clientServiceWithError := application.NewClientService(mockConnectorWithError, quorumService, grepService)

	_, err := clientServiceWithError.DistributeWork(ctx, strings.NewReader("test data"), "test", domain.GrepOptions{})
	if err == nil {
		t.Error("DistributeWork() expected error for quorum failure, got nil")
	}
}

type MockServerConnectorWithError struct {
	addresses []string
	results   map[string]*domain.GrepResult
	failOn    map[string]bool
}

func (m *MockServerConnectorWithError) GetServerAddresses() []string {
	return m.addresses
}

func (m *MockServerConnectorWithError) SendRequest(ctx context.Context, serverAddr string, request domain.GrepRequest) (*domain.GrepResult, error) {
	if m.failOn[serverAddr] {
		return nil, domain.ErrServerUnavailable
	}
	if result, ok := m.results[serverAddr]; ok {
		return result, nil
	}
	return &domain.GrepResult{}, nil
}

