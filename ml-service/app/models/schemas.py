from pydantic import BaseModel
from typing import List, Optional
from datetime import datetime

class Ingredient(BaseModel):
    name: str
    category: str
    amount: Optional[float] = None
    unit: Optional[str] = None

class FoodLog(BaseModel):
    id: str
    timestamp: datetime
    meal_type: str
    description: str
    ingredients: List[Ingredient]
    notes: Optional[str] = None

class SymptomLog(BaseModel):
    id: str
    timestamp: datetime
    symptom_type: str
    severity: int
    location: Optional[str] = None
    duration: Optional[int] = None
    notes: Optional[str] = None

class TriggerData(BaseModel):
    ingredient_name: str
    ingredient_category: str
    total_occurrences: int
    symptoms_following: int
    trigger_score: float
    average_severity: float
    common_symptom_type: str

class PatternAnalysisRequest(BaseModel):
    food_logs: List[FoodLog]
    symptom_logs: List[SymptomLog]
    time_window_hours: int = 48

class ParsedFood(BaseModel):
    original_text: str
    description: str
    ingredients: List[Ingredient]
    meal_type: Optional[str] = None
    confidence: float

class ParsedSymptom(BaseModel):
    original_text: str
    symptom_type: str
    severity: int
    location: Optional[str] = None
    duration: Optional[int] = None
    notes: str
    confidence: float

class InsightRequest(BaseModel):
    trigger_data: List[TriggerData]
    recent_symptoms: List[SymptomLog]
    user_context: Optional[str] = None
