import numpy as np
import pandas as pd
from sklearn.cluster import KMeans
from sklearn.preprocessing import StandardScaler
from collections import defaultdict
from datetime import datetime, timedelta
from typing import List
from app.models.schemas import FoodLog, SymptomLog, TriggerData

class MLService:
    def __init__(self):
        self.scaler = StandardScaler()
    
    def analyze_patterns(self, food_logs: List[FoodLog], symptom_logs: List[SymptomLog], time_window_hours: int):
        if not food_logs or not symptom_logs:
            return {
                "patterns_found": [],
                "temporal_analysis": {},
                "message": "Insufficient data for pattern analysis"
            }
        
        food_df = pd.DataFrame([{
            'timestamp': f.timestamp,
            'ingredients': [i.name for i in f.ingredients],
            'categories': [i.category for i in f.ingredients]
        } for f in food_logs])
        
        symptom_df = pd.DataFrame([{
            'timestamp': s.timestamp,
            'type': s.symptom_type,
            'severity': s.severity
        } for s in symptom_logs])
        
        patterns = self._find_temporal_patterns(food_df, symptom_df, time_window_hours)
        time_analysis = self._analyze_time_of_day(symptom_df)
        severity_trends = self._analyze_severity_trends(symptom_df)
        
        return {
            "patterns_found": patterns,
            "temporal_analysis": time_analysis,
            "severity_trends": severity_trends,
            "total_food_logs": len(food_logs),
            "total_symptom_logs": len(symptom_logs)
        }
    
    def predict_symptom_risk(self, food_logs: List[FoodLog], symptom_logs: List[SymptomLog]):
        if not food_logs or not symptom_logs:
            return {"risk_scores": {}, "message": "Insufficient data"}
        
        recent_cutoff = datetime.now() - timedelta(hours=48)
        recent_foods = [f for f in food_logs if f.timestamp >= recent_cutoff]
        
        if not recent_foods:
            return {"risk_scores": {}, "message": "No recent food intake"}
        
        risk_scores = {}
        ingredient_symptom_map = self._build_ingredient_symptom_map(food_logs, symptom_logs)
        
        for food in recent_foods:
            for ingredient in food.ingredients:
                if ingredient.name in ingredient_symptom_map:
                    symptom_data = ingredient_symptom_map[ingredient.name]
                    for symptom_type, data in symptom_data.items():
                        if symptom_type not in risk_scores:
                            risk_scores[symptom_type] = {
                                "risk_percentage": 0,
                                "average_severity": 0,
                                "contributing_ingredients": []
                            }
                        
                        risk_scores[symptom_type]["risk_percentage"] += data["frequency"]
                        risk_scores[symptom_type]["average_severity"] = max(
                            risk_scores[symptom_type]["average_severity"],
                            data["avg_severity"]
                        )
                        risk_scores[symptom_type]["contributing_ingredients"].append(ingredient.name)
        
        return {
            "risk_scores": risk_scores,
            "recent_foods_analyzed": len(recent_foods),
            "time_window": "48 hours"
        }
    
    def cluster_triggers(self, triggers: List[TriggerData]):
        if len(triggers) < 3:
            return {"clusters": [], "message": "Need at least 3 triggers for clustering"}
        
        features = np.array([
            [t.trigger_score, t.average_severity, t.total_occurrences]
            for t in triggers
        ])
        
        scaled_features = self.scaler.fit_transform(features)
        n_clusters = min(4, max(2, len(triggers) // 3))
        
        kmeans = KMeans(n_clusters=n_clusters, random_state=42, n_init=10)
        labels = kmeans.fit_predict(scaled_features)
        
        clusters = defaultdict(list)
        for idx, label in enumerate(labels):
            clusters[int(label)].append({
                "ingredient": triggers[idx].ingredient_name,
                "category": triggers[idx].ingredient_category,
                "trigger_score": triggers[idx].trigger_score,
                "severity": triggers[idx].average_severity
            })
        
        named_clusters = []
        for cluster_id, items in clusters.items():
            avg_score = np.mean([i["trigger_score"] for i in items])
            avg_severity = np.mean([i["severity"] for i in items])
            
            if avg_score > 150 and avg_severity > 7:
                cluster_name = "High Risk Triggers"
            elif avg_score > 100:
                cluster_name = "Moderate Risk Triggers"
            else:
                cluster_name = "Low Risk Triggers"
            
            named_clusters.append({
                "cluster_name": cluster_name,
                "average_trigger_score": round(avg_score, 2),
                "average_severity": round(avg_severity, 2),
                "ingredients": items
            })
        
        return {"clusters": named_clusters}
    
    def _find_temporal_patterns(self, food_df, symptom_df, time_window_hours):
        patterns = []
        
        for _, symptom in symptom_df.iterrows():
            symptom_time = symptom['timestamp']
            window_start = symptom_time - timedelta(hours=time_window_hours)
            
            recent_foods = food_df[
                (food_df['timestamp'] >= window_start) &
                (food_df['timestamp'] < symptom_time)
            ]
            
            if not recent_foods.empty:
                time_diffs = [(symptom_time - ft).total_seconds() / 3600 
                             for ft in recent_foods['timestamp']]
                avg_time_diff = np.mean(time_diffs)
                
                patterns.append({
                    "symptom_type": symptom['type'],
                    "average_onset_hours": round(avg_time_diff, 1),
                    "occurrences": len(recent_foods)
                })
        
        return patterns
    
    def _analyze_time_of_day(self, symptom_df):
        symptom_df['hour'] = symptom_df['timestamp'].apply(lambda x: x.hour)
        hour_counts = symptom_df['hour'].value_counts().to_dict()
        peak_hour = max(hour_counts, key=hour_counts.get) if hour_counts else 0
        
        return {
            "peak_symptom_hour": peak_hour,
            "hour_distribution": hour_counts
        }
    
    def _analyze_severity_trends(self, symptom_df):
        if symptom_df.empty:
            return {}
        
        avg_severity = symptom_df['severity'].mean()
        max_severity = symptom_df['severity'].max()
        
        return {
            "average_severity": round(avg_severity, 2),
            "max_severity": int(max_severity),
            "total_symptoms": len(symptom_df)
        }
    
    def _build_ingredient_symptom_map(self, food_logs, symptom_logs):
        ingredient_map = defaultdict(lambda: defaultdict(lambda: {"count": 0, "severities": [], "frequency": 0}))
        
        for food in food_logs:
            food_time = food.timestamp
            related_symptoms = [
                s for s in symptom_logs
                if food_time < s.timestamp <= food_time + timedelta(hours=48)
            ]
            
            for ingredient in food.ingredients:
                for symptom in related_symptoms:
                    symptom_data = ingredient_map[ingredient.name][symptom.symptom_type]
                    symptom_data["count"] += 1
                    symptom_data["severities"].append(symptom.severity)
        
        result = {}
        for ingredient, symptoms in ingredient_map.items():
            result[ingredient] = {}
            for symptom_type, data in symptoms.items():
                result[ingredient][symptom_type] = {
                    "frequency": (data["count"] / len(food_logs)) * 100,
                    "avg_severity": np.mean(data["severities"]) if data["severities"] else 0
                }
        
        return result
