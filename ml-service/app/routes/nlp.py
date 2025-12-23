from fastapi import APIRouter, HTTPException, Query
from app.models.schemas import ParsedFood, ParsedSymptom
from app.services.llm_service import LLMService

router = APIRouter()
llm_service = LLMService()

@router.post("/parse-food", response_model=ParsedFood)
async def parse_food(text: str = Query(..., description="Food description text")):
    try:
        result = await llm_service.parse_food_description(text)
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))

@router.post("/parse-symptom", response_model=ParsedSymptom)
async def parse_symptom(text: str = Query(..., description="Symptom description text")):
    try:
        result = await llm_service.parse_symptom_description(text)
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))

@router.post("/extract-ingredients", response_model=dict)
async def extract_ingredients(food_description: str = Query(..., description="Food description")):
    try:
        result = await llm_service.extract_ingredients(food_description)
        return result
    except Exception as e:
        raise HTTPException(status_code=500, detail=str(e))
