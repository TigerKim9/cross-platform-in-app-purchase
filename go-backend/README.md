# Go Backend - Cross-Platform In-App Purchase Server

Go implementation of the In-App Purchase verification server.

## Features

- Apple App Store receipt verification
- Google Play Store receipt verification
- Subscription management
- PostgreSQL database storage
- RESTful API endpoints

## Requirements

- Go 1.21+
- PostgreSQL 16+

## Project Structure

```
go-backend/
├── main.go              # Application entry point
├── config/              # Configuration management
├── handlers/            # HTTP request handlers
├── services/            # Business logic
├── repository/          # Database access layer
├── models/              # Data models
├── dto/                 # Data transfer objects
├── Dockerfile           # Docker build configuration
└── go.mod               # Go module definition
```

## API Endpoints

### Receipt Verification

- `POST /api/receipts/verify` - Verify Apple or Google receipt
- `GET /api/receipts` - Get all receipts (paginated)
- `GET /api/receipts/user/:userId` - Get receipts by user ID
- `GET /api/receipts/platform/:platform` - Get receipts by platform

### Subscription Management

- `GET /api/subscriptions` - Get all subscriptions (paginated)
- `GET /api/subscriptions/user/:userId` - Get subscriptions by user ID
- `GET /api/subscriptions/status/:status` - Get subscriptions by status

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| SERVER_PORT | Server port | 8080 |
| DB_HOST | PostgreSQL host | localhost |
| DB_PORT | PostgreSQL port | 5432 |
| DB_NAME | Database name | iap_db |
| DB_USER | Database user | postgres |
| DB_PASSWORD | Database password | postgres |
| APPLE_SHARED_SECRET | Apple App Store shared secret | - |
| GOOGLE_SERVICE_ACCOUNT_KEY_PATH | Path to Google service account JSON | - |
| GOOGLE_PACKAGE_NAME | Google Play package name | - |
| CORS_ALLOWED_ORIGINS | Allowed CORS origins | http://localhost:3000 |

## Running Locally

1. Set up environment variables (or use defaults)

2. Run PostgreSQL:
```bash
docker run -d --name postgres -e POSTGRES_PASSWORD=postgres -e POSTGRES_DB=iap_db -p 5432:5432 postgres:16-alpine
```

3. Run the server:
```bash
cd go-backend
go mod download
go run main.go
```

## Running with Docker Compose

From the root directory:

```bash
docker-compose -f docker-compose.go.yml up --build
```

## Example Requests

### Verify Apple Receipt

```bash
curl -X POST http://localhost:8080/api/receipts/verify \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "user123",
    "receiptData": "base64-encoded-receipt",
    "platform": "APPLE",
    "productId": "com.example.subscription"
  }'
```

### Verify Google Receipt

```bash
curl -X POST http://localhost:8080/api/receipts/verify \
  -H "Content-Type: application/json" \
  -d '{
    "userId": "user123",
    "receiptData": "purchase-token",
    "platform": "GOOGLE",
    "packageName": "com.your.app",
    "subscriptionId": "monthly_subscription"
  }'
```

### Get User Subscriptions

```bash
curl http://localhost:8080/api/subscriptions/user/user123
```

## Technology Stack

- **Web Framework**: Gin
- **Database**: PostgreSQL with lib/pq driver
- **Google APIs**: google.golang.org/api/androidpublisher/v3
