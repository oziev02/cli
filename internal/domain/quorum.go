package domain

// QuorumCalculator implements quorum calculation logic
type QuorumCalculator struct{}

// NewQuorumCalculator creates a new quorum calculator
func NewQuorumCalculator() *QuorumCalculator {
	return &QuorumCalculator{}
}

// CheckQuorum checks if quorum is reached (N/2+1)
func (q *QuorumCalculator) CheckQuorum(totalServers, successfulServers int) bool {
	if totalServers == 0 {
		return false
	}
	required := q.GetRequiredQuorum(totalServers)
	return successfulServers >= required
}

// GetRequiredQuorum calculates the minimum number of servers needed (N/2+1)
func (q *QuorumCalculator) GetRequiredQuorum(totalServers int) int {
	if totalServers == 0 {
		return 0
	}
	return (totalServers / 2) + 1
}

