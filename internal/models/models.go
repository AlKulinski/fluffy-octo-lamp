package models

import "time"

// User represents a user account in the system
type User struct {
	UserID         string    `dynamodbav:"UserID"`
	OrganizationID string    `dynamodbav:"OrganizationID"`
	Name           string    `dynamodbav:"Name"`
	Email          string    `dynamodbav:"Email"`
	Status         string    `dynamodbav:"Status"`
	CreatedAt      time.Time `dynamodbav:"CreatedAt"`
}

// UserEvent represents an activity or action performed by a user
type UserEvent struct {
	EventID        string            `dynamodbav:"EventID"`
	UserID         string            `dynamodbav:"UserID"`
	OrganizationID string            `dynamodbav:"OrganizationID"`
	EventType      string            `dynamodbav:"EventType"`
	Metadata       map[string]string `dynamodbav:"Metadata"`
	Timestamp      time.Time         `dynamodbav:"Timestamp"`
}

// UserPreference represents a configuration or setting associated with a user
type UserPreference struct {
	PreferenceID   string    `dynamodbav:"PreferenceID"`
	UserID         string    `dynamodbav:"UserID"`
	OrganizationID string    `dynamodbav:"OrganizationID"`
	Category       string    `dynamodbav:"Category"`
	Key            string    `dynamodbav:"Key"`
	Value          string    `dynamodbav:"Value"`
	UpdatedAt      time.Time `dynamodbav:"UpdatedAt"`
}

// UserAggregate holds a user with all related events and preferences
type UserAggregate struct {
	User        User             `json:"user"`
	Events      []UserEvent      `json:"events"`
	Preferences []UserPreference `json:"preferences"`
}
