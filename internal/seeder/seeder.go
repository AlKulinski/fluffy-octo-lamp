package seeder

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"dynamodb-comparison/internal/models"
	"dynamodb-comparison/internal/repository"
)

// DataSeeder defines the interface for seeding data
type DataSeeder interface {
	SeedSingleTable(ctx context.Context, repo repository.SingleTableRepo) error
	SeedMultiTables(ctx context.Context, repo repository.MultiTableRepo) error
}

// dataSeeder implements DataSeeder with deterministic data generation
type dataSeeder struct {
	seed int64
	rng  *rand.Rand
}

// NewDataSeeder creates a new data seeder with a consistent random seed
func NewDataSeeder(seed int64) DataSeeder {
	return &dataSeeder{
		seed: seed,
		rng:  rand.New(rand.NewSource(seed)),
	}
}

// SeedSingleTable populates the single table with test data using batch writes
func (s *dataSeeder) SeedSingleTable(ctx context.Context, repo repository.SingleTableRepo) error {
	// Reset random seed for reproducibility
	s.rng = rand.New(rand.NewSource(s.seed))

	// Generate data
	users := s.generateUsers()
	events := s.generateUserEvents(users)
	prefs := s.generateUserPreferences(users)

	// Build userID -> organizationID map for efficient lookups
	userOrgMap := make(map[string]string)
	for _, user := range users {
		userOrgMap[user.UserID] = user.OrganizationID
	}

	// Use batch write if available
	if batchRepo, ok := repo.(repository.BatchWriteRepo); ok {
		// Batch write users first
		if err := s.batchWriteUsers(ctx, batchRepo, users); err != nil {
			return fmt.Errorf("failed to batch write users: %w", err)
		}

		// Batch write events with org map
		if err := s.batchWriteEventsWithOrg(ctx, batchRepo, events, userOrgMap); err != nil {
			return fmt.Errorf("failed to batch write events: %w", err)
		}

		// Batch write preferences with org map
		if err := s.batchWritePreferencesWithOrg(ctx, batchRepo, prefs, userOrgMap); err != nil {
			return fmt.Errorf("failed to batch write preferences: %w", err)
		}
	} else {
		// Fallback to individual writes
		for _, user := range users {
			if err := repo.PutUser(ctx, user); err != nil {
				return fmt.Errorf("failed to seed user %s: %w", user.UserID, err)
			}
		}

		for _, event := range events {
			if err := repo.PutUserEvent(ctx, event); err != nil {
				return fmt.Errorf("failed to seed user event %s: %w", event.EventID, err)
			}
		}

		for _, pref := range prefs {
			if err := repo.PutUserPreference(ctx, pref); err != nil {
				return fmt.Errorf("failed to seed user preference %s: %w", pref.PreferenceID, err)
			}
		}
	}

	return nil
}

// SeedMultiTables populates the multi-table design with test data using batch writes
func (s *dataSeeder) SeedMultiTables(ctx context.Context, repo repository.MultiTableRepo) error {
	// Reset random seed for reproducibility
	s.rng = rand.New(rand.NewSource(s.seed))

	// Generate data
	users := s.generateUsers()
	events := s.generateUserEvents(users)
	prefs := s.generateUserPreferences(users)

	// Use batch write if available
	if batchRepo, ok := repo.(repository.BatchWriteRepo); ok {
		// Batch write users
		if err := s.batchWriteUsers(ctx, batchRepo, users); err != nil {
			return fmt.Errorf("failed to batch write users: %w", err)
		}

		// Batch write events
		if err := s.batchWriteEvents(ctx, batchRepo, events); err != nil {
			return fmt.Errorf("failed to batch write events: %w", err)
		}

		// Batch write preferences
		if err := s.batchWritePreferences(ctx, batchRepo, prefs); err != nil {
			return fmt.Errorf("failed to batch write preferences: %w", err)
		}
	} else {
		// Fallback to individual writes
		for _, user := range users {
			if err := repo.PutUser(ctx, user); err != nil {
				return fmt.Errorf("failed to seed user %s: %w", user.UserID, err)
			}
		}

		for _, event := range events {
			if err := repo.PutUserEvent(ctx, event); err != nil {
				return fmt.Errorf("failed to seed user event %s: %w", event.EventID, err)
			}
		}

		for _, pref := range prefs {
			if err := repo.PutUserPreference(ctx, pref); err != nil {
				return fmt.Errorf("failed to seed user preference %s: %w", pref.PreferenceID, err)
			}
		}
	}

	return nil
}

