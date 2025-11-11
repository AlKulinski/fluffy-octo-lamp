package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"dynamodb-comparison/internal/config"
	"dynamodb-comparison/internal/executor"
	"dynamodb-comparison/internal/reporter"
	"dynamodb-comparison/internal/repository"
	"dynamodb-comparison/internal/seeder"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Configuration error: %v\n", err)
		os.Exit(1)
	}

	// Print configuration for verification
	fmt.Println("DynamoDB Comparison Tool")
	fmt.Println("========================")
	fmt.Printf("Mode: %s\n", getMode(cfg.UseLocalDynamoDB))
	fmt.Printf("Region: %s\n", cfg.AWSRegion)
	if cfg.UseLocalDynamoDB {
		fmt.Printf("Endpoint: %s\n", cfg.LocalEndpoint)
	}
	fmt.Printf("Single Table: %s\n", cfg.SingleTableName)
	fmt.Printf("Multi-Tables: %s, %s, %s\n", cfg.UsersTableName, cfg.UserEventsTableName, cfg.UserPrefsTableName)
	fmt.Printf("Skip Cleanup: %v\n", cfg.SkipCleanup)
	fmt.Println()

	// Create context
	ctx := context.Background()

	// Initialize AWS SDK client
	fmt.Println("Initializing AWS SDK client...")
	client, err := initializeDynamoDBClient(ctx, cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to initialize DynamoDB client: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✓ AWS SDK client initialized")
	fmt.Println()

	// Create table manager
	tableManager := repository.NewTableManager(
		client,
		cfg.SingleTableName,
		cfg.UsersTableName,
		cfg.UserEventsTableName,
		cfg.UserPrefsTableName,
	)

	// Set up tables
	fmt.Println("Creating DynamoDB tables...")
	if err := setupTables(ctx, tableManager); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to set up tables: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✓ All tables created successfully")
	fmt.Println()

	// Create repositories
	singleTableRepo := repository.NewSingleTableRepo(client, cfg.SingleTableName)
	multiTableRepo := repository.NewMultiTableRepo(
		client,
		cfg.UsersTableName,
		cfg.UserEventsTableName,
		cfg.UserPrefsTableName,
	)

	// Seed data
	fmt.Println("Seeding data into tables...")
	if err := seedData(ctx, singleTableRepo, multiTableRepo); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to seed data: %v\n", err)
		cleanup(ctx, tableManager, cfg.SkipCleanup)
		os.Exit(1)
	}
	fmt.Println("✓ Data seeded successfully")
	fmt.Println()

	// Execute query comparisons
	fmt.Println("Executing query comparisons (10 iterations per query)...")
	fmt.Println("This may take a moment...")
	results, err := executeQueries(ctx, singleTableRepo, multiTableRepo)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to execute queries: %v\n", err)
		cleanup(ctx, tableManager, cfg.SkipCleanup)
		os.Exit(1)
	}
	fmt.Println("✓ Query comparisons completed")

	// Display results
	rep := reporter.NewReporter()
	rep.PrintResults(results)

	// Clean up tables
	cleanup(ctx, tableManager, cfg.SkipCleanup)

	fmt.Println("Comparison complete!")
}

// initializeDynamoDBClient creates and configures the DynamoDB client
func initializeDynamoDBClient(ctx context.Context, cfg *config.Config) (*dynamodb.Client, error) {
	// Load AWS configuration
	awsCfg, err := awsconfig.LoadDefaultConfig(ctx,
		awsconfig.WithRegion(cfg.AWSRegion),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	// Create DynamoDB client with optional custom endpoint for local development
	var client *dynamodb.Client
	if cfg.UseLocalDynamoDB {
		client = dynamodb.NewFromConfig(awsCfg, func(o *dynamodb.Options) {
			o.BaseEndpoint = aws.String(cfg.LocalEndpoint)
		})
	} else {
		client = dynamodb.NewFromConfig(awsCfg)
	}

	return client, nil
}

// setupTables creates all required DynamoDB tables
func setupTables(ctx context.Context, tableManager repository.TableManager) error {
	// Create single table
	fmt.Println("  Creating single table design...")
	if err := tableManager.CreateSingleTable(ctx); err != nil {
		return fmt.Errorf("failed to create single table: %w", err)
	}
	fmt.Println("  ✓ Single table created")

	// Create multi-tables
	fmt.Println("  Creating multi-table design...")
	if err := tableManager.CreateMultiTables(ctx); err != nil {
		return fmt.Errorf("failed to create multi-tables: %w", err)
	}
	fmt.Println("  ✓ Multi-tables created")

	return nil
}

// seedData populates both table designs with test data
func seedData(ctx context.Context, singleRepo repository.SingleTableRepo, multiRepo repository.MultiTableRepo) error {
	// Use a consistent seed for reproducible data
	seed := time.Now().Unix()
	dataSeeder := seeder.NewDataSeeder(seed)

	// Seed single table
	fmt.Println("  Seeding single table design...")
	if err := dataSeeder.SeedSingleTable(ctx, singleRepo); err != nil {
		return fmt.Errorf("failed to seed single table: %w", err)
	}
	fmt.Println("  ✓ Single table seeded (1000 users in 20 orgs, 100 events per user, 50 preferences per user)")

	// Seed multi-tables
	fmt.Println("  Seeding multi-table design...")
	if err := dataSeeder.SeedMultiTables(ctx, multiRepo); err != nil {
		return fmt.Errorf("failed to seed multi-tables: %w", err)
	}
	fmt.Println("  ✓ Multi-tables seeded (1000 users in 20 orgs, 100 events per user, 50 preferences per user)")

	return nil
}

// executeQueries runs all query patterns and returns comparison results
func executeQueries(ctx context.Context, singleRepo repository.SingleTableRepo, multiRepo repository.MultiTableRepo) (*executor.ComparisonResults, error) {
	// Create query executor with 10 iterations per query
	queryExecutor := executor.NewQueryExecutor(10)

	// Execute all query patterns
	results, err := queryExecutor.ExecuteQueries(ctx, singleRepo, multiRepo)
	if err != nil {
		return nil, fmt.Errorf("failed to execute queries: %w", err)
	}

	return results, nil
}

// cleanup removes all created tables unless skip flag is set
func cleanup(ctx context.Context, tableManager repository.TableManager, skipCleanup bool) {
	if skipCleanup {
		fmt.Println("\nSkipping table cleanup (SKIP_CLEANUP=true)")
		fmt.Println("Tables remain available for inspection")
		return
	}

	fmt.Println("\nCleaning up tables...")
	if err := tableManager.DeleteAllTables(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to clean up tables: %v\n", err)
		fmt.Println("You may need to manually delete the tables")
	} else {
		fmt.Println("✓ All tables deleted successfully")
	}
}

// getMode returns a human-readable string for the DynamoDB mode
func getMode(useLocal bool) string {
	if useLocal {
		return "DynamoDB Local"
	}
	return "AWS DynamoDB"
}
