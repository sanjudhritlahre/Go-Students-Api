# Students API — Go

Impressive, minimal Students API written in Go — a small, well-structured service showcasing Go backend skills: configuration management, HTTP handlers, input validation, and persistent storage with SQLite.

**Tech Stack:**
- **Language:** Go
- **Database:** SQLite (embedded)
- **Key libraries:** cleanenv, go-playground/validator, mattn/go-sqlite3

**Project Overview**
This repository implements a simple Students API that supports creating students and fetching student records. It demonstrates pragmatic Go practices: clear package structure, dependency wiring, data validation, and simple persistence.

Core packages and entrypoint:
- [cmd/students-api/main.go](cmd/students-api/main.go#L1-L200)
- [internal/http/handlers/student/student.go](internal/http/handlers/student/student.go#L1-L200)
- [internal/storage/sqlite/sqlite.go](internal/storage/sqlite/sqlite.go#L1-L200)
- [internal/config/config.go](internal/config/config.go#L1-L200)
- [config/local.yaml](config/local.yaml#L1-L20)

Features
- Create a student (name, email, age) and return the new id.
- Retrieve all students.
- Retrieve a single student by id.
- Simple SQLite-backed persistence with automatic table creation.

Requirements
- Go 1.20+ (or recent stable release)
- `CGO_ENABLED=1` for `mattn/go-sqlite3` on some platforms (Windows/MSVC builds may require MinGW or similar).

Quick Setup
1. Open a terminal in the repository root.
2. Ensure the config file exists at `config/local.yaml` or create your own YAML with the same fields.
3. Run with an explicit config path (recommended):

```powershell
go run ./cmd/students-api -config config/local.yaml
```

Or set the `CONFIG_PATH` environment variable and run:

```powershell
$Env:CONFIG_PATH = 'config/local.yaml'
go run ./cmd/students-api
```

The server will listen on the address defined in the config (default `localhost:8082`) and will create the SQLite file at the configured `storage_path` (default `storage/storage.db`).

API Endpoints (examples)
- Create student — POST /api/students

```bash
curl -X POST http://localhost:8082/api/students \
  -H "Content-Type: application/json" \
  -d '{"name":"Alice","email":"alice@example.com","age":21}'
```

Response (201 Created):
```json
{"id": 1}
```

- List students — GET /api/students

```bash
curl http://localhost:8082/api/students
```

- Get student by id — GET /api/students/{id}

```bash
curl http://localhost:8082/api/students/1
```

Notes & Implementation Details
- Configuration is loaded by `internal/config` and requires either the `-config` flag or the `CONFIG_PATH` environment variable. See [internal/config/config.go](internal/config/config.go#L1-L200).
- The SQLite storage implementation ([internal/storage/sqlite/sqlite.go](internal/storage/sqlite/sqlite.go#L1-L200)) automatically creates the `students` table.
- Request validation uses `github.com/go-playground/validator/v10` and the `Student` model is defined in [internal/types/types.go](internal/types/types.go#L1-L60).
- Responses follow a small JSON wrapper for errors via [internal/utils/response/response.go](internal/utils/response/response.go#L1-L200).

Skills Showcased
- Building HTTP services with Go's `net/http`.
- Structuring a small Go project with clear package responsibilities.
- Configuration via YAML and `cleanenv`.
- Input validation with `validator`.
- SQLite persistence and SQL usage.

Next steps (suggestions)
- Add unit and integration tests for handlers and storage.
- Add Dockerfile for containerized runs.
- Add graceful routing and improved URL parameter parsing (currently the router wiring is minimal).

Enjoy exploring the code — feel free to ask me to add tests or containerize this service.
