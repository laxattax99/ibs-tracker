# IBS Tracker - System Architecture

## Overview
Full-stack IBS tracking application with ML/LLM analysis capabilities.

## Technology Stack

### Backend - Go (Port 8080)
- **Framework**: Gorilla Mux
- **Database**: PostgreSQL (Docker container)
- **Responsibilities**:
  - CRUD operations for food logs and symptom logs
  - User management (TODO)
  - Basic statistical analysis (SQL-based)
  - RESTful API endpoints

### ML/LLM Service - Python (Port 8001)
- **Framework**: FastAPI
- **ML Libraries**: scikit-learn, pandas, numpy
- **LLM**: Ollama (llama3.2:latest) - Local, no API costs
- **Responsibilities**:
  - Pattern detection and temporal analysis
  - K-means clustering of trigger foods
  - Risk prediction
  - Natural language processing (food/symptom parsing)
  - Personalized insights generation

### Frontend - React Native (TODO)
- Cross-platform mobile app (iOS + Android)
- Will communicate with Go backend

## Data Flow

```
User Input (Natural Language)
      ↓
[React Native App]
      ↓
[Go Backend API] ← CRUD, Auth, Basic Analysis
      ↓
[PostgreSQL] ← Structured Data Storage
      ↓
[Go Backend] → [Python ML Service] ← Advanced Analysis
      ↓                    ↓
    JSON              ML Predictions
                      LLM Insights
                      Pattern Detection
      ↓
[React Native App]
      ↓
User sees insights
```

## API Endpoints

### Go Backend (http://localhost:8080)
- Health: `GET /health`
- Foods: `POST|GET|PUT|DELETE /api/v1/foods`
- Symptoms: `POST|GET|PUT|DELETE /api/v1/symptoms`
- Analysis: `GET /api/v1/analysis/triggers`
- Analysis: `GET /api/v1/analysis/correlations`

### Python ML Service (http://localhost:8001)
- Health: `GET /health`
- ML Analysis:
  - `POST /api/v1/analyze/patterns` - Temporal pattern detection
  - `POST /api/v1/analyze/predict-risk` - Symptom risk prediction
  - `POST /api/v1/analyze/cluster-ingredients` - Trigger clustering
- NLP (via Ollama):
  - `POST /api/v1/nlp/parse-food` - Food description → structured data
  - `POST /api/v1/nlp/parse-symptom` - Symptom text → structured data
  - `POST /api/v1/nlp/extract-ingredients` - Extract ingredients
- Insights (via Ollama):
  - `POST /api/v1/insights/generate` - Personalized recommendations
  - `POST /api/v1/insights/explain-triggers` - Human-readable explanations
  - `POST /api/v1/insights/suggest-alternatives` - Food alternatives

## Database Schema

### Tables
- **users** - User accounts (email, password, name)
- **food_logs** - Meal entries (timestamp, meal_type, description, notes)
- **ingredients** - Food items per meal (name, category, amount, unit)
- **symptom_logs** - IBS symptoms (timestamp, type, severity, location, duration, notes)

### Relationships
- food_logs → ingredients (one-to-many)
- users → food_logs (one-to-many)
- users → symptom_logs (one-to-many)

## ML Algorithms

### 1. K-Means Clustering
- **Purpose**: Group similar trigger foods
- **Features**: trigger_score, average_severity, total_occurrences
- **Output**: High/Medium/Low risk clusters

### 2. Temporal Correlation Analysis
- **Purpose**: Find time-based patterns
- **Method**: Pandas time-series analysis
- **Output**: Average symptom onset time per food

### 3. Statistical Risk Prediction
- **Purpose**: Predict symptom likelihood
- **Method**: Historical frequency analysis
- **Output**: Risk percentage per symptom type

### 4. Time-of-Day Analysis
- **Purpose**: Identify peak symptom hours
- **Method**: Pandas value_counts on hour
- **Output**: Hour distribution of symptoms

## LLM Integration (Ollama)

### Model: llama3.2:latest
- **Local deployment** - No API costs
- **JSON mode** - Structured output
- **Temperature**: 0.3 for parsing, 0.7 for insights

### Use Cases
1. **Food Parsing**: "Had pizza" → {wheat, cheese, tomato}
2. **Symptom Parsing**: "Bad cramping" → {type: cramping, severity: 7}
3. **Insights**: Generate personalized dietary advice
4. **Alternatives**: Suggest substitutes for triggers

## Deployment

### Development
```bash
# Start PostgreSQL
docker compose up -d

# Start Go backend
go run cmd/api/main.go

# Start Python ML service
cd ml-service
source venv/bin/activate
uvicorn app.main:app --reload --port 8001

# Ollama (separate terminal)
ollama serve
ollama pull llama3.2:latest
```

### Production (TODO)
- Docker containers for all services
- Kubernetes or Docker Compose orchestration
- Environment-based configuration
- HTTPS/TLS termination
- Rate limiting
- Monitoring/logging

## Security (TODO)
- JWT authentication
- Password hashing (bcrypt)
- API rate limiting
- Input validation
- SQL injection prevention (using parameterized queries)
- CORS configuration

## Future Enhancements
- [ ] User authentication system
- [ ] Data export (PDF reports, CSV)
- [ ] Multi-user support with data privacy
- [ ] Advanced ML models (LSTM for time series)
- [ ] Food database integration
- [ ] Barcode scanning
- [ ] Voice input
- [ ] Wearable integration (track heart rate, sleep)
- [ ] Social features (anonymous community insights)
- [ ] Dietitian dashboard
