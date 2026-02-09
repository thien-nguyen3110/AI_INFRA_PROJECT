package agent

// Agent represents an AI agent configuration
type Agent struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	SystemPrompt string   `json:"system_prompt"`
	AllowedTools []string `json:"allowed_tools"`
	MaxToolCalls int      `json:"max_tool_calls"`
	MaxTokens    int      `json:"max_tokens"`
	CreatedAt    int64    `json:"created_at"`
	UpdatedAt    int64    `json:"updated_at"`
}

// Run represents a single agent run execution
type Run struct {
	ID        string `json:"id"`
	AgentID   string `json:"agent_id"`
	UserID    string `json:"user_id"`
	Input     string `json:"input"`
	Status    string `json:"status"` // pending, running, completed, failed
	Output    string `json:"output"`
	TokensUsed int    `json:"tokens_used"`
	ToolCalls int    `json:"tool_calls"`
	Latency   int64  `json:"latency_ms"`
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
}

// RunEvent represents a single event in a run timeline
type RunEvent struct {
	ID        string                 `json:"id"`
	RunID     string                 `json:"run_id"`
	Type      string                 `json:"type"` // model_call, tool_call, tool_result, error
	Timestamp int64                  `json:"timestamp"`
	Data      map[string]interface{} `json:"data"`
	LatencyMs int64                  `json:"latency_ms"`
}
