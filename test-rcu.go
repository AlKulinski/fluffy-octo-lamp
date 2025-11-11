package main

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

func main() {
	ctx := context.Background()

	// Load AWS configuration
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion("us-east-1"),
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load AWS config: %v\n", err)
		os.Exit(1)
	}

	// Create DynamoDB client with LocalStack endpoint
	client := dynamodb.NewFromConfig(awsCfg, func(o *dynamodb.Options) {
		o.BaseEndpoint = aws.String("http://localhost:4566")
	})

	// Create a test table
	tableName := "test-rcu-table"
	_, err = client.CreateTable(ctx, &dynamodb.CreateTableInput{
		TableName: aws.String(tableName),
		AttributeDefinitions: []types.AttributeDefinition{
			{
				AttributeName: aws.String("id"),
				AttributeType: types.ScalarAttributeTypeS,
			},
		},
		KeySchema: []types.KeySchemaElement{
			{
				AttributeName: aws.String("id"),
				KeyType:       types.KeyTypeHash,
			},
		},
		BillingMode: types.BillingModeProvisioned,
		ProvisionedThroughput: &types.ProvisionedThroughput{
			ReadCapacityUnits:  aws.Int64(5),
			WriteCapacityUnits: aws.Int64(5),
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create table: %v\n", err)
		os.Exit(1)
	}

	// Wait for table
	waiter := dynamodb.NewTableExistsWaiter(client)
	waiter.Wait(ctx, &dynamodb.DescribeTableInput{
		TableName: aws.String(tableName),
	}, 30)

	// Put an item
	_, err = client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(tableName),
		Item: map[string]types.AttributeValue{
			"id":   &types.AttributeValueMemberS{Value: "test-1"},
			"data": &types.AttributeValueMemberS{Value: "some data here"},
		},
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to put item: %v\n", err)
		os.Exit(1)
	}

	// Get the item
	result, err := client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(tableName),
		Key: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{Value: "test-1"},
		},
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to get item: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("GetItem Result:")
	if result.ConsumedCapacity != nil {
		fmt.Printf("  Table Name: %s\n", *result.ConsumedCapacity.TableName)
		if result.ConsumedCapacity.CapacityUnits != nil {
			fmt.Printf("  Capacity Units: %f\n", *result.ConsumedCapacity.CapacityUnits)
		} else {
			fmt.Println("  Capacity Units: nil")
		}
		if result.ConsumedCapacity.ReadCapacityUnits != nil {
			fmt.Printf("  Read Capacity Units: %f\n", *result.ConsumedCapacity.ReadCapacityUnits)
		} else {
			fmt.Println("  Read Capacity Units: nil")
		}
	} else {
		fmt.Println("  ConsumedCapacity: nil")
	}

	// Clean up
	client.DeleteTable(ctx, &dynamodb.DeleteTableInput{
		TableName: aws.String(tableName),
	})

	fmt.Println("\nTest complete!")
}