// generateUsers creates 1000 users with realistic names and emails
func (s *dataSeeder) generateUsers() []models.User {
	firstNames := []string{
		"Alice", "Bob", "Carol", "David", "Emma", "Frank", "Grace", "Henry", "Ivy", "Jack",
		"Kate", "Liam", "Mia", "Noah", "Olivia", "Peter", "Quinn", "Rachel", "Sam", "Tina",
		"Uma", "Victor", "Wendy", "Xavier", "Yara", "Zack", "Amy", "Ben", "Chloe", "Dan",
	}

	lastNames := []string{
		"Johnson", "Smith", "Williams", "Brown", "Davis", "Miller", "Wilson", "Moore", "Taylor", "Anderson",
		"Thomas", "Jackson", "White", "Harris", "Martin", "Thompson", "Garcia", "Martinez", "Robinson", "Clark",
		"Rodriguez", "Lewis", "Lee", "Walker", "Hall", "Allen", "Young", "King", "Wright", "Lopez",
	}

	statuses := []string{"active", "inactive", "pending"}
	baseTime := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

	// Split users across 20 organizations (50 users each)
	organizations := []string{
		"loftyworks", "loftypay", "acmecorp", "techstart", "innovate",
		"cloudnine", "dataflow", "nexgen", "quantum", "synergy",
		"velocity", "zenith", "apex", "catalyst", "dynamo",
		"fusion", "horizon", "momentum", "pinnacle", "summit",
	}

	users := make([]models.User, 1000)
	for i := 0; i < 1000; i++ {
		userID := fmt.Sprintf("user-%04d", i+1)
		// Distribute users across organizations (50 users per org)
		organizationID := organizations[i%len(organizations)]
		firstName := firstNames[s.rng.Intn(len(firstNames))]
		lastName := lastNames[s.rng.Intn(len(lastNames))]
		name := fmt.Sprintf("%s %s", firstName, lastName)
		email := fmt.Sprintf("user%d@%s.com", i+1, organizationID)
		status := statuses[s.rng.Intn(len(statuses))]
		createdAt := baseTime.Add(time.Duration(i) * time.Hour)

		users[i] = models.User{
			UserID:         userID,
			OrganizationID: organizationID,
			Name:           name,
			Email:          email,
			Status:         status,
			CreatedAt:      createdAt,
		}
	}

	return users
}

// generateUserEvents creates 100 events per user (100,000 total events)
func (s *dataSeeder) generateUserEvents(users []models.User) []models.UserEvent {
	eventTypes := []string{"login", "logout", "purchase", "profile_update"}
	baseTime := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)

	eventsPerUser := 10
	totalEvents := len(users) * eventsPerUser
	events := make([]models.UserEvent, totalEvents)

	eventIdx := 0
	for _, user := range users {
		for i := 0; i < eventsPerUser; i++ {
			eventID := fmt.Sprintf("event-%07d", eventIdx+1)
			eventType := eventTypes[s.rng.Intn(len(eventTypes))]

			// Create metadata based on event type
			metadata := make(map[string]string)
			switch eventType {
			case "login":
				metadata["ip_address"] = fmt.Sprintf("192.168.%d.%d", s.rng.Intn(255), s.rng.Intn(255))
				metadata["device"] = []string{"mobile", "desktop", "tablet"}[s.rng.Intn(3)]
			case "logout":
				metadata["session_duration"] = fmt.Sprintf("%d", s.rng.Intn(3600))
			case "purchase":
				metadata["amount"] = fmt.Sprintf("%.2f", float64(s.rng.Intn(10000))/100)
				metadata["product_id"] = fmt.Sprintf("prod-%d", s.rng.Intn(1000))
			case "profile_update":
				metadata["field"] = []string{"email", "name", "password"}[s.rng.Intn(3)]
			}

			timestamp := baseTime.Add(time.Duration(eventIdx) * time.Minute)

			events[eventIdx] = models.UserEvent{
				EventID:        eventID,
				UserID:         user.UserID,
				OrganizationID: user.OrganizationID,
				EventType:      eventType,
				Metadata:       metadata,
				Timestamp:      timestamp,
			}
			eventIdx++
		}
	}

	return events
}

// generateUserPreferences creates 50 preferences per user (50,000 total preferences)
func (s *dataSeeder) generateUserPreferences(users []models.User) []models.UserPreference {
	categories := []string{"notification", "privacy", "display"}

	// Define keys for each category
	categoryKeys := map[string][]string{
		"notification": {"email_enabled", "sms_enabled", "push_enabled", "frequency"},
		"privacy":      {"profile_visible", "data_sharing", "tracking_enabled"},
		"display":      {"theme", "language", "timezone", "font_size"},
	}

	baseTime := time.Date(2024, 1, 20, 0, 0, 0, 0, time.UTC)

	prefsPerUser := 5
	totalPrefs := len(users) * prefsPerUser
	prefs := make([]models.UserPreference, totalPrefs)

	prefIdx := 0
	for _, user := range users {
		for i := 0; i < prefsPerUser; i++ {
			prefID := fmt.Sprintf("pref-%07d", prefIdx+1)
			category := categories[s.rng.Intn(len(categories))]

			// Select a key from the category
			keys := categoryKeys[category]
			key := keys[s.rng.Intn(len(keys))]

			// Generate value based on key
			value := s.generatePreferenceValue(key)

			updatedAt := baseTime.Add(time.Duration(prefIdx) * time.Minute)

			prefs[prefIdx] = models.UserPreference{
				PreferenceID:   prefID,
				UserID:         user.UserID,
				OrganizationID: user.OrganizationID,
				Category:       category,
				Key:            key,
				Value:          value,
				UpdatedAt:      updatedAt,
			}
			prefIdx++
		}
	}

	return prefs
}

