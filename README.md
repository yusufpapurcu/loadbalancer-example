# Simple Load Balancer in Go

A simple HTTP load balancer that distributes incoming requests across multiple backend servers using a round-robin algorithm.

## Features

- Round-robin request distribution
- Thread-safe operation
- Simple reverse proxy implementation
- Environment-based configuration
- Docker support with docker-compose

## Project Structure

- `main.go` - Load balancer implementation
- `server.go` - Simple HTTP server for testing
- `Dockerfile.loadbalancer` - Dockerfile for the load balancer
- `Dockerfile.server` - Dockerfile for the backend server
- `docker-compose.yml` - Complete setup with load balancer and 3 backend servers

## Quick Start with Docker

The easiest way to see the load balancer in action:

```bash
docker-compose up --build
```

This will start:
- 3 backend servers (server1, server2, server3)
- 1 load balancer on port 8080

Test it:
```bash
curl http://localhost:8080
```

Each request will be distributed to a different server in round-robin fashion.

## Running Locally

### Option 1: Using the test server

Start multiple backend servers in separate terminals:

```bash
# Terminal 1
PORT=8081 SERVER_ID=server-1 go run server.go

# Terminal 2
PORT=8082 SERVER_ID=server-2 go run server.go

# Terminal 3
PORT=8083 SERVER_ID=server-3 go run server.go
```

Then start the load balancer:
```bash
go run main.go
```

### Option 2: Custom backend servers

If you have your own backend servers, configure the load balancer:

```bash
BACKEND_SERVERS=http://localhost:8081,http://localhost:8082,http://localhost:8083 go run main.go
```

## Configuration

### Load Balancer Environment Variables

- `PORT` - Port to listen on (default: 8080)
- `BACKEND_SERVERS` - Comma-separated list of backend server URLs

Example:
```bash
PORT=9000 BACKEND_SERVERS=http://server1:8080,http://server2:8080 go run main.go
```

### Backend Server Environment Variables

- `PORT` - Port to listen on (default: 8081)
- `SERVER_ID` - Identifier for the server (default: port number)

## API Endpoints

### Backend Server

- `GET /` - Returns JSON with server information
- `GET /health` - Health check endpoint

Example response from backend server:
```json
{
  "message": "Hello from server server-1!",
  "server_id": "server-1",
  "timestamp": "2025-11-02T10:32:00Z",
  "port": "8080"
}
```

## Testing

Send multiple requests to see round-robin distribution:

```bash
for i in {1..9}; do curl http://localhost:8080; echo ""; done
```

You should see responses from different servers in rotation.

## Docker Commands

Build and start:
```bash
docker-compose up --build
```

Run in background:
```bash
docker-compose up -d
```

View logs:
```bash
docker-compose logs -f
```

Stop:
```bash
docker-compose down
```
