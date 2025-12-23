# Python ML/LLM Service

Machine learning and natural language processing service for IBS trigger analysis.

## Setup

1. Create virtual environment:
```bash
python3 -m venv venv
source venv/bin/activate  # On Windows: venv\Scripts\activate
```

2. Install dependencies:
```bash
pip install -r requirements.txt
```

3. Set up environment variables:
```bash
cp .env.example .env
# Edit .env and add your OpenAI API key (optional - works without it in fallback mode)
```

4. Run the service:
```bash
uvicorn app.main:app --reload --port 8001
```

## API Endpoints

### Analysis (ML)
- `POST /api/v1/analyze/patterns` - Analyze temporal patterns between food and symptoms
- `POST /api/v1/analyze/predict-risk` - Predict symptom risk based on recent food intake  
- `POST /api/v1/analyze/cluster-ingredients` - Cluster similar trigger ingredients

### NLP (LLM)
- `POST /api/v1/nlp/parse-food?text=<description>` - Parse natural language food descriptions
- `POST /api/v1/nlp/parse-symptom?text=<description>` - Parse symptom descriptions
- `POST /api/v1/nlp/extract-ingredients?food_description=<text>` - Extract ingredients from text

### Insights (LLM)
- `POST /api/v1/insights/generate` - Generate personalized dietary insights
- `POST /api/v1/insights/explain-triggers` - Explain trigger analysis in plain language
- `POST /api/v1/insights/suggest-alternatives?ingredient_name=X&category=Y` - Suggest food alternatives

## Features

### ML Capabilities
- **Pattern Detection**: Finds temporal correlations between foods and symptoms
- **Risk Prediction**: Predicts likelihood of symptoms based on recent meals
- **Clustering**: Groups similar trigger foods using K-means
- **Time Analysis**: Identifies peak symptom hours and onset patterns

### LLM Capabilities (with OpenAI API key)
- **Natural Language Parsing**: Extracts structured data from text descriptions
- **Ingredient Extraction**: Identifies foods and categorizes them
- **Personalized Insights**: Generates human-readable dietary recommendations
- **Alternative Suggestions**: Recommends substitute foods for triggers

### Fallback Mode
Works without LLM integration - provides basic parsing and analysis using heuristics.

## Example Usage

### Parse Food Description
```bash
curl -X POST "http://localhost:8001/api/v1/nlp/parse-food?text=Had%20a%20large%20pizza%20with%20extra%20cheese"
```

### Analyze Patterns
```bash
curl -X POST "http://localhost:8001/api/v1/analyze/patterns" \
  -H "Content-Type: application/json" \
  -d '{"food_logs": [...], "symptom_logs": [...], "time_window_hours": 48}'
```

## API Documentation

Visit http://localhost:8001/docs for interactive Swagger documentation.
