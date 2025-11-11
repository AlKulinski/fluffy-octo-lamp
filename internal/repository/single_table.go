package repository

import (
	"context"
	"fmt"
	"time"

	"dynamodb-comparison/internal/models"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// BatchWriteRepo defines the interface for batch write operations
type BatchWriteRepo interface {
	BatchPutUsers(ctx context.Context, users []models.User) error
	BatchPutUserEvents(ctx context.Context, events []models.UserEvent) error
	BatchPutUserPreferences(ctx context.Context, prefs []models.UserPreference) error
	BatchPutUserEventsWithOrg(ctx context.Context, events []models.UserEvent, userOrgMap map[string]string) error
	BatchPutUserPreferencesWithOrg(ctx context.Context, prefs []models.UserPreference, userOrgMap map[string]string) error
}

// SingleTableRepo defines the interface for single table design operations
type SingleTableRepo interface {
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

// singleTableRepo implements SingleTableRepo
type singleTableRepo struct {
	client    *dynamodb.Client
	tableName string
}

// NewSingleTableRepo creates a new single table repository
func NewSingleTableRepo(client *dynamodb.Client, tableName string) SingleTableRepo {
	return &singleTableRepo{
		client:    client,
		tableName: tableName,
	}
}

// singleTableItem represents an item in the single table with PK/SK
type singleTableItem struct {
	PK         string `dynamodbav:"PK"`
	SK         string `dynamodbav:"SK"`
	EntityType string `dynamodbav:"EntityType"`
	GSI1PK     string `dynamodbav:"GSI1PK,omitempty"`
	GSI1SK     string `dynamodbav:"GSI1SK,omitempty"`
	GSI2PK     string `dynamodbav:"GSI2PK,omitempty"`
	GSI2SK     string `dynamodbav:"GSI2SK,omitempty"`

	// User fields
	UserID         string `dynamodbav:"UserID,omitempty"`
	OrganizationID string `dynamodbav:"OrganizationID,omitempty"`
	Name           string `dynamodbav:"Name,omitempty"`
	Email          string `dynamodbav:"Email,omitempty"`
	Status         string `dynamodbav:"Status,omitempty"`
	CreatedAt      string `dynamodbav:"CreatedAt,omitempty"`

	// UserEvent fields
	EventID   string            `dynamodbav:"EventID,omitempty"`
	EventType string            `dynamodbav:"EventType,omitempty"`
	Metadata  map[string]string `dynamodbav:"Metadata,omitempty"`
	Timestamp string            `dynamodbav:"Timestamp,omitempty"`

	// UserPreference fields
	PreferenceID string `dynamodbav:"PreferenceID,omitempty"`
	Category     string `dynamodbav:"Category,omitempty"`
	Key          string `dynamodbav:"Key,omitempty"`
	Value        string `dynamodbav:"Value,omitempty"`
	UpdatedAt    string `dynamodbav:"UpdatedAt,omitempty"`
}

// PutUser stores a user in the single table
func (r *singleTableRepo) PutUser(ctx context.Context, user models.User) error {
	item := singleTableItem{
		PK:             fmt.Sprintf("ORG#%s", user.OrganizationID),
		SK:             fmt.Sprintf("USER#%s", user.UserID),
		EntityType:     "USER",
		UserID:         user.UserID,
		OrganizationID: user.OrganizationID,
		Name:           user.Name,
		Email:          user.Email,
		Status:         user.Status,
		CreatedAt:      user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("failed to marshal user: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("failed to put user: %w", err)
	}

	return nil
}

// PutUserEvent stores a user event in the single table
func (r *singleTableRepo) PutUserEvent(ctx context.Context, event models.UserEvent) error {
	// First, we need to get the user's organization
	// In a real app, you'd pass this in or cache it
	user, _, err := r.GetUser(ctx, event.UserID)
	if err != nil {
		return fmt.Errorf("failed to get user organization: %w", err)
	}

	timestamp := event.Timestamp.Format("2006-01-02T15:04:05Z07:00")

	item := singleTableItem{
		PK:         fmt.Sprintf("ORG#%s", user.OrganizationID),
		SK:         fmt.Sprintf("USER#%s#EVENT#%s", event.UserID, timestamp),
		EntityType: "EVENT",
		GSI1PK:     fmt.Sprintf("USER#%s", event.UserID),
		GSI1SK:     fmt.Sprintf("EVENT#%s", timestamp),
		GSI2PK:     fmt.Sprintf("USER#%s#TYPE#%s", event.UserID, event.EventType),
		GSI2SK:     fmt.Sprintf("EVENT#%s", timestamp),
		EventID:    event.EventID,
		UserID:     event.UserID,
		EventType:  event.EventType,
		Metadata:   event.Metadata,
		Timestamp:  timestamp,
	}

	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("failed to marshal user event: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("failed to put user event: %w", err)
	}

	return nil
}

// PutUserPreference stores a user preference in the single table
func (r *singleTableRepo) PutUserPreference(ctx context.Context, pref models.UserPreference) error {
	// First, we need to get the user's organization
	// In a real app, you'd pass this in or cache it
	user, _, err := r.GetUser(ctx, pref.UserID)
	if err != nil {
		return fmt.Errorf("failed to get user organization: %w", err)
	}

	item := singleTableItem{
		PK:           fmt.Sprintf("ORG#%s", user.OrganizationID),
		SK:           fmt.Sprintf("USER#%s#PREF#%s", pref.UserID, pref.PreferenceID),
		EntityType:   "PREF",
		PreferenceID: pref.PreferenceID,
		UserID:       pref.UserID,
		Category:     pref.Category,
		Key:          pref.Key,
		Value:        pref.Value,
		UpdatedAt:    pref.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	av, err := attributevalue.MarshalMap(item)
	if err != nil {
		return fmt.Errorf("failed to marshal user preference: %w", err)
	}

	_, err = r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String(r.tableName),
		Item:      av,
	})
	if err != nil {
		return fmt.Errorf("failed to put user preference: %w", err)
	}

	return nil
}

// GetUser retrieves a user by ID using GSI on UserID
func (r *singleTableRepo) GetUser(ctx context.Context, userID string) (*models.User, float64, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("UserIDIndex"),
		KeyConditionExpression: aws.String("UserID = :uid"),
		FilterExpression:       aws.String("EntityType = :etype"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":uid":   &types.AttributeValueMemberS{Value: userID},
			":etype": &types.AttributeValueMemberS{Value: "USER"},
		},
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get user: %w", err)
	}

	if len(result.Items) == 0 {
		return nil, 0, fmt.Errorf("user not found: %s", userID)
	}

	var item singleTableItem
	if err := attributevalue.UnmarshalMap(result.Items[0], &item); err != nil {
		return nil, 0, fmt.Errorf("failed to unmarshal user: %w", err)
	}

	user, err := itemToUser(item)
	if err != nil {
		return nil, 0, err
	}

	rcu := getConsumedRCU(result.ConsumedCapacity)
	return user, rcu, nil
}

// GetUsersByOrganization retrieves all users, events, and preferences for an organization
// This is the power of single-table design - one query gets everything!
func (r *singleTableRepo) GetUsersByOrganization(ctx context.Context, organizationID string) ([]models.User, float64, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: fmt.Sprintf("ORG#%s", organizationID)},
		},
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query organization data: %w", err)
	}

	// Parse all items and extract just the users
	// (In a real app, you'd return all the data - users, events, preferences)
	users := make([]models.User, 0)
	for _, item := range result.Items {
		var stItem singleTableItem
		if err := attributevalue.UnmarshalMap(item, &stItem); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal item: %w", err)
		}

		// Only extract users for the return value
		if stItem.EntityType == "USER" {
			user, err := itemToUser(stItem)
			if err != nil {
				return nil, 0, err
			}
			users = append(users, *user)
		}
		// Note: We're fetching events and preferences too, but not returning them
		// This simulates a real scenario where you'd return all organization data
	}

	rcu := getConsumedRCU(result.ConsumedCapacity)
	return users, rcu, nil
}

