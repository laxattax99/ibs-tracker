#!/bin/bash

# Seed test data for IBS tracker
# This script creates a week of realistic food and symptom logs

API_URL="http://localhost:8080/api/v1"

echo "🌱 Seeding test data for IBS tracker..."
echo ""

# Day 1 - Monday
echo "📅 Day 1 (Monday)..."
curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-16T08:00:00Z",
  "description": "Oatmeal with banana and almonds",
  "ingredients": [
    {"name": "oatmeal", "category": "grain", "amount": 1, "unit": "cup"},
    {"name": "banana", "category": "fruit", "amount": 1, "unit": "whole"},
    {"name": "almonds", "category": "nut", "amount": 10, "unit": "pieces"}
  ],
  "meal_type": "breakfast"
}' > /dev/null
echo "  ✓ Breakfast logged"

curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-16T12:30:00Z",
  "description": "Grilled chicken salad with olive oil",
  "ingredients": [
    {"name": "chicken breast", "category": "protein", "amount": 6, "unit": "oz"},
    {"name": "mixed greens", "category": "vegetable", "amount": 2, "unit": "cups"},
    {"name": "olive oil", "category": "fat", "amount": 2, "unit": "tbsp"}
  ],
  "meal_type": "lunch"
}' > /dev/null
echo "  ✓ Lunch logged"

curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-16T19:00:00Z",
  "description": "Salmon with white rice and broccoli",
  "ingredients": [
    {"name": "salmon", "category": "protein", "amount": 6, "unit": "oz"},
    {"name": "white rice", "category": "grain", "amount": 1, "unit": "cup"},
    {"name": "broccoli", "category": "vegetable", "amount": 1, "unit": "cup"}
  ],
  "meal_type": "dinner"
}' > /dev/null
echo "  ✓ Dinner logged"

# Day 2 - Tuesday (Some symptoms after dairy)
echo "📅 Day 2 (Tuesday)..."
curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-17T08:00:00Z",
  "description": "Greek yogurt with granola and blueberries",
  "ingredients": [
    {"name": "greek yogurt", "category": "dairy", "amount": 1, "unit": "cup"},
    {"name": "granola", "category": "grain", "amount": 0.5, "unit": "cup"},
    {"name": "blueberries", "category": "fruit", "amount": 0.5, "unit": "cup"}
  ],
  "meal_type": "breakfast"
}' > /dev/null
echo "  ✓ Breakfast logged"

curl -s -X POST "$API_URL/symptoms" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-17T10:00:00Z",
  "symptom_type": "bloating",
  "severity": 5,
  "location": "upper_abdomen",
  "duration": 60,
  "notes": "Feeling bloated after breakfast"
}' > /dev/null
echo "  ⚠️  Symptom logged: Bloating"

curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-17T13:00:00Z",
  "description": "Turkey sandwich on whole wheat",
  "ingredients": [
    {"name": "turkey", "category": "protein", "amount": 4, "unit": "oz"},
    {"name": "whole wheat bread", "category": "grain", "amount": 2, "unit": "slices"},
    {"name": "lettuce", "category": "vegetable", "amount": 2, "unit": "leaves"}
  ],
  "meal_type": "lunch"
}' > /dev/null
echo "  ✓ Lunch logged"

curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-17T19:30:00Z",
  "description": "Spaghetti with marinara sauce and cheese",
  "ingredients": [
    {"name": "spaghetti", "category": "grain", "amount": 2, "unit": "cups"},
    {"name": "marinara sauce", "category": "sauce", "amount": 1, "unit": "cup"},
    {"name": "parmesan cheese", "category": "dairy", "amount": 2, "unit": "tbsp"}
  ],
  "meal_type": "dinner"
}' > /dev/null
echo "  ✓ Dinner logged"

curl -s -X POST "$API_URL/symptoms" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-17T22:00:00Z",
  "symptom_type": "cramping",
  "severity": 6,
  "location": "lower_abdomen",
  "duration": 45,
  "notes": "Stomach cramps in the evening"
}' > /dev/null
echo "  ⚠️  Symptom logged: Cramping"

