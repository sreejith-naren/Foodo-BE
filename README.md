# Food Ordering POS System - Backend

A backend system for a Food Ordering Point of Sale (POS) application with comprehensive audit logging and activity feed capabilities.

## Architecture Overview

This project follows a clean layered architecture:

- **Main**: Application entry point
- **App**: Application initialization and dependency injection
- **URLs**: Route definitions and HTTP routing
- **Handlers**: HTTP request handling and response formatting
- **Services**: Business logic and orchestration
- **Repositories**: Data access layer with GORM
- **Models**: GORM models and domain entities
- **Config**: Configuration management

## Features

### Core Functionality
- CRUD operations for Items and Variants
- Multi-level product hierarchy (Items → Variants)
- Branch-level inventory management
- Bulk update support for variants
- Flexible variant properties stored as JSON

### Audit Logging
All create, update, and delete operations are automatically logged with:
- User performing the action
- Entity type and ID
- Action performed
- Changes made (old value → new value)
- Timestamp

### Activity Feed
Groups audit logs into a social media-style feed:
- Groups by user, entity, and 5-minute time windows
- Shows aggregated changes in a single feed item
- Includes entity names for better readability
- Pagination support

## Database Schema

### Items Table
- Core product information (name, brand, category, product code)
- Belongs to a specific branch
- Can have multiple variants
- GORM soft deletes enabled

### Variants Table
- Represents different configurations of an item
- Pricing information (selling price, cost price)
- Quantity tracking
- Flexible properties stored as JSONB
- GORM soft deletes enabled
- Foreign key relationship with Items

### Audit Logs Table
- Complete change history
- JSONB storage for flexible change tracking
- Indexed for efficient querying
- Custom table name mapping

## Setup Instructions

### Prerequisites
- Go 1.21 or higher
- PostgreSQL 12 or higher

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd foodo-ai
```

2. Install dependencies:
```bash
go mod download
```

3. Set up PostgreSQL database:
```bash
createdb foodo_db
psql foodo_db < migrations/001_initial_schema.sql
```

4. Configure environment variables:
```bash
cp .env.example .env
# Edit .env with your database credentials
```

5. Run the application:
```bash
go run main.go
```

The server will start on port 8080 (or the port specified in your .env file).

## API Endpoints

### Items
- `POST /items` - Create a new item
- `GET /items?branch_id=1` - Get all items for a branch
- `GET /items/:id` - Get a specific item
- `PUT /items/:id` - Update an item
- `DELETE /items/:id` - Delete an item

### Variants
- `POST /variants` - Create a new variant
- `GET /items/:item_id/variants` - Get all variants for an item
- `GET /variants/:id` - Get a specific variant
- `PUT /variants/:id` - Update a variant
- `PUT /variants/bulk` - Bulk update multiple variants
- `DELETE /variants/:id` - Delete a variant

### Activity Feed
- `GET /activity?page=1&page_size=20` - Get activity feed

### Headers
All endpoints accept an optional `X-User` header to identify the user performing the action. If not provided, defaults to "system".

## Example Requests

### Create an Item
```bash
curl -X POST http://localhost:8080/items \
  -H "Content-Type: application/json" \
  -H "X-User: john" \
  -d '{
    "name": "Chicken Burger",
    "brand": "FoodCo",
    "category": "Burgers",
    "product_code": "CB001",
    "branch_id": 1
  }'
```

### Create a Variant
```bash
curl -X POST http://localhost:8080/variants \
  -H "Content-Type: application/json" \
  -H "X-User: john" \
  -d '{
    "item_id": 1,
    "variant_name": "Large",
    "selling_price": 12.99,
    "cost_price": 6.50,
    "quantity": 100,
    "properties": {
      "size": "L",
      "spice_level": "medium"
    }
  }'
```

### Update Multiple Variants
```bash
curl -X PUT http://localhost:8080/variants/bulk \
  -H "Content-Type: application/json" \
  -H "X-User: john" \
  -d '[
    {
      "id": 1,
      "item_id": 1,
      "variant_name": "Large",
      "selling_price": 13.99,
      "cost_price": 6.50,
      "quantity": 100,
      "properties": {"size": "L"}
    },
    {
      "id": 2,
      "item_id": 1,
      "variant_name": "Extra Large",
      "selling_price": 15.99,
      "cost_price": 7.50,
      "quantity": 50,
      "properties": {"size": "XL"}
    }
  ]'
