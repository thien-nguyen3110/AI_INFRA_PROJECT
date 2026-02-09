package store

import (
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

// Client wraps DynamoDB operations
type Client struct {
	ddb       *dynamodb.Client
	tableName string
}

// NewClient creates a new DynamoDB client
func NewClient(ddb *dynamodb.Client, tableName string) *Client {
	return &Client{
		ddb:       ddb,
		tableName: tableName,
	}
}

// This will be populated in Phase 2-3 with:
// - SaveAgent(ctx, agent)
// - GetAgent(ctx, id)
// - SaveRun(ctx, run)
// - GetRun(ctx, id)
// - SaveRunEvent(ctx, event)
// - GetRunEvents(ctx, runID)
// - SaveMemory(ctx, userID, key, value)
// - GetMemory(ctx, userID, key)
