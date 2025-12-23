from fastapi import APIRouter, HTTPException, Query, Body
from app.models.schemas import InsightRequest
from app.services.llm_service import LLMService
from typing import List

router = APIRouter()
llm_service = LLMService()

@router.post("/generate", response_model=dict)
async def generate_insights(request: InsightRequest):
    try:
        result = await llm_service.generate_insights(
            request.trigger_data,
            request.recent_symptoms,
            request.user_context
        )
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))

@router.post("/explain-triggers", response_model=dict)
async def explain_triggers(trigger_data: List[dict] = Body(...)):
    try:
        result = await llm_service.explain_triggers(trigger_data)
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))

@router.post("/suggest-alternatives", response_model=dict)
async def suggest_alternatives(
    ingredient_name: str = Query(...),
    category: str = Query(...)
):
    try:
        result = await llm_service.suggest_alternatives(ingredient_name, category)
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))