```

## Design Decisions & Trade-offs

### 1. Synchronous vs Asynchronous Audit Logging

**Decision**: Synchronous logging

**Reasoning**:
- Ensures data consistency - if audit log fails, the operation fails
- Simpler implementation and debugging
- For POS systems, transaction volume is typically manageable
- Critical for compliance and auditability

**Trade-offs**:
- Slightly slower write operations
- Could use async logging with message queues (RabbitMQ, Kafka) for higher throughput
- Would need additional retry logic and eventual consistency handling

### 2. Storage vs Readability of Logs

**Decision**: Store changes as structured JSON with old/new values

**Reasoning**:
- Easy to query and filter specific attribute changes
- Supports rich change history without schema changes
- JSONB in PostgreSQL allows efficient querying
- Human-readable and machine-parseable

**Trade-offs**:
- More storage than just storing deltas
- Could use event sourcing for complete rebuild capability
- Current approach balances storage efficiency with query performance

### 3. Scalability Considerations

**Current Implementation**:
- Single database with indexes on frequently queried columns
- Pagination for activity feed to limit memory usage
- JSONB for flexible schema evolution

**Scaling Strategies**:
- **Horizontal scaling**: Add read replicas for query load
- **Partitioning**: Partition audit_logs by timestamp (monthly/quarterly)
- **Caching**: Add Redis for frequently accessed data
- **Archiving**: Move old audit logs to cold storage (S3/warehouse)
- **Time-series DB**: Consider TimescaleDB for audit logs if volume grows significantly

### 4. Activity Feed Grouping

**Decision**: SQL-based grouping with 5-minute time windows

**Reasoning**:
- Simple implementation using window functions
- Flexible grouping criteria
- Real-time data without pre-computation

**Trade-offs**:
- Complex SQL query that may slow down with large datasets
- Alternative: Pre-aggregate during writes using materialized views

### 5. Data Model Choices

**Items and Variants Separation**:
- Normalized structure reduces data duplication
- Easier to manage common item properties
- Variants allow flexible pricing and inventory per configuration

**JSONB for Properties**:
- Schema flexibility for different product types
- No migrations needed for new properties
- PostgreSQL JSONB provides indexing capabilities

**Cascade Deletes**:
- Deleting an item removes all variants automatically
- Simpler application logic
- Audit logs preserved even after entity deletion

## Testing

Run the application:
```bash
go run main.go
```

The server includes a health check endpoint:
```bash
curl http://localhost:8080/health
```

## Future Enhancements (Bonus Features)

### 1. Rollback Using Audit Logs
- Implement endpoint to rollback entities to previous state
- Use audit log chain to reconstruct historical values
- Add rollback metadata to audit logs

### 2. Event-Driven Architecture
- Implement event bus (NATS/Kafka) for audit events
- Decouple audit logging from main transaction flow
- Enable real-time notifications and webhooks

### 3. Branch-Level Isolation
- Row-level security in PostgreSQL
- API-level access control with JWT
- Multi-tenancy support for different branches

## Project Structure
```
foodo-ai/
├── main.go              # Application entry point
├── app/                 # Application initialization
│   └── app.go
├── urls/                # Route definitions
│   └── urls.go
├── config/              # Configuration management
│   └── config.go
├── models/              # GORM models
│   └── models.go
├── repository/          # Database access layer
│   └── repository.go
├── service/             # Business logic
│   └── service.go
├── handlers/            # HTTP handlers
│   └── handlers.go
└── migrations/          # Database migrations
    └── 001_initial_schema.sql
```

## Notes

- User identification is done via `X-User` header for simplicity
- In production, implement proper authentication (JWT, OAuth)
- Error messages are intentionally simple - could add more detailed error codes
- Logging uses standard Go logger - could enhance with structured logging (Datadog etc)
