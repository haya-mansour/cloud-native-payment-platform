# Payment Service

Spring Boot starter for the cloud-native payment platform. This folder contains the application bootstrap, web and validation dependencies, an Actuator health endpoint, and an application-context test.

## Run locally or in GitHub Codespaces

Requires Java 21 or compatible newer JDK and Maven.

```bash
mvn clean test
mvn spring-boot:run
```

From another terminal:

```bash
curl http://localhost:8080/actuator/health
```

Expected response: `{"status":"UP"}`.

## Next steps

Implement the payment domain model and API, then add a Go risk service and gRPC integration. Payment processing is not implemented yet.
