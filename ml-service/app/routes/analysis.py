from fastapi import APIRouter, HTTPException
from app.models.schemas import PatternAnalysisRequest, TriggerData
from app.services.ml_service import MLService
from typing import List

router = APIRouter()
ml_service = MLService()

@router.post("/patterns", response_model=dict)
async def analyze_patterns(request: PatternAnalysisRequest):
    try:
        result = ml_service.analyze_patterns(
            request.food_logs,
            request.symptom_logs,
            request.time_window_hours
        )
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))

@router.post("/predict-risk", response_model=dict)
async def predict_risk(request: PatternAnalysisRequest):
    try:
        result = ml_service.predict_symptom_risk(
            request.food_logs,
            request.symptom_logs
        )
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))

@router.post("/cluster-ingredients", response_model=dict)
async def cluster_ingredients(triggers: List[TriggerData]):
    try:
        result = ml_service.cluster_triggers(triggers)
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))
