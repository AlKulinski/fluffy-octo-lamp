#!/bin/bash

# DynamoDB Comparison Tool Runner
# This script helps you run the comparison against different DynamoDB backends

set -e

show_usage() {
    echo "Usage: $0 [backend]"
    echo ""
    echo "Backends:"
    echo "  local       - DynamoDB Local (port 8000)"
    echo "  localstack  - LocalStack (port 4566)"
    echo "  aws         - Real AWS DynamoDB"
    echo ""
    echo "Examples:"
    echo "  $0 local"
    echo "  $0 localstack"
    echo "  $0 aws"
    echo ""
}

if [ $# -eq 0 ]; then
    show_usage
    exit 1
fi

BACKEND=$1

case $BACKEND in
    local)
        echo "🚀 Running against DynamoDB Local (port 8000)..."
        echo "Make sure DynamoDB Local is running: docker-compose up -d dynamodb-local"
        echo ""
        USE_LOCAL_DYNAMODB=true \
        LOCAL_ENDPOINT=http://localhost:8000 \
        AWS_REGION=us-east-1 \
        AWS_ACCESS_KEY_ID=dummy \
        AWS_SECRET_ACCESS_KEY=dummy \
        go run cmd/main.go
        ;;
    
    localstack)
        echo "🚀 Running against LocalStack (port 4566)..."
        echo "Make sure LocalStack is running: docker-compose up -d localstack"
        echo ""
        USE_LOCAL_DYNAMODB=true \
        LOCAL_ENDPOINT=http://localhost:4566 \
        AWS_REGION=us-east-1 \
        AWS_ACCESS_KEY_ID=test \
        AWS_SECRET_ACCESS_KEY=test \
        go run cmd/main.go
        ;;
    
    aws)
        echo "🚀 Running against AWS DynamoDB..."
        echo "Make sure AWS credentials are configured (aws configure)"
        echo "⚠️  This will create real AWS resources (minimal cost, auto-cleanup)"
        echo ""
        read -p "Continue? (y/n) " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            go run cmd/main.go
        else
            echo "Cancelled."
            exit 0
        fi
        ;;
    
    *)
        echo "❌ Unknown backend: $BACKEND"
        echo ""
        show_usage
        exit 1
        ;;
esac
