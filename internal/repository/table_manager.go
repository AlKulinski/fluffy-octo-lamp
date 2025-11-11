package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// TableManager handles DynamoDB table creation and deletion
type TableManager interface {
	CreateSingleTable(ctx context.Context) error
	CreateMultiTables(ctx context.Context) error
	DeleteAllTables(ctx context.Context) error
}

// tableManager implements TableManager interface
type tableManager struct {
	client              *dynamodb.Client
	singleTableName     string
	usersTableName      string
	userEventsTableName string
	userPrefsTableName  string
}

// NewTableManager creates a new TableManager instance
func NewTableManager(client *dynamodb.Client, singleTableName, usersTableName, userEventsTableName, userPrefsTableName string) TableManager {
	return &tableManager{
		client:              client,
		singleTableName:     singleTableName,
		usersTableName:      usersTableName,
		userEventsTableName: userEventsTableName,
		userPrefsTableName:  userPrefsTableName,
	}
}

// CreateSingleTable creates a single table with PK, SK, and two GSIs
func (tm *tableManager) CreateSingleTable(ctx context.Context) error {
	input := &dynamodb.CreateTableInput{
		TableName: aws.String(tm.singleTableName),
		AttributeDefinitions: []types.AttributeDefinition{
			{
				AttributeName: aws.String("PK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("SK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("UserID"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("GSI1PK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("GSI1SK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("GSI2PK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("GSI2SK"),
				AttributeType: types.ScalarAttributeTypeS,
			},
		},
		KeySchema: []types.KeySchemaElement{
			{
				AttributeName: aws.String("PK"),
				KeyType:       types.KeyTypeHash,
			},
			{
				AttributeName: aws.String("SK"),
				KeyType:       types.KeyTypeRange,
			},
		},
		GlobalSecondaryIndexes: []types.GlobalSecondaryIndex{
			{
				IndexName: aws.String("UserIDIndex"),
				KeySchema: []types.KeySchemaElement{
					{
						AttributeName: aws.String("UserID"),
						KeyType:       types.KeyTypeHash,
					},
				},
				Projection: &types.Projection{
					ProjectionType: types.ProjectionTypeAll,
				},
				ProvisionedThroughput: &types.ProvisionedThroughput{
					ReadCapacityUnits:  aws.Int64(5),
					WriteCapacityUnits: aws.Int64(5),
				},
			},
			{
				IndexName: aws.String("UserEventsIndex"),
				KeySchema: []types.KeySchemaElement{
					{
						AttributeName: aws.String("GSI1PK"),
						KeyType:       types.KeyTypeHash,
					},
					{
						AttributeName: aws.String("GSI1SK"),
						KeyType:       types.KeyTypeRange,
					},
				},
				Projection: &types.Projection{
					ProjectionType: types.ProjectionTypeAll,
				},
				ProvisionedThroughput: &types.ProvisionedThroughput{
					ReadCapacityUnits:  aws.Int64(5),
					WriteCapacityUnits: aws.Int64(5),
				},
			},
			{
				IndexName: aws.String("UserEventsByTypeIndex"),
				KeySchema: []types.KeySchemaElement{
					{
						AttributeName: aws.String("GSI2PK"),
						KeyType:       types.KeyTypeHash,
					},
					{
						AttributeName: aws.String("GSI2SK"),
						KeyType:       types.KeyTypeRange,
					},
				},
				Projection: &types.Projection{
					ProjectionType: types.ProjectionTypeAll,
				},
				ProvisionedThroughput: &types.ProvisionedThroughput{
					ReadCapacityUnits:  aws.Int64(5),
					WriteCapacityUnits: aws.Int64(5),
				},
			},
		},
		BillingMode: types.BillingModeProvisioned,
		ProvisionedThroughput: &types.ProvisionedThroughput{
			ReadCapacityUnits:  aws.Int64(5),
			WriteCapacityUnits: aws.Int64(5),
		},
	}

	_, err := tm.client.CreateTable(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to create single table: %w", err)
	}

	// Wait for table to be active
	waiter := dynamodb.NewTableExistsWaiter(tm.client)
	if err := waiter.Wait(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(tm.singleTableName),
	}, 5*time.Minute); err != nil { // 5 minutes timeout
		return fmt.Errorf("failed waiting for single table to be active: %w", err)
	}

	return nil
}

// CreateMultiTables creates separate tables for Users, UserEvents, and UserPreferences
func (tm *tableManager) CreateMultiTables(ctx context.Context) error {
	// Create Users table
	if err := tm.createUsersTable(ctx); err != nil {
		return err
	}

	// Create UserEvents table with 2 GSIs
	if err := tm.createUserEventsTable(ctx); err != nil {
		return err
	}

	// Create UserPreferences table with 1 GSI
	if err := tm.createUserPreferencesTable(ctx); err != nil {
		return err
	}

	return nil
}

// createUsersTable creates the Users table with GSI on OrganizationID
func (tm *tableManager) createUsersTable(ctx context.Context) error {
	input := &dynamodb.CreateTableInput{
		TableName: aws.String(tm.usersTableName),
		AttributeDefinitions: []types.AttributeDefinition{
			{
				AttributeName: aws.String("UserID"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("OrganizationID"),
				AttributeType: types.ScalarAttributeTypeS,
			},
		},
		KeySchema: []types.KeySchemaElement{
			{
				AttributeName: aws.String("UserID"),
				KeyType:       types.KeyTypeHash,
			},
		},
		GlobalSecondaryIndexes: []types.GlobalSecondaryIndex{
			{
				IndexName: aws.String("OrganizationIDIndex"),
				KeySchema: []types.KeySchemaElement{
					{
						AttributeName: aws.String("OrganizationID"),
						KeyType:       types.KeyTypeHash,
					},
				},
				Projection: &types.Projection{
					ProjectionType: types.ProjectionTypeAll,
				},
				ProvisionedThroughput: &types.ProvisionedThroughput{
					ReadCapacityUnits:  aws.Int64(5),
					WriteCapacityUnits: aws.Int64(5),
				},
			},
		},
		BillingMode: types.BillingModeProvisioned,
		ProvisionedThroughput: &types.ProvisionedThroughput{
			ReadCapacityUnits:  aws.Int64(5),
			WriteCapacityUnits: aws.Int64(5),
		},
	}

	_, err := tm.client.CreateTable(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to create users table: %w", err)
	}

	// Wait for table to be active
	waiter := dynamodb.NewTableExistsWaiter(tm.client)
	if err := waiter.Wait(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(tm.usersTableName),
	}, 5*time.Minute); err != nil { // 5 minutes timeout
		return fmt.Errorf("failed waiting for users table to be active: %w", err)
	}

	return nil
}

// createUserEventsTable creates the UserEvents table with 2 GSIs
func (tm *tableManager) createUserEventsTable(ctx context.Context) error {
	input := &dynamodb.CreateTableInput{
		TableName: aws.String(tm.userEventsTableName),
		AttributeDefinitions: []types.AttributeDefinition{
			{
				AttributeName: aws.String("EventID"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("UserID"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("OrganizationID"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("Timestamp"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("UserIDEventType"),
				AttributeType: types.ScalarAttributeTypeS,
			},
		},
		KeySchema: []types.KeySchemaElement{
			{
				AttributeName: aws.String("EventID"),
				KeyType:       types.KeyTypeHash,
			},
		},
		GlobalSecondaryIndexes: []types.GlobalSecondaryIndex{
			{
				IndexName: aws.String("UserIDIndex"),
				KeySchema: []types.KeySchemaElement{
					{
						AttributeName: aws.String("UserID"),
						KeyType:       types.KeyTypeHash,
					},
					{
						AttributeName: aws.String("Timestamp"),
						KeyType:       types.KeyTypeRange,
					},
				},
				Projection: &types.Projection{
					ProjectionType: types.ProjectionTypeAll,
				},
				ProvisionedThroughput: &types.ProvisionedThroughput{
					ReadCapacityUnits:  aws.Int64(5),
					WriteCapacityUnits: aws.Int64(5),
				},
			},
			{
				IndexName: aws.String("OrganizationIDIndex"),
				KeySchema: []types.KeySchemaElement{
					{
						AttributeName: aws.String("OrganizationID"),
						KeyType:       types.KeyTypeHash,
					},
					{
						AttributeName: aws.String("Timestamp"),
						KeyType:       types.KeyTypeRange,
					},
				},
				Projection: &types.Projection{
					ProjectionType: types.ProjectionTypeAll,
				},
				ProvisionedThroughput: &types.ProvisionedThroughput{
					ReadCapacityUnits:  aws.Int64(5),
					WriteCapacityUnits: aws.Int64(5),
				},
			},
			{
				IndexName: aws.String("UserIDEventTypeIndex"),
				KeySchema: []types.KeySchemaElement{
					{
						AttributeName: aws.String("UserIDEventType"),
						KeyType:       types.KeyTypeHash,
					},
					{
						AttributeName: aws.String("Timestamp"),
						KeyType:       types.KeyTypeRange,
					},
				},
				Projection: &types.Projection{
					ProjectionType: types.ProjectionTypeAll,
				},
				ProvisionedThroughput: &types.ProvisionedThroughput{
					ReadCapacityUnits:  aws.Int64(5),
					WriteCapacityUnits: aws.Int64(5),
				},
			},
		},
		BillingMode: types.BillingModeProvisioned,
		ProvisionedThroughput: &types.ProvisionedThroughput{
			ReadCapacityUnits:  aws.Int64(5),
			WriteCapacityUnits: aws.Int64(5),
		},
	}

	_, err := tm.client.CreateTable(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to create user events table: %w", err)
	}

	// Wait for table to be active
	waiter := dynamodb.NewTableExistsWaiter(tm.client)
	if err := waiter.Wait(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(tm.userEventsTableName),
	}, 5*time.Minute); err != nil { // 5 minutes timeout
		return fmt.Errorf("failed waiting for user events table to be active: %w", err)
	}

	return nil
}

// createUserPreferencesTable creates the UserPreferences table with 1 GSI
func (tm *tableManager) createUserPreferencesTable(ctx context.Context) error {
	input := &dynamodb.CreateTableInput{
		TableName: aws.String(tm.userPrefsTableName),
		AttributeDefinitions: []types.AttributeDefinition{
			{
				AttributeName: aws.String("PreferenceID"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("UserID"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("OrganizationID"),
				AttributeType: types.ScalarAttributeTypeS,
			},
			{
				AttributeName: aws.String("Category"),
				AttributeType: types.ScalarAttributeTypeS,
			},
		},
		KeySchema: []types.KeySchemaElement{
			{
				AttributeName: aws.String("PreferenceID"),
				KeyType:       types.KeyTypeHash,
			},
		},
		GlobalSecondaryIndexes: []types.GlobalSecondaryIndex{
			{
				IndexName: aws.String("UserIDIndex"),
				KeySchema: []types.KeySchemaElement{
					{
						AttributeName: aws.String("UserID"),
						KeyType:       types.KeyTypeHash,
					},
					{
						AttributeName: aws.String("Category"),
						KeyType:       types.KeyTypeRange,
					},
				},
				Projection: &types.Projection{
					ProjectionType: types.ProjectionTypeAll,
				},
				ProvisionedThroughput: &types.ProvisionedThroughput{
					ReadCapacityUnits:  aws.Int64(5),
					WriteCapacityUnits: aws.Int64(5),
				},
			},
			{
				IndexName: aws.String("OrganizationIDIndex"),
				KeySchema: []types.KeySchemaElement{
					{
						AttributeName: aws.String("OrganizationID"),
						KeyType:       types.KeyTypeHash,
					},
				},
				Projection: &types.Projection{
					ProjectionType: types.ProjectionTypeAll,
				},
				ProvisionedThroughput: &types.ProvisionedThroughput{
					ReadCapacityUnits:  aws.Int64(5),
					WriteCapacityUnits: aws.Int64(5),
				},
			},
		},
		BillingMode: types.BillingModeProvisioned,
		ProvisionedThroughput: &types.ProvisionedThroughput{
			ReadCapacityUnits:  aws.Int64(5),
			WriteCapacityUnits: aws.Int64(5),
		},
	}

	_, err := tm.client.CreateTable(ctx, input)
	if err != nil {
		return fmt.Errorf("failed to create user preferences table: %w", err)
	}

	// Wait for table to be active
	waiter := dynamodb.NewTableExistsWaiter(tm.client)
	if err := waiter.Wait(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(tm.userPrefsTableName),
	}, 5*time.Minute); err != nil { // 5 minutes timeout
		return fmt.Errorf("failed waiting for user preferences table to be active: %w", err)
	}

	return nil
}

// DeleteAllTables deletes all tables (single table and multi-tables)
func (tm *tableManager) DeleteAllTables(ctx context.Context) error {
	tables := []string{
		tm.singleTableName,
		tm.usersTableName,
		tm.userEventsTableName,
		tm.userPrefsTableName,
	}

	for _, tableName := range tables {
		if err := tm.deleteTable(ctx, tableName); err != nil {
			// Log error but continue deleting other tables
			fmt.Printf("Warning: failed to delete table %s: %v\n", tableName, err)
		}
	}

	return nil
}

// deleteTable deletes a single table
func (tm *tableManager) deleteTable(ctx context.Context, tableName string) error {
	// Check if table exists first
	_, err := tm.client.DescribeTable(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(tableName),
	})
	if err != nil {
		// Table doesn't exist, skip deletion
		return nil
	}

	// Delete the table
	_, err = tm.client.DeleteTable(ctx, &dynamodb.DeleteTableInput{
		TableName: aws.String(tableName),
	})
	if err != nil {
		return fmt.Errorf("failed to delete table %s: %w", tableName, err)
	}

	// Wait for table to be deleted
	waiter := dynamodb.NewTableNotExistsWaiter(tm.client)
	if err := waiter.Wait(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(tableName),
	}, 5*time.Minute); err != nil { // 5 minutes timeout
		return fmt.Errorf("failed waiting for table %s to be deleted: %w", tableName, err)
	}

	return nil
}
