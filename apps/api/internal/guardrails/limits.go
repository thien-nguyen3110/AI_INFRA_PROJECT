package guardrails

// Limits defines execution limits for a run
type Limits struct {
	MaxToolCalls int
	MaxTokens    int
	AllowedTools []string
}

// Budget represents per-API-key usage budget
type Budget struct {
	APIKey             string
	RequestsPerMinute  int
	RequestsPerDay     int
	TokensPerDay       int
	CurrentRequestCount int
	CurrentTokenCount  int
}

// Check validates if a budget allows the request
func (b *Budget) Check(tokensEstimate int) bool {
	// This will be implemented in Phase 6
	return true
}

// This will be populated in Phase 6 with:
// - Per-agent tool call limits
// - Per-agent token limits
// - Per-API-key rate limiting
// - Per-API-key daily quotas
// - Cost tracking
