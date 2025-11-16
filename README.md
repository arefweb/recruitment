## File & Folder structure in Go Project

Here you see a clean file and folder structure for a Golang project. 

Sample template projects that implement the same:

- [go-clean-template](https://github.com/evrone/go-clean-template/tree/master)
- [go-backend-clean-architecture](https://github.com/amitshekhariitbhu/go-backend-clean-architecture/tree/main)


```
project-root/
├── cmd/
│   └── app-name/
│       └── main.go              # Entry point of the application
├── internal/
│   ├── config/                  # Configuration loading and structs
│   │   ├── config.go
│   │   └── config_test.go
│   ├── handlers/                # HTTP handlers or API endpoints
│   │   ├── handler.go
│   │   └── handler_test.go
│   ├── models/                  # Data models or entities
│   │   ├── model.go
│   │   └── model_test.go
│   ├── repositories/            # Data access layers (e.g., DB interactions)
│   │   ├── repo.go
│   │   └── repo_test.go
│   ├── services/                # Business logic layers
│   │   ├── service.go
│   │   └── service_test.go
│   └── utils/                   # Utility functions (e.g., helpers, validators)
│       ├── util.go
│       └── util_test.go
├── pkg/                         # Reusable public packages (if any; optional for enterprise)
│   └── examplepkg/
│       ├── example.go
│       └── example_test.go
├── api/                         # OpenAPI specs or API definitions (optional)
│   └── openapi.yaml
├── scripts/                     # Build, deploy, or utility scripts
│   ├── build.sh
│   └── deploy.sh
├── tests/                       # Integration or e2e tests (optional; unit tests go in respective dirs)
│   └── integration_test.go
├── docs/                        # Documentation
│   └── README.md
├── .gitignore                   # Git ignore file
├── go.mod                       # Go module definition
├── go.sum                       # Go module checksums
├── Dockerfile                   # For containerization (enterprise often uses Docker)
├── docker-compose.yml           # For local development stacks (optional)
├── Makefile                     # Build automation
└── README.md                    # Project overview, setup instructions
```

### Explanation
- **cmd/**: Contains the main application entry points. Use subdirectories for multiple binaries (e.g., server, cli).
- **internal/**: Houses private application code that's not importable by other projects. This promotes encapsulation in enterprise settings.
  - Subdirs like config, handlers, models, repositories, services follow a layered architecture (e.g., clean architecture or hexagonal).
- **pkg/**: For code that's intended to be reused across projects. In enterprise, this might be minimal if the project is monolithic.
- **api/**: For API specifications, useful for contract-first development.
- **scripts/**: Automation scripts for CI/CD pipelines.
- **tests/**: For higher-level tests; unit tests are colocated with source files.
- **docs/**: Additional documentation beyond the root README.
- Root files: Standard Go module files, build tools, and container configs for scalability in enterprise environments.

This structure is modular, testable, and aligns with Go's idioms while supporting growth. Adjust based on project specifics, like adding a `migrations/` dir for DB schemas or `cmd/migration/` for tools.

---


### Roles of Repository, Services, and Handlers
In the layered architecture for a Go API (like the one with Echo and GORM), these components promote separation of concerns, making the code more maintainable, testable, and scalable:

- **Repository**: This is the data access layer. It abstracts database operations (e.g., CRUD with GORM) and interacts directly with the database. It doesn't contain business logic—just raw data fetching, saving, or querying. This allows swapping databases (e.g., from MySQL to PostgreSQL) without affecting higher layers. Repositories are injected with the DB connection and return domain models or errors.

- **Services**: This is the business logic layer. It orchestrates operations using repositories, applies rules, validations, or computations (e.g., checking user permissions, hashing passwords, or aggregating data). Services don't know about HTTP or databases directly—they focus on the "what" of the business rules, making them reusable (e.g., for CLI tools or other APIs).

- **Handlers** (or Controllers): This is the presentation/HTTP layer. It handles incoming requests (via Echo), extracts parameters, calls services for logic, and formats responses (e.g., JSON). Handlers deal with web-specific concerns like status codes, errors, or middleware results but keep minimal logic to stay thin.

These layers communicate via interfaces for loose coupling (e.g., services depend on repository interfaces). In this structure, they're in `internal/repository/`, `internal/service/`, and `internal/handlers/`.
