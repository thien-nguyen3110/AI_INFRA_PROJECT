package memory

// Session represents a conversation session
type Session struct {
	UserID   string
	Messages []Message
}

// Message represents a single message in the session
type Message struct {
	Role    string // "user", "assistant", "system"
	Content string
}

// Manager handles session and long-term memory
type Manager struct {
	// This will store sessions and persist to DynamoDB
}

// This will be populated in Phase 3-4 with:
// - GetSession(ctx, userID)
// - SaveSession(ctx, session)
// - AddMessage(ctx, userID, message)
// - GetMemory(ctx, userID, key)
// - SaveMemory(ctx, userID, key, value)
