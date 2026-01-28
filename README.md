# SmartLoad Optimization API

A high-performance REST API service built in Go that optimizes truck load planning for logistics platforms. Given a truck with weight/volume capacity and a list of available orders, the service returns the optimal combination of orders that maximizes carrier payout while respecting all constraints.

## Table of Contents

- [About the Project](#about-the-project)
- [Features](#features)
- [Tech Stack](#tech-stack)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Running the Project](#running-the-project)
- [API Documentation](#api-documentation)
- [Constraints](#constraints)
- [Algorithm](#algorithm)
- [Running Tests](#running-tests)
- [Project Structure](#project-structure)
- [Configuration](#configuration)
- [License](#license)

## About the Project

SmartLoad Optimization API solves the classic **bin packing/knapsack optimization problem** for logistics companies. When a carrier has a truck with limited weight and volume capacity, and multiple orders to choose from, this service determines the optimal combination of orders that:

1. Maximizes total payout (revenue)
2. Fits within the truck's weight and volume limits
3. Respects business constraints like hazmat isolation and route compatibility

This is particularly useful for:
- Freight brokers optimizing load assignments
- Trucking companies maximizing revenue per trip
- Logistics platforms automating load planning decisions

## Features

- **Revenue Maximization**: Finds the optimal order combination to maximize total payout
- **Constraint Handling**: Respects weight/volume limits, hazmat isolation, and route compatibility
- **High Performance**: Handles up to 22 orders in under 800ms using bitmask dynamic programming
- **Production Ready**: Docker support, health checks, structured logging, graceful shutdown
- **RESTful API**: Clean JSON-based API with comprehensive error handling

## Tech Stack

- **Language**: Go 1.22+
- **Framework**: Standard library `net/http`
- **Containerization**: Docker with multi-stage builds
- **Orchestration**: Docker Compose

## Prerequisites

Before you begin, ensure you have the following installed:

### For Docker (Recommended)
- [Docker](https://docs.docker.com/get-docker/) (version 20.10+)
- [Docker Compose](https://docs.docker.com/compose/install/) (version 2.0+)

### For Local Development
- [Go](https://golang.org/dl/) (version 1.22 or higher)
- Git

## Installation

### 1. Clone the Repository

```bash
git clone https://github.com/your-username/smartload-optimizer.git
cd smartload-optimizer
```

### 2. Verify Installation

For Docker:
```bash
docker --version
docker compose version
```

For Go:
```bash
go version
```

## Running the Project

### Option 1: Using Docker Compose (Recommended)

This is the easiest way to run the project with all configurations pre-set.

```bash
# Build and start the service
docker compose up --build

# Run in detached mode (background)
docker compose up --build -d

# View logs when running in detached mode
docker compose logs -f

# Stop the service
docker compose down
```

The service will be available at **http://localhost:8080**

### Option 2: Using Docker

```bash
# Build the Docker image
docker build -t load-optimizer .

# Run the container
docker run -p 8080:8080 load-optimizer

# Run with custom port
docker run -p 3000:8080 -e PORT=8080 load-optimizer
```

### Option 3: Running Locally (Development)

```bash
# Download dependencies
go mod download

# Build the binary
go build -o server ./cmd/server

# Run the server
./server

# Or run directly without building
go run ./cmd/server
```

The server will start on port 8080 by default.

## Health Check

Verify the service is running:

```bash
curl http://localhost:8080/healthz
```

Expected response:
```json
{"status":"healthy"}
```

## API Documentation

### Base URL

```
http://localhost:8080
```

### Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/healthz` | Health check endpoint |
| POST | `/api/v1/load-optimizer/optimize` | Optimize truck load |

### Optimize Endpoint

**POST** `/api/v1/load-optimizer/optimize`

Finds the optimal combination of orders for a given truck.

#### Request Headers

```
Content-Type: application/json
```

#### Request Body

```json
{
  "truck": {
    "id": "truck-123",
    "max_weight_lbs": 44000,
    "max_volume_cuft": 3000
  },
  "orders": [
    {
      "id": "ord-001",
      "payout_cents": 250000,
      "weight_lbs": 18000,
      "volume_cuft": 1200,
      "origin": "Los Angeles, CA",
      "destination": "Dallas, TX",
      "pickup_date": "2025-12-05",
      "delivery_date": "2025-12-09",
      "is_hazmat": false
    },
    {
      "id": "ord-002",
      "payout_cents": 180000,
      "weight_lbs": 12000,
      "volume_cuft": 900,
      "origin": "Los Angeles, CA",
      "destination": "Dallas, TX",
      "pickup_date": "2025-12-04",
      "delivery_date": "2025-12-10",
      "is_hazmat": false
    }
  ]
}
```

#### Request Fields

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `truck.id` | string | Yes | Unique identifier for the truck |
| `truck.max_weight_lbs` | integer | Yes | Maximum weight capacity in pounds |
| `truck.max_volume_cuft` | integer | Yes | Maximum volume capacity in cubic feet |
| `orders[].id` | string | Yes | Unique identifier for the order |
| `orders[].payout_cents` | integer | Yes | Payment amount in cents |
| `orders[].weight_lbs` | integer | Yes | Order weight in pounds |
| `orders[].volume_cuft` | integer | Yes | Order volume in cubic feet |
| `orders[].origin` | string | Yes | Pickup location |
| `orders[].destination` | string | Yes | Delivery location |
| `orders[].pickup_date` | string | Yes | Pickup date (YYYY-MM-DD) |
| `orders[].delivery_date` | string | Yes | Delivery date (YYYY-MM-DD) |
| `orders[].is_hazmat` | boolean | Yes | Whether the order contains hazardous materials |

#### Success Response (200 OK)

```json
{
  "truck_id": "truck-123",
  "selected_order_ids": ["ord-001", "ord-002"],
  "total_payout_cents": 430000,
  "total_weight_lbs": 30000,
  "total_volume_cuft": 2100,
  "utilization_weight_percent": 68.18,
  "utilization_volume_percent": 70.0
}
```

#### Error Responses

| Status | Description |
|--------|-------------|
| 400 | Invalid input (missing fields, negative values, invalid dates) |
| 413 | Too many orders (maximum 22 allowed) |
| 500 | Internal server error |

### Example Request

Using the sample request file:

```bash
curl -X POST http://localhost:8080/api/v1/load-optimizer/optimize \
  -H "Content-Type: application/json" \
  -d @sample-request.json
```

Or with inline JSON:

```bash
curl -X POST http://localhost:8080/api/v1/load-optimizer/optimize \
  -H "Content-Type: application/json" \
  -d '{
    "truck": {
      "id": "truck-001",
      "max_weight_lbs": 40000,
      "max_volume_cuft": 2500
    },
    "orders": [
      {
        "id": "order-1",
        "payout_cents": 150000,
        "weight_lbs": 15000,
        "volume_cuft": 1000,
        "origin": "Chicago, IL",
        "destination": "New York, NY",
        "pickup_date": "2025-01-15",
        "delivery_date": "2025-01-18",
        "is_hazmat": false
      }
    ]
  }'
```

## Constraints

The optimizer enforces the following business constraints:

1. **Weight Capacity**: Total weight of selected orders must not exceed truck's `max_weight_lbs`
2. **Volume Capacity**: Total volume of selected orders must not exceed truck's `max_volume_cuft`
3. **Route Compatibility**: All selected orders must have the same origin AND destination
4. **Hazmat Isolation**: Hazmat orders cannot be combined with non-hazmat orders
5. **Time Windows**: All orders must have valid `pickup_date <= delivery_date`
6. **Order Limit**: Maximum 22 orders per request (for performance guarantees)

## Algorithm

The service uses a **bitmask dynamic programming** approach for guaranteed optimal solutions:

1. **Grouping**: Orders are grouped by lane (origin/destination) and hazmat status
2. **Enumeration**: For each group, all 2^n subsets are evaluated
3. **Pruning**: Subsets exceeding capacity constraints are pruned early
4. **Selection**: The combination with the highest total payout is returned

### Time Complexity

- **Worst case**: O(2^n) where n is the number of orders
- **Performance guarantee**: < 800ms for up to 22 orders

This approach guarantees mathematically optimal solutions, unlike heuristic or greedy algorithms.

## Running Tests

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test -v ./...

# Run with coverage report
go test -cover ./...

# Generate coverage HTML report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out -o coverage.html

# Run benchmarks
go test -bench=. ./internal/optimizer/

# Run integration tests only
go test ./test/...
```

## Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── api/
│   │   ├── handler.go           # HTTP request handlers
│   │   ├── handler_test.go      # Handler unit tests
│   │   ├── request.go           # Request DTOs
│   │   ├── response.go          # Response DTOs
│   │   ├── validation.go        # Input validation logic
│   │   └── validation_test.go   # Validation tests
│   ├── domain/
│   │   └── models.go            # Domain models (Truck, Order, etc.)
│   ├── middleware/
│   │   ├── logging.go           # Request logging middleware
│   │   └── recovery.go          # Panic recovery middleware
│   └── optimizer/
│       ├── optimizer.go         # Core optimization algorithm
│       ├── optimizer_test.go    # Algorithm unit tests
│       ├── constraints.go       # Constraint checking logic
│       ├── constraints_test.go  # Constraint tests
│       └── benchmark_test.go    # Performance benchmarks
├── test/
│   └── integration_test.go      # End-to-end integration tests
├── Dockerfile                   # Multi-stage Docker build
├── docker-compose.yml           # Docker Compose configuration
├── go.mod                       # Go module definition
├── sample-request.json          # Example API request
└── README.md                    # This file
```

## Configuration

The application can be configured using environment variables:

| Environment Variable | Default | Description |
|---------------------|---------|-------------|
| `PORT` | `8080` | HTTP server port |

### Docker Compose Environment

You can modify environment variables in `docker-compose.yml`:

```yaml
services:
  load-optimizer:
    environment:
      - PORT=8080
```

## Troubleshooting

### Common Issues

**Port already in use:**
```bash
# Find process using port 8080
lsof -i :8080

# Kill the process or use a different port
docker run -p 3000:8080 load-optimizer
```

**Docker build fails:**
```bash
# Clean Docker cache and rebuild
docker compose build --no-cache
```

**Go module issues:**
```bash
# Clean and re-download modules
go clean -modcache
go mod download
```

## License

MIT
