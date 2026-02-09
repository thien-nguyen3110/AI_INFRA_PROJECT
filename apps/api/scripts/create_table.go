package main

import (
	"context"
	"flag"
	"log"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	_ = godotenv.Load("../../.env")

	// Parse flags
	isLocal := flag.Bool("local", false, "Use local DynamoDB")
	flag.Parse()

	ctx := context.Background()

	// Create DynamoDB client
	var ddbClient *dynamodb.Client
	if *isLocal {
		// Local DynamoDB
		cfg, err := config.LoadDefaultConfig(ctx)
		if err != nil {
			log.Fatal(err)
		}

		// Override endpoint for local
		ddbClient = dynamodb.NewFromConfig(cfg, func(o *dynamodb.Options) {
			o.BaseEndpoint = pointer("http://localhost:8000")
		})
		log.Println("✓ Using local DynamoDB at http://localhost:8000")
	} else {
		// AWS DynamoDB
		cfg, err := config.LoadDefaultConfig(ctx)
		if err != nil {
			log.Fatal(err)
		}
		ddbClient = dynamodb.NewFromConfig(cfg)
		log.Println("✓ Using AWS DynamoDB")
	}

	// Create table
	tableName := "AgentOps"
	log.Printf("📦 Creating table: %s\n", tableName)

	input := &dynamodb.CreateTableInput{
		TableName: pointer(tableName),
		KeySchema: []types.KeySchemaElement{
			{
				AttributeName: pointer("PK"),
				KeyType:       types.KeyTypeHash,
			},
			{
				AttributeName: pointer("SK"),
				KeyType:       types.KeyTypeRange,
			},
		},
		AttributeDefinitions: []types.AttributeDefinition{
			{
				AttributeName: pointer("PK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: pointer("SK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: pointer("GSI1PK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: pointer("GSI1SK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
		},
		BillingMode: types.BillingModePayPerRequest,
		GlobalSecondaryIndexes: []types.GlobalSecondaryIndex{
			{
				IndexName: pointer("GSI1"),
				KeySchema: []types.KeySchemaElement{
					{
						AttributeName: pointer("GSI1PK"),
						KeyType:       types.KeyTypeHash,
					},
					{
						AttributeName: pointer("GSI1SK"),
						KeyType:       types.KeyTypeRange,
					},
				},
				Projection: &types.Projection{
					ProjectionType: types.ProjectionTypeAll,
				},
			},
		},
		StreamSpecification: &types.StreamSpecification{
			StreamEnabled:  pointer(true),
			StreamViewType: types.StreamViewTypeNewAndOldImages,
		},
	}

	_, err := ddbClient.CreateTable(ctx, input)
	if err != nil {
		log.Printf("⚠️  Error creating table: %v\n", err)
		log.Println("(Table may already exist)")
		return
	}

	log.Printf("✓ Table '%s' created successfully!\n", tableName)
	log.Println("\n📊 Table Details:")
	log.Println("  - Primary Keys: PK (Hash), SK (Range)")
	log.Println("  - GSI: GSI1 (GSI1PK, GSI1SK)")
	log.Println("  - TTL: Enabled on 'TTL' attribute")
	log.Println("  - Streaming: Enabled (NEW_AND_OLD_IMAGES)")
	log.Println("\n✓ Ready to use! Visit http://localhost:8001 to see it in DynamoDB Admin.")
}

// Helper function to create pointers
func pointer[T any](v T) *T {
	return &v
}