// GetUserEvents retrieves all events for a user and returns consumed RCU
func (r *singleTableRepo) GetUserEvents(ctx context.Context, userID string) ([]models.UserEvent, float64, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :sk)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userID)},
			":sk": &types.AttributeValueMemberS{Value: "EVENT#"},
		},
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query user events: %w", err)
	}

	events := make([]models.UserEvent, 0, len(result.Items))
	for _, item := range result.Items {
		var stItem singleTableItem
		if err := attributevalue.UnmarshalMap(item, &stItem); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal user event: %w", err)
		}

		event, err := itemToUserEvent(stItem)
		if err != nil {
			return nil, 0, err
		}
		events = append(events, *event)
	}

	rcu := getConsumedRCU(result.ConsumedCapacity)
	return events, rcu, nil
}

// GetUserEventsByType retrieves events filtered by type using GSI2
func (r *singleTableRepo) GetUserEventsByType(ctx context.Context, userID string, eventType string) ([]models.UserEvent, float64, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("UserEventsByTypeIndex"),
		KeyConditionExpression: aws.String("GSI2PK = :pk"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s#TYPE#%s", userID, eventType)},
		},
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query user events by type: %w", err)
	}

	events := make([]models.UserEvent, 0, len(result.Items))
	for _, item := range result.Items {
		var stItem singleTableItem
		if err := attributevalue.UnmarshalMap(item, &stItem); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal user event: %w", err)
		}

		event, err := itemToUserEvent(stItem)
		if err != nil {
			return nil, 0, err
		}
		events = append(events, *event)
	}

	rcu := getConsumedRCU(result.ConsumedCapacity)
	return events, rcu, nil
}

