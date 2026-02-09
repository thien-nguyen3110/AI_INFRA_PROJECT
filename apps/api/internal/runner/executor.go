package runner

import "context"

// Executor orchestrates agent runs
type Executor interface {
	// ExecuteRun runs an agent with the given input
	ExecuteRun(ctx context.Context, agentID, userID, input string) (output string, err error)
}

// This will be implemented in Phase 4 with:
// - LLM provider interface
// - Tool calling orchestration
// - Error handling + retries
// - Run timeline tracking
