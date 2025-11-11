# DynamoDB Single Table vs Multi-Table Comparison

This project demonstrates the performance and efficiency differences between DynamoDB single table design and traditional multi-table (SQL-like) design patterns using Go and AWS SDK v2.

## Overview

The application implements two parallel data access patterns:
- **Single Table Design**: All entities (Users, UserEvents, UserPreferences) stored in one table with composite keys
- **Multi-Table Design**: Separate tables for each entity type with GSIs for relationships

The system executes identical queries against both designs and compares:
- Query execution time
- Read Capacity Unit (RCU) consumption

## Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose (for local testing)
- AWS Account with DynamoDB access (for AWS testing)
- AWS credentials configured (via `~/.aws/credentials` or environment variables)

## Project Structure

```
.
├── cmd/
│   └── main.go                 # Main application entry point
├── internal/
│   ├── config/                 # Configuration management
│   ├── models/                 # Data models
│   ├── repository/             # Single and multi-table repositories
│   ├── seeder/                 # Data seeding logic
│   ├── executor/               # Query execution and comparison
│   └── reporter/               # Results reporting
├── docker-compose.yml          # DynamoDB Local setup
├── go.mod                      # Go module definition
└── README.md                   # This file
```

## Quick Start

Use the helper script to run against different backends:

```bash
# Make script executable
chmod +x run-comparison.sh

# Run against DynamoDB Local
./run-comparison.sh local

# Run against LocalStack (more complete AWS emulator)
./run-comparison.sh localstack

# Run against real AWS DynamoDB
./run-comparison.sh aws
```

## Setup Instructions

### Option 1: Using DynamoDB Local (No AWS Costs)

1. **Start DynamoDB Local**:
   ```bash
   docker-compose up -d
   ```

2. **Verify DynamoDB Local is running**:
   ```bash
   curl http://localhost:8000
   ```

3. **Set environment variables**:
   ```bash
   export USE_LOCAL_DYNAMODB=true
   export AWS_REGION=us-east-1
   export AWS_ACCESS_KEY_ID=dummy
   export AWS_SECRET_ACCESS_KEY=dummy
   ```

4. **Install dependencies**:
   ```bash
   go mod tidy
   ```

5. **Run the comparison**:
   ```bash
   go run cmd/main.go
   ```

### Option 2: Using LocalStack (Better Local Emulation)

LocalStack provides a more complete AWS emulation than DynamoDB Local:

1. **Start LocalStack**:
   ```bash
   docker-compose up -d localstack
   ```

2. **Verify LocalStack is running**:
   ```bash
   curl http://localhost:4566/_localstack/health
   ```

3. **Set environment variables**:
   ```bash
   export USE_LOCAL_DYNAMODB=true
   export LOCAL_ENDPOINT=http://localhost:4566
   export AWS_REGION=us-east-1
   export AWS_ACCESS_KEY_ID=test
   export AWS_SECRET_ACCESS_KEY=test
   ```

4. **Install dependencies**:
   ```bash
   go mod tidy
   ```

5. **Run the comparison**:
   ```bash
   go run cmd/main.go
   ```

### Option 3: Using AWS DynamoDB

1. **Configure AWS credentials**:
   ```bash
   aws configure
   ```
   Or set environment variables:
   ```bash
   export AWS_REGION=us-east-1
   export AWS_ACCESS_KEY_ID=your-access-key
   export AWS_SECRET_ACCESS_KEY=your-secret-key
   ```

2. **Install dependencies**:
   ```bash
   go mod tidy
   ```

3. **Run the comparison**:
   ```bash
   go run cmd/main.go
   ```

## Configuration Options

The application can be configured via environment variables:

| Variable | Description | Default |
|----------|-------------|---------|
| `USE_LOCAL_DYNAMODB` | Use DynamoDB Local instead of AWS | `false` |
| `LOCAL_ENDPOINT` | DynamoDB Local endpoint | `http://localhost:8000` |
| `AWS_REGION` | AWS region for DynamoDB | `us-east-1` |
| `TABLE_PREFIX` | Prefix for table names | `comparison` |
| `SINGLE_TABLE_NAME` | Name of single table | `comparison-single-table` |
| `USERS_TABLE_NAME` | Name of users table | `comparison-users` |
| `USER_EVENTS_TABLE_NAME` | Name of user events table | `comparison-user-events` |
| `USER_PREFS_TABLE_NAME` | Name of user preferences table | `comparison-user-preferences` |

## Understanding the Output

The application will display a comparison table showing:

```
Query Pattern                          | Single Table Time | Multi-Table Time | Time Diff | Single RCU | Multi RCU | RCU Diff
---------------------------------------|-------------------|------------------|-----------|------------|-----------|----------
Get user by ID                         | 5.2ms            | 4.8ms           | +8.3%     | 0.5        | 0.5       | 0%
Get all user events                    | 8.1ms            | 12.3ms          | -34.1%    | 2.0        | 3.5       | -42.9%
Get user events by type                | 7.9ms            | 11.8ms          | -33.1%    | 1.5        | 3.0       | -50.0%
Get user with events and preferences   | 9.2ms            | 18.7ms          | -50.8%    | 3.0        | 6.5       | -53.8%
```

### Interpreting Results

- **Negative percentages** indicate the single table design is more efficient
- **Positive percentages** indicate the multi-table design is more efficient
- **RCU consumption** directly impacts DynamoDB costs

### Important Notes

- **DynamoDB Local Limitation**: DynamoDB Local always returns 0 for consumed capacity metrics. To see actual RCU consumption, run against AWS DynamoDB.
- **Performance Variance**: Local testing shows execution time differences, but network latency to AWS will affect real-world results.
- **Cost Implications**: Lower RCU consumption means lower costs in production.

## Data Model

The application uses a cohesive user activity domain:

- **Users**: 10 sample users with names, emails, and status
- **UserEvents**: 100 events distributed across users (login, logout, purchase, profile_update)
- **UserPreferences**: 50 preferences distributed across users (notification, privacy, display settings)

## Query Patterns Tested

1. **Get user by ID**: Retrieve a single user's basic information
2. **Get all user events**: Retrieve all events for a specific user
3. **Get user events by type**: Retrieve filtered events (e.g., only "login" events)
4. **Get user with events and preferences**: Retrieve complete user aggregate with all related data

## Cleanup

The application automatically cleans up created tables after execution. To skip cleanup (for inspection):

```bash
# This flag will be implemented in the main application
go run cmd/main.go --skip-cleanup
```

To manually stop DynamoDB Local:

```bash
docker-compose down
```

## Troubleshooting

### DynamoDB Local not responding
```bash
# Check if container is running
docker ps

# Restart the container
docker-compose restart

# Check logs
docker-compose logs dynamodb-local
```

### AWS Credentials Error
```bash
# Verify credentials are configured
aws sts get-caller-identity

# Or check environment variables
echo $AWS_ACCESS_KEY_ID
```

### Table Already Exists Error
The application should handle cleanup automatically. If tables persist:

```bash
# For DynamoDB Local
aws dynamodb delete-table --table-name comparison-single-table --endpoint-url http://localhost:8000

# For AWS DynamoDB
aws dynamodb delete-table --table-name comparison-single-table
```

## Learning Resources

- [DynamoDB Single Table Design](https://aws.amazon.com/blogs/compute/creating-a-single-table-design-with-amazon-dynamodb/)
- [AWS SDK for Go v2](https://aws.github.io/aws-sdk-go-v2/docs/)
- [DynamoDB Best Practices](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/best-practices.html)

## License

MIT
