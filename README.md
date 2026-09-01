# DatabaseLogThingworx

A lightweight Go HTTP server that parses ThingWorx `DatabaseLog.log` files and exposes the entries through a REST API. It reads the log file on each request, parses structured log lines (timestamp, level, origin, user, etc.), and returns the results as JSON — with optional filtering by username, sorting, and pagination.

## How to Use

### Prerequisites

- **Go 1.25+** installed ([https://go.dev/dl/](https://go.dev/dl/))

### Running the Server

1. Clone this repository.
2. Make sure the `LOG_FILE_PATH` environment variable points to your ThingWorx log file (see [Configuration](#configuration) below).
3. Build and run:

```bash
go build -o dblogapi.exe .
./dblogapi.exe
```

The server starts on **port 5555**. You should see:

```
Starting server on port :5555
```

## API Usage

### Endpoints

| Method | Path              | Description                                      |
|--------|-------------------|--------------------------------------------------|
| `GET`  | `/logs/`          | Returns all parsed log entries                   |
| `GET`  | `/logs/{username}`| Returns log entries filtered by ThingWorx username (case-insensitive) |
| `GET`  | `/health`         | Health check — returns `200 OK`                  |

### Query Parameters

| Parameter | Type   | Default | Description                                                        |
|-----------|--------|---------|--------------------------------------------------------------------|
| `limit`   | int    | `100`   | Maximum number of log entries to return (takes the most recent N)  |
| `sort`    | string | `false` | `"true"` returns entries in ascending chronological order; `"false"` (default) returns newest first |

The **username** is extracted from the URL path (`/logs/jdoe`), not from a query parameter.

### Example Requests

Get the most recent 10 log entries:

```bash
curl http://localhost:5555/logs/?limit=10
```

Get log entries for a specific ThingWorx user, sorted ascending:

```bash
curl "http://localhost:5555/logs/jdoe?sort=true&limit=50"
```

Health check:

```bash
curl http://localhost:5555/health
```

### Example Response

```json
{
  "logs": [
    {
      "timestamp": "2024-01-15 09:23:45.123",
      "level": "INFO",
      "origin": "PersistenceProvider",
      "info": "",
      "user": "jdoe",
      "session": "S12345",
      "project": "MyProject",
      "thread": "main",
      "message": "Database operation completed successfully."
    }
  ]
}
```

## Configuration

The server uses a `.env` file in the project root to locate the ThingWorx log file.

| Variable        | Required | Description                                                                 |
|-----------------|----------|-----------------------------------------------------------------------------|
| `LOG_FILE_PATH` | No*      | Absolute path to the ThingWorx `DatabaseLog.log` file                       |

*\*If `LOG_FILE_PATH` is not set, the server falls back to the default Windows path:*
`C:\ThingWorxFoundation\ThingworxStorage\logs\DatabaseLog.log`

### `.env` Example

```env
LOG_FILE_PATH=C:\ThingWorxFoundation\ThingworxStorage\logs\DatabaseLog.log
```

> **Note:** The `.env` file is already included in `.gitignore` so credentials and local paths are not committed to version control.

You can also set the environment variable directly instead of using a `.env` file:

```bash
# Windows (PowerShell)
$env:LOG_FILE_PATH="D:\CustomPath\logs\DatabaseLog.log"
.\dblogapi.exe

# Linux / macOS
LOG_FILE_PATH=/var/log/thingworx/DatabaseLog.log ./dblogapi
```

## Project Structure

```
DatabaseLogThingworx/
├── .env              # Local environment configuration (not committed)
├── .gitignore        # Git ignore rules
├── go.mod            # Go module definition (module: dblogapi)
├── main.go           # Entry point — HTTP server setup and health endpoint
├── getLogs/
│   └── getLogs.go    # Log parsing, filtering, sorting, and API handler
└── README.md         # This file
```

### Key Files

| File            | Purpose                                                                      |
|-----------------|------------------------------------------------------------------------------|
| `main.go`       | Defines the `/health` and `/logs/` route handlers and starts the HTTP server on port `5555`. |
| `getLogs/getLogs.go` | Contains the `LogEntry` struct, regex-based log parser, and the `GetDBLogs` handler that reads, parses, filters, sorts, and returns log data as JSON. |
