package repository

import (
	"context"
	"fmt"

	"dynamodb-comparison/internal/models"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// MultiTableRepo defines the interface for multi-table design operations
type MultiTableRepo interface {
	PutUser(ctx context.Context, user models.User) error
	PutUserEvent(ctx context.Context, event models.UserEvent) error
	PutUserPreference(ctx context.Context, pref models.UserPreference) error

	GetUser(ctx context.Context, userID string) (*models.User, float64, error)
	GetUserEvents(ctx context.Context, userID string) ([]models.UserEvent, float64, error)
	GetUserEventsByType(ctx context.Context, userID string, eventType string) ([]models.UserEvent, float64, error)
	GetUserPreferences(ctx context.Context, userID string) ([]models.UserPreference, float64, error)
	GetUserWithEventsAndPreferences(ctx context.Context, userID string) (*models.UserAggregate, float64, error)
	GetUsersByOrganization(ctx context.Context, organizationID string) ([]models.User, float64, error)
}

// multiTableRepo implements MultiTableRepo
type multiTableRepo struct {
	client              *dynamodb.Client
	usersTableName      string
	userEventsTableName string
	userPrefsTableName  string
}

// NewMultiTableRepo creates a new multi-table repository
func NewMultiTableRepo(client *dynamodb.Client, usersTableName, userEventsTableName, userPrefsTableName string) MultiTableRepo {
	return &multiTableRepo{
		client:              client,
		usersTableName:      usersTableName,
		userEventsTableName: userEventsTableName,
		userPrefsTableName:  userPrefsTableName,
	}
}

// PutUser stores a user in the Users table
func (r *multiTableRepo) PutUser(ctx context.Context, user models.User) error {
	av, err := attributevalue.MarshalMap(user)
	if err != nil {
		return fmt.Errorf("failed to marshal user: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.usersTableName),
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("failed to put user: %w", err)
	}

	return nil
}

// PutUserEvent stores a user event in the UserEvents table
func (r *multiTableRepo) PutUserEvent(ctx context.Context, event models.UserEvent) error {
	// Create a map with the event data plus the composite key for GSI2
	type userEventWithComposite struct {
		models.UserEvent
		UserIDEventType string `dynamodbav:"UserIDEventType"`
	}

	eventWithComposite := userEventWithComposite{
		UserEvent:       event,
		UserIDEventType: fmt.Sprintf("%s#%s", event.UserID, event.EventType),
	}

	av, err := attributevalue.MarshalMap(eventWithComposite)
	if err != nil {
		return fmt.Errorf("failed to marshal user event: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.userEventsTableName),
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("failed to put user event: %w", err)
	}

	return nil
}

// PutUserPreference stores a user preference in the UserPreferences table
func (r *multiTableRepo) PutUserPreference(ctx context.Context, pref models.UserPreference) error {
	av, err := attributevalue.MarshalMap(pref)
	if err != nil {
		return fmt.Errorf("failed to marshal user preference: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.userPrefsTableName),
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("failed to put user preference: %w", err)
	}

	return nil
}

// GetUser retrieves a user by ID from the Users table and returns consumed RCU
func (r *multiTableRepo) GetUser(ctx context.Context, userID string) (*models.User, float64, error) {
	result, err := r.client.GetItem(ctx, &dynamodb.GetItemInput{
		TableName: aws.String(r.usersTableName),
		Key: map[string]types.AttributeValue{
			"UserID": &types.AttributeValueMemberS{Value: userID},
		},
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get user: %w", err)
	}

	if result.Item == nil {
		return nil, 0, fmt.Errorf("user not found: %s", userID)
	}

	var user models.User
	if err := attributevalue.UnmarshalMap(result.Item, &user); err != nil {
		return nil, 0, fmt.Errorf("failed to unmarshal user: %w", err)
	}

	rcu := getConsumedRCU(result.ConsumedCapacity)
	return &user, rcu, nil
}

// GetUserEvents retrieves all events for a user using GSI1 on UserEvents table
func (r *multiTableRepo) GetUserEvents(ctx context.Context, userID string) ([]models.UserEvent, float64, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.userEventsTableName),
		IndexName:              aws.String("UserIDIndex"),
		KeyConditionExpression: aws.String("UserID = :userId"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":userId": &types.AttributeValueMemberS{Value: userID},
		},
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query user events: %w", err)
	}

	events := make([]models.UserEvent, 0, len(result.Items))
	for _, item := range result.Items {
		var event models.UserEvent
		if err := attributevalue.UnmarshalMap(item, &event); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal user event: %w", err)
		}
		events = append(events, event)
	}

	rcu := getConsumedRCU(result.ConsumedCapacity)
	return events, rcu, nil
}

// GetUserEventsByType retrieves events filtered by type using GSI2 on UserEvents table
func (r *multiTableRepo) GetUserEventsByType(ctx context.Context, userID string, eventType string) ([]models.UserEvent, float64, error) {
	// Create composite key for UserIDEventType
	userIDEventType := fmt.Sprintf("%s#%s", userID, eventType)

	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.userEventsTableName),
		IndexName:              aws.String("UserIDEventTypeIndex"),
		KeyConditionExpression: aws.String("UserIDEventType = :userIDEventType"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":userIDEventType": &types.AttributeValueMemberS{Value: userIDEventType},
		},
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query user events by type: %w", err)
	}

	events := make([]models.UserEvent, 0, len(result.Items))
	for _, item := range result.Items {
		var event models.UserEvent
		if err := attributevalue.UnmarshalMap(item, &event); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal user event: %w", err)
		}
		events = append(events, event)
	}

	rcu := getConsumedRCU(result.ConsumedCapacity)
	return events, rcu, nil
}

