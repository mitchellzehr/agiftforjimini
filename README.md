# HIPAA-Compliant Patient Encounter API

A REST API for managing patient encounter records, built with Go. Handles Protected Health Information (PHI) with audit logging, PHI redaction in logs, and API key authentication.

## Setup & Running

### Dependencies Installation

Requires Go 1.22 or later. Install dependencies with:

```bash
go mod download
```

The only external dependency is `github.com/google/uuid` for ID generation. Everything else uses the Go standard library.

### How to Run the Application

The server listens on port `8080` by default. An API key is required for all requests.

```bash
go run main.go
```

The following API keys are pre-configured:

| Key | Actor |
|---|---|
| `dev-secret` | test_user |
| `prod-secret` | mitch_user |
| `admin-secret` | admin_user |

**Example requests:**

```bash
# Create an encounter
curl -X POST http://localhost:8080/encounters \
  -H "X-API-Key: dev-secret" \
  -H "Content-Type: application/json" \
  -d '{
    "patientId": "patient-123",
    "providerId": "provider-456",
    "encounterType": "initial_assessment",
    "clinicalData": { "notes": "First visit" }
  }'

# Get an encounter
curl http://localhost:8080/encounters/{encounterId} \
  -H "X-API-Key: dev-secret"

# Get audit log (all events)
curl http://localhost:8080/audit/encounters \
  -H "X-API-Key: dev-secret"

# Get audit log (date range)
curl "http://localhost:8080/audit/encounters?start=2024-01-01T00:00:00Z&end=2024-12-31T23:59:59Z" \
  -H "X-API-Key: dev-secret"
```

Valid `encounterType` values: `initial_assessment`, `follow_up`, `treatment_session`

### How to Run Tests

```bash
# Run all tests
go test ./...

# Run with verbose output
go test ./... -v

# Run integration tests only
go test -v -run Test

# Run logger unit tests only
go test ./internal/logger/...
```

## Design Decisions

The service is structured with clear separation of concerns between HTTP handlers, business logic, and persistance in an attempt to keep
request parsing, domain logic(i.e. encounter handling), and storage responsibilities isolated. This would make adding additional tests and extending and replacing components,
such as the in memory datastore, easier as the application grows

A couple examples:
- The logger is its own package that exists independent from any specific object so it should work if we expand our datamodel
- The store is passed separately to both service even though this technically results in the encounter service having two copies of the store under the hood. This
would make migrating the audit service to a different store than the encounter service easier
- The encounter service is constructed by passing in interfaces our other components satisfy. This means other components can grow or be swapped out without impacting the 
encounter service itself

The one weird part of the design is the store itself: It is tightly coupled to our domain model. This is because our "databse" is an in memory map in this exercise.
The correct way to have done this would have been to create a repository or data access layer component between our store and services. 
This layer would accept our domain objects, and translate them into strings or bytes to store in the in memory map. This would allow our map to be able to accept and store
generic types. This is how it would work if we were using a real DB, we would have a component that accepts models, and turns them into SQL to be stored. But
I wanted to keep the storage section of this as simple as possible for the sake of my time and the readers


Production changes:
- Split handlers and middleware into their own packages
- Add unit tests for services
- Add repository or data access layer between the store and our services
- Break the logger out into its own package, likely managed by another team.
  - Change it to Fufill GoLang logger interface
  - Add _wayyy_ more compregensive tests, edge case checks, and to be safe guards

## Testing Philosophy/Strategy

### What I Tested
- Creating an encounter end to end
- Trying to create an encounter with missing fields
- Creating and reading encounter followed by validating audit logs were created
- That PHI Redacting works as expected

As for why, given the nature of the exercise I thought there were two important things to confirm:
1. That the application works end to end for our desired endpoints: These are our functional requirements so we want to be sure that the system here actually solves the problem we want it to
2. That the PHI Redacting logger works as expected: This is a portion of the application that is not explicitly testable using integration tests, but it must function correctly for this type of project and environment so proving that in unit tests is important

### What Id test with more time
- Encounter and Audit services
- Redaction logger edge cases (i.e. what if someone accidentally converted an encounter to a string, then tried to log that string?)

### How I made this Testable
- Services accept interfaces, we can test them with mocks
- Composition: responsibilites are broken into different components. You dont have to worry about what the audit logger is doing when you are testing the encounter service

## Time Breakdown
90 minutes on core problem
30 minutes on tests
30 minutes on docs (was okay going over a bit for this one)