# Day 3 - Wednesday (Less dairy, fewer symptoms)
echo "📅 Day 3 (Wednesday)..."
curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-18T08:00:00Z",
  "description": "Scrambled eggs with spinach and toast",
  "ingredients": [
    {"name": "eggs", "category": "protein", "amount": 2, "unit": "whole"},
    {"name": "spinach", "category": "vegetable", "amount": 1, "unit": "cup"},
    {"name": "whole grain toast", "category": "grain", "amount": 2, "unit": "slices"}
  ],
  "meal_type": "breakfast"
}' > /dev/null
echo "  ✓ Breakfast logged"

curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-18T12:00:00Z",
  "description": "Chicken and vegetable stir fry",
  "ingredients": [
    {"name": "chicken", "category": "protein", "amount": 6, "unit": "oz"},
    {"name": "bell peppers", "category": "vegetable", "amount": 1, "unit": "cup"},
    {"name": "carrots", "category": "vegetable", "amount": 0.5, "unit": "cup"}
  ],
  "meal_type": "lunch"
}' > /dev/null
echo "  ✓ Lunch logged"

curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-18T18:30:00Z",
  "description": "Baked cod with quinoa and asparagus",
  "ingredients": [
    {"name": "cod", "category": "protein", "amount": 6, "unit": "oz"},
    {"name": "quinoa", "category": "grain", "amount": 1, "unit": "cup"},
    {"name": "asparagus", "category": "vegetable", "amount": 1, "unit": "cup"}
  ],
  "meal_type": "dinner"
}' > /dev/null
echo "  ✓ Dinner logged"

# Day 4 - Thursday (Ice cream triggers symptoms)
echo "📅 Day 4 (Thursday)..."
curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-19T08:30:00Z",
  "description": "Smoothie with banana, berries and protein powder",
  "ingredients": [
    {"name": "banana", "category": "fruit", "amount": 1, "unit": "whole"},
    {"name": "mixed berries", "category": "fruit", "amount": 1, "unit": "cup"},
    {"name": "protein powder", "category": "protein", "amount": 1, "unit": "scoop"}
  ],
  "meal_type": "breakfast"
}' > /dev/null
echo "  ✓ Breakfast logged"

curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-19T13:00:00Z",
  "description": "Beef burrito bowl",
  "ingredients": [
    {"name": "beef", "category": "protein", "amount": 6, "unit": "oz"},
    {"name": "brown rice", "category": "grain", "amount": 1, "unit": "cup"},
    {"name": "black beans", "category": "legume", "amount": 0.5, "unit": "cup"}
  ],
  "meal_type": "lunch"
}' > /dev/null
echo "  ✓ Lunch logged"

curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-19T20:00:00Z",
  "description": "Vanilla ice cream",
  "ingredients": [
    {"name": "ice cream", "category": "dairy", "amount": 2, "unit": "scoops"}
  ],
  "meal_type": "snack"
}' > /dev/null
echo "  ✓ Snack logged"

curl -s -X POST "$API_URL/symptoms" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-19T21:30:00Z",
  "symptom_type": "diarrhea",
  "severity": 8,
  "location": "lower_abdomen",
  "duration": 30,
  "notes": "Bad diarrhea after ice cream"
}' > /dev/null
echo "  ⚠️  Symptom logged: Diarrhea"

# Day 5 - Friday (Spicy food causes issues)
echo "📅 Day 5 (Friday)..."
curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-20T08:00:00Z",
  "description": "Toast with avocado and eggs",
  "ingredients": [
    {"name": "toast", "category": "grain", "amount": 2, "unit": "slices"},
    {"name": "avocado", "category": "fruit", "amount": 0.5, "unit": "whole"},
    {"name": "eggs", "category": "protein", "amount": 2, "unit": "whole"}
  ],
  "meal_type": "breakfast"
}' > /dev/null
echo "  ✓ Breakfast logged"

curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-20T13:00:00Z",
  "description": "Spicy Thai curry with rice",
  "ingredients": [
    {"name": "chicken", "category": "protein", "amount": 6, "unit": "oz"},
    {"name": "curry paste", "category": "spice", "amount": 2, "unit": "tbsp"},
    {"name": "jasmine rice", "category": "grain", "amount": 1.5, "unit": "cups"}
  ],
  "meal_type": "lunch"
}' > /dev/null
echo "  ✓ Lunch logged"