// generatePreferenceValue creates realistic values for preference keys
func (s *dataSeeder) generatePreferenceValue(key string) string {
	switch key {
	case "email_enabled", "sms_enabled", "push_enabled", "profile_visible", "data_sharing", "tracking_enabled":
		return []string{"true", "false"}[s.rng.Intn(2)]
	case "frequency":
		return []string{"daily", "weekly", "monthly", "never"}[s.rng.Intn(4)]
	case "theme":
		return []string{"light", "dark", "auto"}[s.rng.Intn(3)]
	case "language":
		return []string{"en", "es", "fr", "de", "ja"}[s.rng.Intn(5)]
	case "timezone":
		return []string{"UTC", "America/New_York", "Europe/London", "Asia/Tokyo"}[s.rng.Intn(4)]
	case "font_size":
		return []string{"small", "medium", "large"}[s.rng.Intn(3)]
	default:
		return "default"
	}
}

// batchWriteUsers writes users in batches of 25
func (s *dataSeeder) batchWriteUsers(ctx context.Context, repo repository.BatchWriteRepo, users []models.User) error {
	batchSize := 25
	for i := 0; i < len(users); i += batchSize {
		end := i + batchSize
		if end > len(users) {
			end = len(users)
		}
		batch := users[i:end]

		if err := repo.BatchPutUsers(ctx, batch); err != nil {
			return fmt.Errorf("failed to batch write users at index %d: %w", i, err)
		}
	}
	return nil
}

// batchWriteEvents writes events in batches of 25
func (s *dataSeeder) batchWriteEvents(ctx context.Context, repo repository.BatchWriteRepo, events []models.UserEvent) error {
	batchSize := 25
	for i := 0; i < len(events); i += batchSize {
		end := i + batchSize
		if end > len(events) {
			end = len(events)
		}
		batch := events[i:end]

		if err := repo.BatchPutUserEvents(ctx, batch); err != nil {
			return fmt.Errorf("failed to batch write events at index %d: %w", i, err)
		}
	}
	return nil
}

// batchWritePreferences writes preferences in batches of 25
func (s *dataSeeder) batchWritePreferences(ctx context.Context, repo repository.BatchWriteRepo, prefs []models.UserPreference) error {
	batchSize := 25
	for i := 0; i < len(prefs); i += batchSize {
		end := i + batchSize
		if end > len(prefs) {
			end = len(prefs)
		}
		batch := prefs[i:end]

		if err := repo.BatchPutUserPreferences(ctx, batch); err != nil {
			return fmt.Errorf("failed to batch write preferences at index %d: %w", i, err)
		}
	}
	return nil
}

// batchWriteEventsWithOrg writes events in batches with organization map
func (s *dataSeeder) batchWriteEventsWithOrg(ctx context.Context, repo repository.BatchWriteRepo, events []models.UserEvent, userOrgMap map[string]string) error {
	batchSize := 25
	for i := 0; i < len(events); i += batchSize {
		end := i + batchSize
		if end > len(events) {
			end = len(events)
		}
		batch := events[i:end]

		if err := repo.BatchPutUserEventsWithOrg(ctx, batch, userOrgMap); err != nil {
			return fmt.Errorf("failed to batch write events at index %d: %w", i, err)
		}
	}
	return nil
}

// batchWritePreferencesWithOrg writes preferences in batches with organization map
func (s *dataSeeder) batchWritePreferencesWithOrg(ctx context.Context, repo repository.BatchWriteRepo, prefs []models.UserPreference, userOrgMap map[string]string) error {
	batchSize := 25
	for i := 0; i < len(prefs); i += batchSize {
		end := i + batchSize
		if end > len(prefs) {
			end = len(prefs)
		}
		batch := prefs[i:end]

		if err := repo.BatchPutUserPreferencesWithOrg(ctx, batch, userOrgMap); err != nil {
			return fmt.Errorf("failed to batch write preferences at index %d: %w", i, err)
		}
	}
	return nil
}
