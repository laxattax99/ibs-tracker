from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from app.routes import analysis, nlp, insights

app = FastAPI(
    title="IBS Tracker ML/LLM Service",
    description="Machine learning and natural language processing for IBS trigger analysis",
    version="1.0.0"
)

# CORS middleware
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# Include routers
app.include_router(analysis.router, prefix="/api/v1/analyze", tags=["Analysis"])
app.include_router(nlp.router, prefix="/api/v1/nlp", tags=["NLP"])
app.include_router(insights.router, prefix="/api/v1/insights", tags=["Insights"])

@app.get("/")
async def root():
    return {"message": "IBS Tracker ML/LLM Service", "status": "healthy"}

@app.get("/health")
async def health():
    return {"status": "healthy"}
