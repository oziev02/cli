package domain

import "testing"

func TestQuorumCalculator_CheckQuorum(t *testing.T) {
	calc := NewQuorumCalculator()

	tests := []struct {
		name            string
		totalServers    int
		successfulServers int
		want            bool
	}{
		{
			name:            "quorum reached with 3 servers, 2 successful",
			totalServers:    3,
			successfulServers: 2,
			want:            true,
		},
		{
			name:            "quorum not reached with 3 servers, 1 successful",
			totalServers:    3,
			successfulServers: 1,
			want:            false,
		},
		{
			name:            "quorum reached with 5 servers, 3 successful",
			totalServers:    5,
			successfulServers: 3,
			want:            true,
		},
		{
			name:            "quorum not reached with 5 servers, 2 successful",
			totalServers:    5,
			successfulServers: 2,
			want:            false,
		},
		{
			name:            "single server",
			totalServers:    1,
			successfulServers: 1,
			want:            true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calc.CheckQuorum(tt.totalServers, tt.successfulServers)
			if got != tt.want {
				t.Errorf("CheckQuorum() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestQuorumCalculator_GetRequiredQuorum(t *testing.T) {
	calc := NewQuorumCalculator()

	tests := []struct {
		name         string
		totalServers int
		want         int
	}{
		{
			name:         "3 servers",
			totalServers: 3,
			want:         2,
		},
		{
			name:         "5 servers",
			totalServers: 5,
			want:         3,
		},
		{
			name:         "1 server",
			totalServers: 1,
			want:         1,
		},
		{
			name:         "4 servers",
			totalServers: 4,
			want:         3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := calc.GetRequiredQuorum(tt.totalServers)
			if got != tt.want {
				t.Errorf("GetRequiredQuorum() = %v, want %v", got, tt.want)
			}
		})
	}
}