// GetUserPreferences retrieves all preferences for a user using GSI on UserPreferences table
func (r *multiTableRepo) GetUserPreferences(ctx context.Context, userID string) ([]models.UserPreference, float64, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.userPrefsTableName),
		IndexName:              aws.String("UserIDIndex"),
		KeyConditionExpression: aws.String("UserID = :userId"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":userId": &types.AttributeValueMemberS{Value: userID},
		},
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query user preferences: %w", err)
	}

	prefs := make([]models.UserPreference, 0, len(result.Items))
	for _, item := range result.Items {
		var pref models.UserPreference
		if err := attributevalue.UnmarshalMap(item, &pref); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal user preference: %w", err)
		}
		prefs = append(prefs, pref)
	}

	rcu := getConsumedRCU(result.ConsumedCapacity)
	return prefs, rcu, nil
}

// GetUserWithEventsAndPreferences performs 3 separate queries and joins results in code
func (r *multiTableRepo) GetUserWithEventsAndPreferences(ctx context.Context, userID string) (*models.UserAggregate, float64, error) {
	var totalRCU float64

	// Query 1: Get user
	user, rcu1, err := r.GetUser(ctx, userID)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get user: %w", err)
	}
	totalRCU += rcu1

	// Query 2: Get user events
	events, rcu2, err := r.GetUserEvents(ctx, userID)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get user events: %w", err)
	}
	totalRCU += rcu2

	// Query 3: Get user preferences
	prefs, rcu3, err := r.GetUserPreferences(ctx, userID)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get user preferences: %w", err)
	}
	totalRCU += rcu3

	// Join results in application code
	aggregate := &models.UserAggregate{
		User:        *user,
		Events:      events,
		Preferences: prefs,
	}

	return aggregate, totalRCU, nil
}

// GetUsersByOrganization retrieves all users, events, and preferences for an organization
// In multi-table design, this requires:
// 1. Query users table GSI for organization
// 2. For each user, query events table
// 3. For each user, query preferences table
func (r *multiTableRepo) GetUsersByOrganization(ctx context.Context, organizationID string) ([]models.User, float64, error) {
	var totalRCU float64

	// Step 1: Query users table GSI to get all users in the organization
	usersResult, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.usersTableName),
		IndexName:              aws.String("OrganizationIDIndex"),
		KeyConditionExpression: aws.String("OrganizationID = :orgId"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":orgId": &types.AttributeValueMemberS{Value: organizationID},
		},
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query users by organization: %w", err)
	}
	totalRCU += getConsumedRCU(usersResult.ConsumedCapacity)

	users := make([]models.User, 0, len(usersResult.Items))
	for _, item := range usersResult.Items {
		var user models.User
		if err := attributevalue.UnmarshalMap(item, &user); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal user: %w", err)
		}
		users = append(users, user)
	}

	// Step 2: Query all events for the organization (using OrganizationID GSI)
	eventsResult, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.userEventsTableName),
		IndexName:              aws.String("OrganizationIDIndex"),
		KeyConditionExpression: aws.String("OrganizationID = :orgId"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":orgId": &types.AttributeValueMemberS{Value: organizationID},
		},
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query events for organization: %w", err)
	}
	totalRCU += getConsumedRCU(eventsResult.ConsumedCapacity)

	// Step 3: Query all preferences for the organization (using OrganizationID GSI)
	prefsResult, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.userPrefsTableName),
		IndexName:              aws.String("OrganizationIDIndex"),
		KeyConditionExpression: aws.String("OrganizationID = :orgId"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":orgId": &types.AttributeValueMemberS{Value: organizationID},
		},
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query preferences for organization: %w", err)
	}
	totalRCU += getConsumedRCU(prefsResult.ConsumedCapacity)

	return users, totalRCU, nil
}

