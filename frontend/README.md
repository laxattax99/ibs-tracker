# IBS Tracker - Mobile Frontend

Simple, user-friendly Expo/React Native app for tracking IBS symptoms and food intake.

## Features

### 📱 Easy-to-Use Screens

1. **Log Food** 🍽️
   - Natural language input: "Had a large pepperoni pizza with extra cheese"
   - Automatic ingredient extraction via LLM
   - No complex forms - just type and submit!

2. **Log Symptoms** 😷
   - Describe symptoms naturally: "Severe cramping in lower left abdomen for 2 hours"
   - Auto-extracts: type, severity, location, duration
   - Quick and easy logging

3. **History** 📜
   - View all logged foods and symptoms
   - Pull to refresh
   - Color-coded cards
   - Shows extracted ingredients

4. **Insights** 📊
   - AI-powered trigger analysis
   - Personalized dietary recommendations
   - Identifies patterns
   - Foods to avoid and safer alternatives

## Setup

1. Install dependencies:
```bash
cd frontend
npm install
```

2. Make sure backend services are running:
   - Go API: http://localhost:8080
   - Python ML service: http://localhost:8001

3. Start Expo:
```bash
npx expo start
```

4. Run on device:
   - Scan QR code with Expo Go app (iOS/Android)
   - Or press 'w' for web preview
   - Or press 'i' for iOS simulator
   - Or press 'a' for Android emulator

## Architecture

```
User Types: "Had pizza with extra cheese"
         ↓
[React Native App] → [Python ML Service]
         ↓                    ↓
   Parse with LLM         Extract:
         ↓              - wheat (gluten)
         ↓              - cheese (dairy)
         ↓              - tomato (vegetable)
         ↓                    ↓
[Go Backend API] ← Structured Data
         ↓
   [PostgreSQL]
```

## Key Technologies

- **Expo** - React Native framework
- **React Navigation** - Tab navigation
- **Axios** - HTTP client
- **Natural Language Input** - No complex forms!

## API Integration

The app connects to:
- Go Backend (port 8080) - CRUD operations
- Python ML Service (port 8001) - LLM parsing & insights

See `src/services/api.js` for API calls.

## User Experience

- ✅ Simple text inputs - no dropdowns or pickers
- ✅ AI extracts structure from natural language
- ✅ Instant feedback
- ✅ Pull-to-refresh everywhere
- ✅ Clean, modern UI
- ✅ Emoji icons for visual clarity

## Troubleshooting

**"Failed to log food"**
- Check if Go backend is running on port 8080
- Check if Python ML service is running on port 8001

**"Ollama not responding"**
- Make sure Ollama is running: `ollama serve`
- Model should be pulled: `ollama pull llama3.2:latest`

**App won't start**
- Clear cache: `npx expo start -c`
- Reinstall: `rm -rf node_modules && npm install`
