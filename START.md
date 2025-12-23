# Quick Start Guide

## Prerequisites

1. **Docker & Docker Compose** installed
2. **Ollama running locally** with llama3.2:latest model

   ```bash
   # Make sure Ollama is running
   ollama serve
   
   # Make sure you have the model
   ollama pull llama3.2:latest
   ```

## Start Everything

```bash
# From the ibs-tracker directory
docker compose up --build
```

That's it! Wait for all services to start (about 1-2 minutes).

## Access the App

Open your browser to: **http://localhost:19006**

## What's Running

- ✅ **PostgreSQL Database** - Port 5432
- ✅ **Go Backend API** - Port 8080
- ✅ **Python ML Service** - Port 8001 (connects to your Ollama)
- ✅ **React Native Web** - Port 19006

## Check if Everything is Working

```bash
# Check all containers are running
docker compose ps

# Should see:
# - ibs-tracker-db (postgres)
# - ibs-tracker-backend (go)
# - ibs-tracker-ml (python)
# - ibs-tracker-frontend (react native)
```

## Test the APIs

```bash
# Test Go backend
curl http://localhost:8080/health

# Test ML service
curl http://localhost:8001/health

# Test food parsing (uses Ollama)
curl -X POST "http://localhost:8001/api/v1/nlp/parse-food?text=Had%20a%20pizza"
```

## Stop Everything

```bash
docker compose down
```

## View Logs

```bash
# All services
docker compose logs -f

# Specific service
docker compose logs -f backend
docker compose logs -f ml-service
docker compose logs -f frontend
```

## Troubleshooting

### ML Service can't connect to Ollama
- Make sure Ollama is running: `ollama list`
- The ML service connects via `host.docker.internal:11434`

### Frontend can't connect to backend
- Check if all containers are running: `docker compose ps`
- Make sure ports aren't already in use

### Database issues
```bash
# Reset database
docker compose down -v
docker compose up --build
```

### Rebuild from scratch
```bash
docker compose down -v
docker compose build --no-cache
docker compose up
```

## Development

To rebuild a specific service after code changes:

```bash
# Backend changes
docker compose up --build backend

# ML service changes
docker compose up --build ml-service

# Frontend changes
docker compose up --build frontend
```