// BatchPutUsers writes multiple users in a single batch request
func (r *multiTableRepo) BatchPutUsers(ctx context.Context, users []models.User) error {
	if len(users) == 0 {
		return nil
	}

	writeRequests := make([]types.WriteRequest, 0, len(users))
	for _, user := range users {
		av, err := attributevalue.MarshalMap(user)
		if err != nil {
			return fmt.Errorf("failed to marshal user %s: %w", user.UserID, err)
		}

		writeRequests = append(writeRequests, types.WriteRequest{
			PutRequest: &types.PutRequest{Item: av},
		})
	}

	_, err := r.client.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{
		RequestItems: map[string][]types.WriteRequest{
			r.usersTableName: writeRequests,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to batch write users: %w", err)
	}

	return nil
}

// BatchPutUserEvents writes multiple events in a single batch request
func (r *multiTableRepo) BatchPutUserEvents(ctx context.Context, events []models.UserEvent) error {
	if len(events) == 0 {
		return nil
	}

	writeRequests := make([]types.WriteRequest, 0, len(events))
	for _, event := range events {
		type userEventWithComposite struct {
			models.UserEvent
			UserIDEventType string `dynamodbav:"UserIDEventType"`
		}

		eventWithComposite := userEventWithComposite{
			UserEvent:       event,
			UserIDEventType: fmt.Sprintf("%s#%s", event.UserID, event.EventType),
		}

		av, err := attributevalue.MarshalMap(eventWithComposite)
		if err != nil {
			return fmt.Errorf("failed to marshal event %s: %w", event.EventID, err)
		}

		writeRequests = append(writeRequests, types.WriteRequest{
			PutRequest: &types.PutRequest{Item: av},
		})
	}

	_, err := r.client.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{
		RequestItems: map[string][]types.WriteRequest{
			r.userEventsTableName: writeRequests,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to batch write events: %w", err)
	}

	return nil
}

// BatchPutUserPreferences writes multiple preferences in a single batch request
func (r *multiTableRepo) BatchPutUserPreferences(ctx context.Context, prefs []models.UserPreference) error {
	if len(prefs) == 0 {
		return nil
	}

	writeRequests := make([]types.WriteRequest, 0, len(prefs))
	for _, pref := range prefs {
		av, err := attributevalue.MarshalMap(pref)
		if err != nil {
			return fmt.Errorf("failed to marshal preference %s: %w", pref.PreferenceID, err)
		}

		writeRequests = append(writeRequests, types.WriteRequest{
			PutRequest: &types.PutRequest{Item: av},
		})
	}

	_, err := r.client.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{
		RequestItems: map[string][]types.WriteRequest{
			r.userPrefsTableName: writeRequests,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to batch write preferences: %w", err)
	}

	return nil
}

// BatchPutUserEventsWithOrg - multi-table doesn't need org map, just calls regular batch
func (r *multiTableRepo) BatchPutUserEventsWithOrg(ctx context.Context, events []models.UserEvent, userOrgMap map[string]string) error {
	return r.BatchPutUserEvents(ctx, events)
}

// BatchPutUserPreferencesWithOrg - multi-table doesn't need org map, just calls regular batch
func (r *multiTableRepo) BatchPutUserPreferencesWithOrg(ctx context.Context, prefs []models.UserPreference, userOrgMap map[string]string) error {
	return r.BatchPutUserPreferences(ctx, prefs)
}