curl -s -X POST "$API_URL/symptoms" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-20T15:00:00Z",
  "symptom_type": "cramping",
  "severity": 7,
  "location": "lower_abdomen",
  "duration": 90,
  "notes": "Painful cramps after spicy lunch"
}' > /dev/null
echo "  ⚠️  Symptom logged: Cramping"

curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-20T19:00:00Z",
  "description": "Plain grilled chicken with mashed potatoes",
  "ingredients": [
    {"name": "chicken breast", "category": "protein", "amount": 6, "unit": "oz"},
    {"name": "mashed potatoes", "category": "grain", "amount": 1, "unit": "cup"}
  ],
  "meal_type": "dinner"
}' > /dev/null
echo "  ✓ Dinner logged"

# Day 6 - Saturday (Avoiding triggers)
echo "📅 Day 6 (Saturday)..."
curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-21T09:00:00Z",
  "description": "Oatmeal with berries",
  "ingredients": [
    {"name": "oatmeal", "category": "grain", "amount": 1, "unit": "cup"},
    {"name": "strawberries", "category": "fruit", "amount": 0.5, "unit": "cup"}
  ],
  "meal_type": "breakfast"
}' > /dev/null
echo "  ✓ Breakfast logged"

curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-21T12:30:00Z",
  "description": "Tuna salad with olive oil",
  "ingredients": [
    {"name": "tuna", "category": "protein", "amount": 5, "unit": "oz"},
    {"name": "mixed greens", "category": "vegetable", "amount": 2, "unit": "cups"},
    {"name": "olive oil", "category": "fat", "amount": 1, "unit": "tbsp"}
  ],
  "meal_type": "lunch"
}' > /dev/null
echo "  ✓ Lunch logged"

curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-21T18:00:00Z",
  "description": "Roasted turkey with sweet potato",
  "ingredients": [
    {"name": "turkey", "category": "protein", "amount": 6, "unit": "oz"},
    {"name": "sweet potato", "category": "vegetable", "amount": 1, "unit": "medium"}
  ],
  "meal_type": "dinner"
}' > /dev/null
echo "  ✓ Dinner logged"

# Day 7 - Sunday (Milk with cereal causes issues)
echo "📅 Day 7 (Sunday)..."
curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-22T09:00:00Z",
  "description": "Cereal with milk",
  "ingredients": [
    {"name": "corn flakes", "category": "grain", "amount": 1.5, "unit": "cups"},
    {"name": "milk", "category": "dairy", "amount": 1, "unit": "cup"}
  ],
  "meal_type": "breakfast"
}' > /dev/null
echo "  ✓ Breakfast logged"

curl -s -X POST "$API_URL/symptoms" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-22T10:30:00Z",
  "symptom_type": "bloating",
  "severity": 6,
  "location": "upper_abdomen",
  "duration": 90,
  "notes": "Bloated after cereal with milk"
}' > /dev/null
echo "  ⚠️  Symptom logged: Bloating"

curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-22T13:00:00Z",
  "description": "Chicken sandwich",
  "ingredients": [
    {"name": "chicken", "category": "protein", "amount": 4, "unit": "oz"},
    {"name": "whole wheat bread", "category": "grain", "amount": 2, "unit": "slices"}
  ],
  "meal_type": "lunch"
}' > /dev/null
echo "  ✓ Lunch logged"

curl -s -X POST "$API_URL/foods" -H "Content-Type: application/json" -d '{
  "timestamp": "2025-12-22T19:00:00Z",
  "description": "Pasta with tomato sauce",
  "ingredients": [
    {"name": "pasta", "category": "grain", "amount": 2, "unit": "cups"},
    {"name": "tomato sauce", "category": "sauce", "amount": 1, "unit": "cup"}
  ],
  "meal_type": "dinner"
}' > /dev/null
echo "  ✓ Dinner logged"

echo ""
echo "✅ Test data seeded successfully!"
echo "📊 Summary:"
echo "   - 7 days of food logs"
echo "   - Multiple meals per day"
echo "   - Symptom patterns linked to dairy and spicy foods"
echo ""
echo "🔬 You can now test the ML analysis endpoints!"
