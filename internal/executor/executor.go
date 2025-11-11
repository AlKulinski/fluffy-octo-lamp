package executor

import (
	"context"
	"fmt"
	"time"

	"dynamodb-comparison/internal/repository"
)

// QueryResult represents the results of a single query pattern
type QueryResult struct {
	QueryName       string
	SingleTableTime time.Duration
	MultiTableTime  time.Duration
	SingleTableRCU  float64
	MultiTableRCU   float64
}

// ComparisonResults holds all query comparison results
type ComparisonResults struct {
	Results []QueryResult
}

// QueryExecutor defines the interface for executing query comparisons
type QueryExecutor interface {
	ExecuteQueries(ctx context.Context, singleRepo repository.SingleTableRepo, multiRepo repository.MultiTableRepo) (*ComparisonResults, error)
}

// queryExecutor implements QueryExecutor
type queryExecutor struct {
	iterations int
}

// NewQueryExecutor creates a new query executor with specified iterations
func NewQueryExecutor(iterations int) QueryExecutor {
	return &queryExecutor{
		iterations: iterations,
	}
}

// ExecuteQueries runs all query patterns against both repositories and returns comparison results
func (e *queryExecutor) ExecuteQueries(ctx context.Context, singleRepo repository.SingleTableRepo, multiRepo repository.MultiTableRepo) (*ComparisonResults, error) {
	results := &ComparisonResults{
		Results: make([]QueryResult, 0, 2),
	}

	// Get a sample user ID for testing (matches seeder format)
	userID := "user-0001"

	// Query Pattern 1: Get user with all events and preferences
	// This is the key pattern where single-table design should excel
	result1, err := e.executeGetUserAggregate(ctx, singleRepo, multiRepo, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query pattern 1: %w", err)
	}
	results.Results = append(results.Results, result1)

	// Query Pattern 2: Get all users by organization
	// This showcases single-table design's strength with hierarchical data
	result2, err := e.executeGetUsersByOrganization(ctx, singleRepo, multiRepo, "loftyworks")
	if err != nil {
		return nil, fmt.Errorf("failed to execute query pattern 2: %w", err)
	}
	results.Results = append(results.Results, result2)

	return results, nil
}

// executeGetUserByID runs query pattern 1: Get user by ID
func (e *queryExecutor) executeGetUserByID(ctx context.Context, singleRepo repository.SingleTableRepo, multiRepo repository.MultiTableRepo, userID string) (QueryResult, error) {
	result := QueryResult{
		QueryName: "Get User by ID",
	}

	// Execute against single table design
	var singleTotalTime time.Duration
	var singleTotalRCU float64
	for i := 0; i < e.iterations; i++ {
		start := time.Now()
		_, rcu, err := singleRepo.GetUser(ctx, userID)
		elapsed := time.Since(start)

		if err != nil {
			return result, fmt.Errorf("single table GetUser failed: %w", err)
		}

		singleTotalTime += elapsed
		singleTotalRCU += rcu
	}
	result.SingleTableTime = singleTotalTime / time.Duration(e.iterations)
	result.SingleTableRCU = singleTotalRCU / float64(e.iterations)

	// Execute against multi-table design
	var multiTotalTime time.Duration
	var multiTotalRCU float64
	for i := 0; i < e.iterations; i++ {
		start := time.Now()
		_, rcu, err := multiRepo.GetUser(ctx, userID)
		elapsed := time.Since(start)

		if err != nil {
			return result, fmt.Errorf("multi table GetUser failed: %w", err)
		}

		multiTotalTime += elapsed
		multiTotalRCU += rcu
	}
	result.MultiTableTime = multiTotalTime / time.Duration(e.iterations)
	result.MultiTableRCU = multiTotalRCU / float64(e.iterations)

	return result, nil
}

// executeGetUserEvents runs query pattern 2: Get all user events
func (e *queryExecutor) executeGetUserEvents(ctx context.Context, singleRepo repository.SingleTableRepo, multiRepo repository.MultiTableRepo, userID string) (QueryResult, error) {
	result := QueryResult{
		QueryName: "Get All User Events",
	}

	// Execute against single table design
	var singleTotalTime time.Duration
	var singleTotalRCU float64
	for i := 0; i < e.iterations; i++ {
		start := time.Now()
		_, rcu, err := singleRepo.GetUserEvents(ctx, userID)
		elapsed := time.Since(start)

		if err != nil {
			return result, fmt.Errorf("single table GetUserEvents failed: %w", err)
		}

		singleTotalTime += elapsed
		singleTotalRCU += rcu
	}
	result.SingleTableTime = singleTotalTime / time.Duration(e.iterations)
	result.SingleTableRCU = singleTotalRCU / float64(e.iterations)

	// Execute against multi-table design
	var multiTotalTime time.Duration
	var multiTotalRCU float64
	for i := 0; i < e.iterations; i++ {
		start := time.Now()
		_, rcu, err := multiRepo.GetUserEvents(ctx, userID)
		elapsed := time.Since(start)

		if err != nil {
			return result, fmt.Errorf("multi table GetUserEvents failed: %w", err)
		}

		multiTotalTime += elapsed
		multiTotalRCU += rcu
	}
	result.MultiTableTime = multiTotalTime / time.Duration(e.iterations)
	result.MultiTableRCU = multiTotalRCU / float64(e.iterations)

	return result, nil
}