// GetUserPreferences retrieves all preferences for a user and returns consumed RCU
func (r *singleTableRepo) GetUserPreferences(ctx context.Context, userID string) ([]models.UserPreference, float64, error) {
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		KeyConditionExpression: aws.String("PK = :pk AND begins_with(SK, :sk)"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pk": &types.AttributeValueMemberS{Value: fmt.Sprintf("USER#%s", userID)},
			":sk": &types.AttributeValueMemberS{Value: "PREF#"},
		},
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query user preferences: %w", err)
	}

	prefs := make([]models.UserPreference, 0, len(result.Items))
	for _, item := range result.Items {
		var stItem singleTableItem
		if err := attributevalue.UnmarshalMap(item, &stItem); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal user preference: %w", err)
		}

		pref, err := itemToUserPreference(stItem)
		if err != nil {
			return nil, 0, err
		}
		prefs = append(prefs, *pref)
	}

	rcu := getConsumedRCU(result.ConsumedCapacity)
	return prefs, rcu, nil
}

// GetUserWithEventsAndPreferences retrieves a user with all events and preferences
// Uses UserID GSI to get all data for a user in ONE query
func (r *singleTableRepo) GetUserWithEventsAndPreferences(ctx context.Context, userID string) (*models.UserAggregate, float64, error) {
	// Query by UserID GSI to get user + all their events and preferences
	result, err := r.client.Query(ctx, &dynamodb.QueryInput{
		TableName:              aws.String(r.tableName),
		IndexName:              aws.String("UserIDIndex"),
		KeyConditionExpression: aws.String("UserID = :uid"),
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":uid": &types.AttributeValueMemberS{Value: userID},
		},
		ReturnConsumedCapacity: types.ReturnConsumedCapacityTotal,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to query user aggregate: %w", err)
	}

	if len(result.Items) == 0 {
		return nil, 0, fmt.Errorf("user not found: %s", userID)
	}

	aggregate := &models.UserAggregate{
		Events:      make([]models.UserEvent, 0),
		Preferences: make([]models.UserPreference, 0),
	}

	for _, item := range result.Items {
		var stItem singleTableItem
		if err := attributevalue.UnmarshalMap(item, &stItem); err != nil {
			return nil, 0, fmt.Errorf("failed to unmarshal item: %w", err)
		}

		switch stItem.EntityType {
		case "USER":
			user, err := itemToUser(stItem)
			if err != nil {
				return nil, 0, err
			}
			aggregate.User = *user

		case "EVENT":
			event, err := itemToUserEvent(stItem)
			if err != nil {
				return nil, 0, err
			}
			aggregate.Events = append(aggregate.Events, *event)

		case "PREF":
			pref, err := itemToUserPreference(stItem)
			if err != nil {
				return nil, 0, err
			}
			aggregate.Preferences = append(aggregate.Preferences, *pref)
		}
	}

	rcu := getConsumedRCU(result.ConsumedCapacity)
	return aggregate, rcu, nil
}

// Helper functions

func itemToUser(item singleTableItem) (*models.User, error) {
	createdAt, err := parseTime(item.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to parse user CreatedAt: %w", err)
	}

	return &models.User{
		UserID:         item.UserID,
		OrganizationID: item.OrganizationID,
		Name:           item.Name,
		Email:          item.Email,
		Status:         item.Status,
		CreatedAt:      createdAt,
	}, nil
}

func itemToUserEvent(item singleTableItem) (*models.UserEvent, error) {
	timestamp, err := parseTime(item.Timestamp)
	if err != nil {
		return nil, fmt.Errorf("failed to parse event Timestamp: %w", err)
	}

	return &models.UserEvent{
		EventID:   item.EventID,
		UserID:    item.UserID,
		EventType: item.EventType,
		Metadata:  item.Metadata,
		Timestamp: timestamp,
	}, nil
}

