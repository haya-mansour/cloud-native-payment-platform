# Cloud-Native Payment Platform

A personal backend engineering project exploring distributed
payment processing, microservices architecture and risk assessment
using Go, Java and gRPC.

## Motivation

I started this project to deepen my practical experience with
Go backend development, service-to-service communication,
distributed systems and automated testing.

## Architecture

The platform consists of two independently developed services:

- **Payment Service (Java):** REST API for payment processing,
  built with Spring Boot.
- **Risk Service (Go):** gRPC service responsible for evaluating
  payment requests against configurable risk rules.

The Protocol Buffers contract defines the intended communication
between the services. Java-to-Go integration is planned.

## Technology Stack

| Technology | Purpose |
|---|---|
| Go | Risk assessment service |
| Java / Spring Boot | Payment service |
| gRPC | Remote procedure calls |
| Protocol Buffers | Service contracts |
| Maven | Java dependency management |
| Go Testing | Automated unit testing |
| Git | Version control |

## Risk Service

The Go service separates business logic from the gRPC transport
layer, allowing the risk engine to be tested independently.

Implemented features:

- Payment request validation
- Configurable transaction amount threshold
- Currency validation
- Payment approval and rejection decisions
- gRPC error handling
- Context cancellation handling
- Table-driven unit tests
- Boundary and invalid-input testing

The current risk rules are intentionally simplified for
demonstration purposes.

## Project Structure

    cloud-native-payment-platform/
    ├── payment-service/
    ├── risk-service/
    │   ├── gen/
    │   ├── internal/
    │   │   └── risk/
    │   │       ├── engine.go
    │   │       └── engine_test.go
    │   ├── main.go
    │   ├── go.mod
    │   └── go.sum
    ├── proto/
    │   └── risk.proto
    └── README.md

## Running the Go Risk Service

    cd risk-service
    go mod download
    go run .

The gRPC server listens on port 50051.

## Testing

Run all Go tests:

    cd risk-service
    go test -v ./...

Check risk engine test coverage:

    go test -cover ./internal/risk/

Run static analysis:

    go vet ./...

### Current Test Results

- 9 passing risk engine test cases
- 100% statement coverage of the risk engine package
- Successful Go build and static analysis

## Roadmap

- [x] Initial Spring Boot payment service
- [x] Protocol Buffers service contract
- [x] Go gRPC risk service
- [x] Independent risk assessment engine
- [x] Table-driven unit tests
- [x] Separation of transport and business logic
- [ ] gRPC integration tests
- [ ] Concurrent request testing and benchmarks
- [ ] Java-to-Go service communication
- [ ] Kafka-based event processing
- [ ] Idempotency and transactional outbox
- [ ] Docker Compose
- [ ] CI/CD pipeline
- [ ] Metrics and observability

## Project Status

This project is under active development and is intended
for learning and demonstrating backend engineering practices.
It is not a production-ready payment system.

## Author

Haya Mansour - Software Engineer

Interested in backend engineering, Go, distributed systems
and cloud-native architectures.