// executeGetUserEventsByType runs query pattern 3: Get user events filtered by type
func (e *queryExecutor) executeGetUserEventsByType(ctx context.Context, singleRepo repository.SingleTableRepo, multiRepo repository.MultiTableRepo, userID string, eventType string) (QueryResult, error) {
	result := QueryResult{
		QueryName: fmt.Sprintf("Get User Events by Type (%s)", eventType),
	}

	// Execute against single table design
	var singleTotalTime time.Duration
	var singleTotalRCU float64
	for i := 0; i < e.iterations; i++ {
		start := time.Now()
		_, rcu, err := singleRepo.GetUserEventsByType(ctx, userID, eventType)
		elapsed := time.Since(start)

		if err != nil {
			return result, fmt.Errorf("single table GetUserEventsByType failed: %w", err)
		}

		singleTotalTime += elapsed
		singleTotalRCU += rcu
	}
	result.SingleTableTime = singleTotalTime / time.Duration(e.iterations)
	result.SingleTableRCU = singleTotalRCU / float64(e.iterations)

	// Execute against multi-table design
	var multiTotalTime time.Duration
	var multiTotalRCU float64
	for i := 0; i < e.iterations; i++ {
		start := time.Now()
		_, rcu, err := multiRepo.GetUserEventsByType(ctx, userID, eventType)
		elapsed := time.Since(start)

		if err != nil {
			return result, fmt.Errorf("multi table GetUserEventsByType failed: %w", err)
		}

		multiTotalTime += elapsed
		multiTotalRCU += rcu
	}
	result.MultiTableTime = multiTotalTime / time.Duration(e.iterations)
	result.MultiTableRCU = multiTotalRCU / float64(e.iterations)

	return result, nil
}

// executeGetUserAggregate runs query pattern 4: Get user with all events and preferences
func (e *queryExecutor) executeGetUserAggregate(ctx context.Context, singleRepo repository.SingleTableRepo, multiRepo repository.MultiTableRepo, userID string) (QueryResult, error) {
	result := QueryResult{
		QueryName: "Get User with Events and Preferences",
	}

	// Execute against single table design
	var singleTotalTime time.Duration
	var singleTotalRCU float64
	for i := 0; i < e.iterations; i++ {
		start := time.Now()
		_, rcu, err := singleRepo.GetUserWithEventsAndPreferences(ctx, userID)
		elapsed := time.Since(start)

		if err != nil {
			return result, fmt.Errorf("single table GetUserWithEventsAndPreferences failed: %w", err)
		}

		singleTotalTime += elapsed
		singleTotalRCU += rcu
	}
	result.SingleTableTime = singleTotalTime / time.Duration(e.iterations)
	result.SingleTableRCU = singleTotalRCU / float64(e.iterations)

	// Execute against multi-table design
	var multiTotalTime time.Duration
	var multiTotalRCU float64
	for i := 0; i < e.iterations; i++ {
		start := time.Now()
		_, rcu, err := multiRepo.GetUserWithEventsAndPreferences(ctx, userID)
		elapsed := time.Since(start)

		if err != nil {
			return result, fmt.Errorf("multi table GetUserWithEventsAndPreferences failed: %w", err)
		}

		multiTotalTime += elapsed
		multiTotalRCU += rcu
	}
	result.MultiTableTime = multiTotalTime / time.Duration(e.iterations)
	result.MultiTableRCU = multiTotalRCU / float64(e.iterations)

	return result, nil
}

// executeGetUsersByOrganization runs query pattern: Get all users by organization
func (e *queryExecutor) executeGetUsersByOrganization(ctx context.Context, singleRepo repository.SingleTableRepo, multiRepo repository.MultiTableRepo, organizationID string) (QueryResult, error) {
	result := QueryResult{
		QueryName: fmt.Sprintf("Get All Users by Organization (%s)", organizationID),
	}

	// Execute against single table design
	var singleTotalTime time.Duration
	var singleTotalRCU float64
	for i := 0; i < e.iterations; i++ {
		start := time.Now()
		_, rcu, err := singleRepo.GetUsersByOrganization(ctx, organizationID)
		elapsed := time.Since(start)

		if err != nil {
			return result, fmt.Errorf("single table GetUsersByOrganization failed: %w", err)
		}

		singleTotalTime += elapsed
		singleTotalRCU += rcu
	}
	result.SingleTableTime = singleTotalTime / time.Duration(e.iterations)
	result.SingleTableRCU = singleTotalRCU / float64(e.iterations)

	// Execute against multi-table design
	var multiTotalTime time.Duration
	var multiTotalRCU float64
	for i := 0; i < e.iterations; i++ {
		start := time.Now()
		_, rcu, err := multiRepo.GetUsersByOrganization(ctx, organizationID)
		elapsed := time.Since(start)

		if err != nil {
			return result, fmt.Errorf("multi table GetUsersByOrganization failed: %w", err)
		}

		multiTotalTime += elapsed
		multiTotalRCU += rcu
	}
	result.MultiTableTime = multiTotalTime / time.Duration(e.iterations)
	result.MultiTableRCU = multiTotalRCU / float64(e.iterations)

	return result, nil
}