func itemToUserPreference(item singleTableItem) (*models.UserPreference, error) {
	updatedAt, err := parseTime(item.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to parse preference UpdatedAt: %w", err)
	}

	return &models.UserPreference{
		PreferenceID: item.PreferenceID,
		UserID:       item.UserID,
		Category:     item.Category,
		Key:          item.Key,
		Value:        item.Value,
		UpdatedAt:    updatedAt,
	}, nil
}

func parseTime(timeStr string) (time.Time, error) {
	return time.Parse("2006-01-02T15:04:05Z07:00", timeStr)
}

func getConsumedRCU(capacity *types.ConsumedCapacity) float64 {
	if capacity == nil || capacity.CapacityUnits == nil {
		return 0
	}
	return *capacity.CapacityUnits
}

// BatchPutUsers writes multiple users in a single batch request
func (r *singleTableRepo) BatchPutUsers(ctx context.Context, users []models.User) error {
	if len(users) == 0 {
		return nil
	}

	writeRequests := make([]types.WriteRequest, 0, len(users))
	for _, user := range users {
		item := singleTableItem{
			PK:             fmt.Sprintf("ORG#%s", user.OrganizationID),
			SK:             fmt.Sprintf("USER#%s", user.UserID),
			EntityType:     "USER",
			UserID:         user.UserID,
			OrganizationID: user.OrganizationID,
			Name:           user.Name,
			Email:          user.Email,
			Status:         user.Status,
			CreatedAt:      user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}

		av, err := attributevalue.MarshalMap(item)
		if err != nil {
			return fmt.Errorf("failed to marshal user %s: %w", user.UserID, err)
		}

		writeRequests = append(writeRequests, types.WriteRequest{
			PutRequest: &types.PutRequest{Item: av},
		})
	}

	_, err := r.client.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{
		RequestItems: map[string][]types.WriteRequest{
			r.tableName: writeRequests,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to batch write users: %w", err)
	}

	return nil
}

// BatchPutUserEvents writes multiple events in a single batch request
func (r *singleTableRepo) BatchPutUserEvents(ctx context.Context, events []models.UserEvent) error {
	if len(events) == 0 {
		return nil
	}

	// Build a map of userID -> organizationID to avoid repeated lookups
	orgMap := make(map[string]string)

	writeRequests := make([]types.WriteRequest, 0, len(events))
	for _, event := range events {
		// Get organization ID (with caching)
		orgID, exists := orgMap[event.UserID]
		if !exists {
			user, _, err := r.GetUser(ctx, event.UserID)
			if err != nil {
				return fmt.Errorf("failed to get user organization for %s: %w", event.UserID, err)
			}
			orgID = user.OrganizationID
			orgMap[event.UserID] = orgID
		}

		timestamp := event.Timestamp.Format("2006-01-02T15:04:05Z07:00")

		item := singleTableItem{
			PK:         fmt.Sprintf("ORG#%s", orgID),
			SK:         fmt.Sprintf("USER#%s#EVENT#%s", event.UserID, timestamp),
			EntityType: "EVENT",
			GSI1PK:     fmt.Sprintf("USER#%s", event.UserID),
			GSI1SK:     fmt.Sprintf("EVENT#%s", timestamp),
			GSI2PK:     fmt.Sprintf("USER#%s#TYPE#%s", event.UserID, event.EventType),
			GSI2SK:     fmt.Sprintf("EVENT#%s", timestamp),
			EventID:    event.EventID,
			UserID:     event.UserID,
			EventType:  event.EventType,
			Metadata:   event.Metadata,
			Timestamp:  timestamp,
		}

		av, err := attributevalue.MarshalMap(item)
		if err != nil {
			return fmt.Errorf("failed to marshal event %s: %w", event.EventID, err)
		}

		writeRequests = append(writeRequests, types.WriteRequest{
			PutRequest: &types.PutRequest{Item: av},
		})
	}

	_, err := r.client.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{
		RequestItems: map[string][]types.WriteRequest{
			r.tableName: writeRequests,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to batch write events: %w", err)
	}

	return nil
}

// BatchPutUserPreferences writes multiple preferences in a single batch request
func (r *singleTableRepo) BatchPutUserPreferences(ctx context.Context, prefs []models.UserPreference) error {
	if len(prefs) == 0 {
		return nil
	}

	// Build a map of userID -> organizationID to avoid repeated lookups
	orgMap := make(map[string]string)

	writeRequests := make([]types.WriteRequest, 0, len(prefs))
	for _, pref := range prefs {
		// Get organization ID (with caching)
		orgID, exists := orgMap[pref.UserID]
		if !exists {
			user, _, err := r.GetUser(ctx, pref.UserID)
			if err != nil {
				return fmt.Errorf("failed to get user organization for %s: %w", pref.UserID, err)
			}
			orgID = user.OrganizationID
			orgMap[pref.UserID] = orgID
		}

		item := singleTableItem{
			PK:           fmt.Sprintf("ORG#%s", orgID),
			SK:           fmt.Sprintf("USER#%s#PREF#%s", pref.UserID, pref.PreferenceID),
			EntityType:   "PREF",
			PreferenceID: pref.PreferenceID,
			UserID:       pref.UserID,
			Category:     pref.Category,
			Key:          pref.Key,
			Value:        pref.Value,
			UpdatedAt:    pref.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}

		av, err := attributevalue.MarshalMap(item)
		if err != nil {
			return fmt.Errorf("failed to marshal preference %s: %w", pref.PreferenceID, err)
		}

		writeRequests = append(writeRequests, types.WriteRequest{
			PutRequest: &types.PutRequest{Item: av},
		})
	}

	_, err := r.client.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{
		RequestItems: map[string][]types.WriteRequest{
			r.tableName: writeRequests,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to batch write preferences: %w", err)
	}

	return nil
}

// BatchPutUserEventsWithOrg writes multiple events with pre-fetched organization map
func (r *singleTableRepo) BatchPutUserEventsWithOrg(ctx context.Context, events []models.UserEvent, userOrgMap map[string]string) error {
	if len(events) == 0 {
		return nil
	}

	writeRequests := make([]types.WriteRequest, 0, len(events))
	for _, event := range events {
		orgID, exists := userOrgMap[event.UserID]
		if !exists {
			return fmt.Errorf("organization not found for user %s", event.UserID)
		}

		timestamp := event.Timestamp.Format("2006-01-02T15:04:05Z07:00")

		item := singleTableItem{
			PK:         fmt.Sprintf("ORG#%s", orgID),
			SK:         fmt.Sprintf("USER#%s#EVENT#%s", event.UserID, timestamp),
			EntityType: "EVENT",
			GSI1PK:     fmt.Sprintf("USER#%s", event.UserID),
			GSI1SK:     fmt.Sprintf("EVENT#%s", timestamp),
			GSI2PK:     fmt.Sprintf("USER#%s#TYPE#%s", event.UserID, event.EventType),
			GSI2SK:     fmt.Sprintf("EVENT#%s", timestamp),
			EventID:    event.EventID,
			UserID:     event.UserID,
			EventType:  event.EventType,
			Metadata:   event.Metadata,
			Timestamp:  timestamp,
		}

		av, err := attributevalue.MarshalMap(item)
		if err != nil {
			return fmt.Errorf("failed to marshal event %s: %w", event.EventID, err)
		}

		writeRequests = append(writeRequests, types.WriteRequest{
			PutRequest: &types.PutRequest{Item: av},
		})
	}

	_, err := r.client.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{
		RequestItems: map[string][]types.WriteRequest{
			r.tableName: writeRequests,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to batch write events: %w", err)
	}

	return nil
}

// BatchPutUserPreferencesWithOrg writes multiple preferences with pre-fetched organization map
func (r *singleTableRepo) BatchPutUserPreferencesWithOrg(ctx context.Context, prefs []models.UserPreference, userOrgMap map[string]string) error {
	if len(prefs) == 0 {
		return nil
	}

	writeRequests := make([]types.WriteRequest, 0, len(prefs))
	for _, pref := range prefs {
		orgID, exists := userOrgMap[pref.UserID]
		if !exists {
			return fmt.Errorf("organization not found for user %s", pref.UserID)
		}

		item := singleTableItem{
			PK:           fmt.Sprintf("ORG#%s", orgID),
			SK:           fmt.Sprintf("USER#%s#PREF#%s", pref.UserID, pref.PreferenceID),
			EntityType:   "PREF",
			PreferenceID: pref.PreferenceID,
			UserID:       pref.UserID,
			Category:     pref.Category,
			Key:          pref.Key,
			Value:        pref.Value,
			UpdatedAt:    pref.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}

		av, err := attributevalue.MarshalMap(item)
		if err != nil {
			return fmt.Errorf("failed to marshal preference %s: %w", pref.PreferenceID, err)
		}

		writeRequests = append(writeRequests, types.WriteRequest{
			PutRequest: &types.PutRequest{Item: av},
		})
	}

	_, err := r.client.BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{
		RequestItems: map[string][]types.WriteRequest{
			r.tableName: writeRequests,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to batch write preferences: %w", err)
	}

	return nil
}
