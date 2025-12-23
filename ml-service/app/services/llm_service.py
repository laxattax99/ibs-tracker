import os
import json
import httpx
from typing import List, Optional
from app.models.schemas import ParsedFood, ParsedSymptom, Ingredient, TriggerData, SymptomLog

class LLMService:
    def __init__(self):
        self.use_ollama = os.getenv("USE_OLLAMA", "true").lower() == "true"
        self.ollama_url = os.getenv("OLLAMA_URL", "http://localhost:11434")
        self.ollama_model = os.getenv("OLLAMA_MODEL", "llama3.2:latest")
        
        # Fallback to OpenAI if available
        api_key = os.getenv("OPENAI_API_KEY")
        if not self.use_ollama and api_key:
            from openai import AsyncOpenAI
            self.client = AsyncOpenAI(api_key=api_key)
            self.model = "gpt-4o-mini"
        else:
            self.client = None
    
    async def _call_ollama(self, prompt: str, system_prompt: str) -> dict:
        """Call Ollama API for local LLM inference."""
        async with httpx.AsyncClient(timeout=60.0) as client:
            try:
                response = await client.post(
                    f"{self.ollama_url}/api/generate",
                    json={
                        "model": self.ollama_model,
                        "prompt": f"{system_prompt}\n\n{prompt}",
                        "stream": False,
                        "format": "json"
                    }
                )
                response.raise_for_status()
                result = response.json()
                return json.loads(result["response"])
            except Exception as e:
                print(f"Ollama error: {e}")
                raise
    
    async def parse_food_description(self, text: str) -> ParsedFood:
        """Parse natural language food description into structured data."""
        if not self.use_ollama and not self.client:
            return self._fallback_food_parsing(text)
        
        prompt = f"""Parse this food description into structured data:
"{text}"

Extract:
1. Clean description
2. All ingredients with their food category (dairy, gluten, meat, vegetable, fruit, grain, etc.)
3. Estimated amounts if mentioned
4. Meal type if clear (breakfast, lunch, dinner, snack)

IMPORTANT: Every ingredient MUST have both a "name" and a "category". Do not use null for these fields.

Return ONLY valid JSON in this exact format:
{{
    "description": "clean description",
    "ingredients": [
        {{"name": "ingredient name", "category": "food category", "amount": null, "unit": null}}
    ],
    "meal_type": "meal type or null",
    "confidence": 0.8
}}

Example for "pepperoni pizza":
{{
    "description": "pepperoni pizza",
    "ingredients": [
        {{"name": "pizza dough", "category": "gluten", "amount": null, "unit": null}},
        {{"name": "mozzarella cheese", "category": "dairy", "amount": null, "unit": null}},
        {{"name": "pepperoni", "category": "meat", "amount": null, "unit": null}},
        {{"name": "tomato sauce", "category": "vegetable", "amount": null, "unit": null}}
    ],
    "meal_type": "lunch",
    "confidence": 0.9
}}"""
        
        system_prompt = "You are a food analysis expert. Extract ingredients and categorize them accurately. Return ONLY valid JSON, no other text."
        
        try:
            if self.use_ollama:
                result = await self._call_ollama(prompt, system_prompt)
            else:
                response = await self.client.chat.completions.create(
                    model=self.model,
                    messages=[
                        {"role": "system", "content": system_prompt},
                        {"role": "user", "content": prompt}
                    ],
                    temperature=0.3,
                    response_format={"type": "json_object"}
                )
                result = json.loads(response.choices[0].message.content)
            
            # Filter out invalid ingredients (missing name or category)
            raw_ingredients = result.get("ingredients", [])
            valid_ingredients = []
            for ing in raw_ingredients:
                if isinstance(ing, dict) and ing.get("name") and ing.get("category"):
                    valid_ingredients.append(Ingredient(**ing))
            
            return ParsedFood(
                original_text=text,
                description=result.get("description", text),
                ingredients=valid_ingredients,
                meal_type=result.get("meal_type"),
                confidence=result.get("confidence", 0.8)
            )
        except Exception as e:
            print(f"LLM parsing error: {e}")
            return self._fallback_food_parsing(text)
    
    async def parse_symptom_description(self, text: str) -> ParsedSymptom:
        """Parse natural language symptom description into structured data."""
        if not self.use_ollama and not self.client:
            return self._fallback_symptom_parsing(text)
        
        prompt = f"""Parse this symptom description:
"{text}"

Extract:
1. Symptom type (pain, bloating, diarrhea, constipation, nausea, cramping, gas, etc.)
2. Severity (1-10 scale, estimate from description)
3. Location (upper_abdomen, lower_abdomen, left_side, right_side, general, etc.)
4. Duration in minutes if mentioned
5. Additional notes

Return ONLY valid JSON in this exact format:
{{
    "symptom_type": "type",
    "severity": 5,
    "location": "location or null",
    "duration": 60,
    "notes": "additional context",
    "confidence": 0.8
}}"""
        
        system_prompt = "You are a medical symptom analysis expert for IBS. Extract symptom details accurately. Return ONLY valid JSON, no other text."
        
        try:
            if self.use_ollama:
                result = await self._call_ollama(prompt, system_prompt)
            else:
                response = await self.client.chat.completions.create(
                    model=self.model,
                    messages=[
                        {"role": "system", "content": system_prompt},
                        {"role": "user", "content": prompt}
                    ],
                    temperature=0.3,
                    response_format={"type": "json_object"}
                )
                result = json.loads(response.choices[0].message.content)
            
            return ParsedSymptom(
                original_text=text,
                symptom_type=result.get("symptom_type", "unknown"),
                severity=min(10, max(1, result.get("severity", 5))),
                location=result.get("location"),
                duration=result.get("duration"),
                notes=result.get("notes", ""),
                confidence=result.get("confidence", 0.8)
            )
        except Exception as e:
            print(f"LLM parsing error: {e}")
            return self._fallback_symptom_parsing(text)
    
    async def extract_ingredients(self, food_description: str):
        """Extract just ingredients from food description."""
        parsed = await self.parse_food_description(food_description)
        return {
            "ingredients": [ing.dict() for ing in parsed.ingredients],
            "confidence": parsed.confidence
        }
    
    async def generate_insights(self, trigger_data: List[TriggerData], recent_symptoms: List[SymptomLog], user_context: Optional[str]):
        """Generate personalized insights and recommendations."""
        if not self.use_ollama and not self.client:
            return self._fallback_insights(trigger_data)
        
        top_triggers = sorted(trigger_data, key=lambda x: x.trigger_score, reverse=True)[:5]
        trigger_summary = "\\n".join([
            f"- {t.ingredient_name} ({t.ingredient_category}): {t.trigger_score:.0f}% trigger rate, avg severity {t.average_severity:.1f}, common symptom: {t.common_symptom_type}"
            for t in top_triggers
        ])
        
        symptom_summary = f"{len(recent_symptoms)} symptoms in recent period"
        
        prompt = f"""Based on this IBS trigger analysis, provide personalized insights and recommendations:

TOP TRIGGERS:
{trigger_summary}

RECENT SYMPTOMS:
{symptom_summary}

USER CONTEXT:
{user_context or "No additional context"}

Provide a JSON response with:
1. key_findings: 2-3 sentence summary
2. foods_to_avoid: array of 3 food names
3. safer_alternatives: array of 3 alternative foods
4. recommendations: array of 3-4 actionable items
5. pattern_observations: brief observation

Be empathetic, practical, and specific."""
        
        system_prompt = "You are a compassionate IBS dietary advisor. Provide practical, evidence-based recommendations. Return ONLY valid JSON."
        
        try:
            if self.use_ollama:
                result = await self._call_ollama(prompt, system_prompt)
            else:
                response = await self.client.chat.completions.create(
                    model=self.model,
                    messages=[
                        {"role": "system", "content": system_prompt},
                        {"role": "user", "content": prompt}
                    ],
                    temperature=0.7,
                    response_format={"type": "json_object"}
                )
                result = json.loads(response.choices[0].message.content)
            
            return result
        except Exception as e:
            print(f"Insight generation error: {e}")
            return self._fallback_insights(trigger_data)
    
    async def explain_triggers(self, trigger_data: list):
        """Explain trigger analysis in plain language."""
        if not trigger_data:
            return {"explanation": "No trigger data available for analysis."}
        
        summary = ", ".join([f"{t['ingredient_name']} ({t['trigger_score']:.0f}%)" for t in trigger_data[:3]])
        
        return {
            "explanation": f"Your top triggers are {summary}. These ingredients showed strong correlations with symptoms.",
            "recommendation": "Consider eliminating or reducing these foods to see if symptoms improve."
        }
    
    async def suggest_alternatives(self, ingredient_name: str, category: str):
        """Suggest alternatives for trigger ingredients."""
        if not self.use_ollama and not self.client:
            return self._fallback_alternatives(category)
        
        prompt = f"""Suggest 3-5 alternatives for {ingredient_name} ({category}) that are typically better tolerated by people with IBS.

Return ONLY valid JSON in this format:
{{
    "alternatives": [
        {{"name": "alternative", "reason": "why it's better", "category": "food category"}}
    ]
}}"""
        
        system_prompt = "You are an IBS dietary expert. Suggest practical alternatives. Return ONLY valid JSON."
        
        try:
            if self.use_ollama:
                result = await self._call_ollama(prompt, system_prompt)
            else:
                response = await self.client.chat.completions.create(
                    model=self.model,
                    messages=[
                        {"role": "system", "content": system_prompt},
                        {"role": "user", "content": prompt}
                    ],
                    temperature=0.7,
                    response_format={"type": "json_object"}
                )
                result = json.loads(response.choices[0].message.content)
            
            return result
        except Exception as e:
            print(f"Alternative suggestion error: {e}")
            return self._fallback_alternatives(category)
    
    # Fallback methods for when LLM is not available
    def _fallback_food_parsing(self, text: str) -> ParsedFood:
        """Simple fallback parsing without LLM."""
        return ParsedFood(
            original_text=text,
            description=text,
            ingredients=[],
            meal_type=None,
            confidence=0.3
        )
    
    def _fallback_symptom_parsing(self, text: str) -> ParsedSymptom:
        """Simple fallback parsing without LLM."""
        severity = 5
        if any(word in text.lower() for word in ["severe", "terrible", "unbearable"]):
            severity = 9
        elif any(word in text.lower() for word in ["mild", "slight", "minor"]):
            severity = 3
        
        return ParsedSymptom(
            original_text=text,
            symptom_type="unknown",
            severity=severity,
            location=None,
            duration=None,
            notes=text,
            confidence=0.3
        )
    
    def _fallback_insights(self, trigger_data: List[TriggerData]):
        """Basic insights without LLM."""
        if not trigger_data:
            return {"message": "Insufficient data for insights"}
        
        top_trigger = max(trigger_data, key=lambda x: x.trigger_score)
        
        return {
            "key_findings": f"{top_trigger.ingredient_name} shows the highest trigger rate at {top_trigger.trigger_score:.0f}%",
            "foods_to_avoid": [top_trigger.ingredient_name],
            "recommendations": ["Track your symptoms consistently", "Consider an elimination diet"],
            "note": "Enhanced insights available with LLM integration"
        }
    
    def _fallback_alternatives(self, category: str):
        """Basic alternatives without LLM."""
        alternatives_map = {
            "dairy": ["almond milk", "oat milk", "lactose-free products"],
            "gluten": ["rice", "quinoa", "gluten-free bread"],
            "meat": ["tofu", "fish", "eggs"]
        }
        
        return {
            "alternatives": [{"name": alt, "reason": "Generally well tolerated", "category": category} 
                           for alt in alternatives_map.get(category, ["consult dietitian"])]
        }
