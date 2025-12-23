# IBS Tracker

Full-stack IBS tracking application with ML/LLM analysis capabilities.

## Features

- 🍽️ **Natural Language Food Logging** - "Had pizza with extra cheese" → Auto-extracts ingredients
- 😷 **Smart Symptom Tracking** - "Severe cramping for 2 hours" → Auto-extracts severity, duration, location
- 📊 **ML-Powered Insights** - Pattern detection, trigger analysis, personalized recommendations
- 🤖 **Local LLM** - Uses your Ollama (llama3.2) - no API costs, privacy-friendly
- 📱 **Web Interface** - React Native running in browser

## Quick Start

### Prerequisites

1. Docker & Docker Compose
2. Ollama running locally with llama3.2 model:
   ```bash
   ollama serve
   ollama pull llama3.2:latest
   ```

### Start the App

```bash
# One command starts everything
docker compose up --build
```

### Access the App

Open http://localhost:19006 in your browser

## Architecture

```
┌─────────────────┐
│  React Native   │ (Port 19006)
│   Web Frontend  │
└────────┬────────┘
         │
         ↓
┌─────────────────┐      ┌──────────────────┐
│   Go Backend    │←────→│   PostgreSQL     │
│   Port 8080     │      │   Port 5432      │
└────────┬────────┘      └──────────────────┘
         │
         ↓
┌─────────────────┐      ┌──────────────────┐
│ Python ML/LLM   │←────→│  Ollama (host)   │
│   Port 8001     │      │   Port 11434     │
└─────────────────┘      └──────────────────┘
```

## What Runs in Docker

- ✅ PostgreSQL Database
- ✅ Go Backend API  
- ✅ Python ML Service
- ✅ React Native Web Frontend

**Note**: Ollama runs on your host machine (not in Docker) for better performance and model sharing.

## Commands

```bash
# Start all services
docker compose up

# Start in background
docker compose up -d

# Stop all services
docker compose down

# View logs
docker compose logs -f

# Rebuild after code changes
docker compose up --build

# Reset everything (including database)
docker compose down -v
docker compose up --build
```

## API Endpoints

### Backend (Go) - http://localhost:8080
- Health: `GET /health`
- Foods: `POST|GET|PUT|DELETE /api/v1/foods`
- Symptoms: `POST|GET|PUT|DELETE /api/v1/symptoms`
- Analysis: `GET /api/v1/analysis/triggers`
- Correlations: `GET /api/v1/analysis/correlations`

### ML Service (Python) - http://localhost:8001
- Parse Food: `POST /api/v1/nlp/parse-food?text=<description>`
- Parse Symptom: `POST /api/v1/nlp/parse-symptom?text=<description>`
- Patterns: `POST /api/v1/analyze/patterns`
- Risk Prediction: `POST /api/v1/analyze/predict-risk`
- Insights: `POST /api/v1/insights/generate`

## Technology Stack

- **Backend**: Go 1.21 + Gorilla Mux + PostgreSQL
- **ML/LLM**: Python 3.11 + FastAPI + Ollama (llama3.2)
- **Frontend**: React Native + Expo (Web)
- **ML Libraries**: scikit-learn, pandas, numpy
- **Containerization**: Docker + Docker Compose

## Project Structure

```
ibs-tracker/
├── cmd/api/              # Go backend entry point
├── internal/             # Go backend code
│   ├── api/             # API handlers
│   ├── database/        # Database queries
│   └── models/          # Data models
├── ml-service/           # Python ML/LLM service
│   ├── Dockerfile
│   └── app/
│       ├── routes/      # FastAPI routes
│       ├── services/    # ML & LLM logic
│       └── models/      # Pydantic schemas
├── frontend/             # React Native app
│   ├── Dockerfile
│   └── src/
│       ├── screens/     # App screens
│       └── services/    # API client
├── migrations/           # Database migrations
├── Dockerfile.backend    # Go backend Dockerfile
└── docker-compose.yml    # Orchestration
```

## How It Works

1. **User logs food**: "Had a large pepperoni pizza"
2. **ML Service** calls **Ollama** to parse → Extract: pepperoni (meat), dough (gluten), cheese (dairy)
3. **Go Backend** saves to **PostgreSQL**
4. **ML Service** analyzes patterns → Detects cheese as potential trigger
5. **Frontend** displays insights → "Cheese triggers symptoms 75% of the time"

## Troubleshooting

### Ollama connection issues
```bash
# Make sure Ollama is running
ollama list

# Check if model is available
ollama pull llama3.2:latest
```

### Port conflicts
If ports 8080, 8001, 5432, or 19006 are in use, change them in `docker-compose.yml`

### Database connection errors
```bash
# Reset database
docker compose down -v
docker compose up --build
```

### Slow ML responses
Ollama LLM calls can take 5-10 seconds on first request. Subsequent requests are faster.

### Rebuild everything
```bash
docker compose down -v
docker compose build --no-cache
docker compose up
```

## Development

To modify the app:

1. Make code changes
2. Rebuild affected service: `docker compose up --build <service-name>`
3. Test changes

Services: `backend`, `ml-service`, `frontend`, `postgres`

## License

MIT License
