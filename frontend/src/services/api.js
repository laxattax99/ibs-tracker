import axios from 'axios';

// Use environment variables with fallback to localhost
const GO_API_URL = process.env.EXPO_PUBLIC_API_URL || 'http://localhost:8080';
const ML_API_URL = process.env.EXPO_PUBLIC_ML_URL || 'http://localhost:8001';

const GO_API = axios.create({
  baseURL: `${GO_API_URL}/api/v1`,
  timeout: 10000,
});

const ML_API = axios.create({
  baseURL: `${ML_API_URL}/api/v1`,
  timeout: 30000,
});

export const logFood = async (description) => {
  try {
    // First, parse the description with LLM
    console.log('Parsing food with ML API:', description);
    const parseResponse = await ML_API.post(`/nlp/parse-food?text=${encodeURIComponent(description)}`);
    const parsed = parseResponse.data;
    console.log('Parsed result:', parsed);
    
    // Then save to database
    const foodLog = {
      timestamp: new Date().toISOString(),
      meal_type: parsed.meal_type || 'snack',
      description: parsed.description,
      notes: '',
      ingredients: parsed.ingredients.map(ing => ({
        name: ing.name,
        category: ing.category,
        amount: ing.amount || 0,
        unit: ing.unit || ''
      }))
    };
    
    console.log('Saving to backend:', foodLog);
    const response = await GO_API.post('/foods', foodLog);
    console.log('Backend response:', response.data);
    return response.data;
  } catch (error) {
    console.error('Error in logFood:', error);
    console.error('Error response:', error.response?.data);
    console.error('Error status:', error.response?.status);
    throw error;
  }
};

export const logSymptom = async (description) => {
  // Parse with LLM
  const parseResponse = await ML_API.post(`/nlp/parse-symptom?text=${encodeURIComponent(description)}`);
  const parsed = parseResponse.data;
  
  // Save to database
  const symptomLog = {
    timestamp: new Date().toISOString(),
    symptom_type: parsed.symptom_type,
    severity: parsed.severity,
    location: parsed.location,
    duration: parsed.duration,
    notes: parsed.notes
  };
  
  const response = await GO_API.post('/symptoms', symptomLog);
  return response.data;
};

export const getFoodLogs = async () => {
  const response = await GO_API.get('/foods');
  return response.data || [];
};

export const getSymptomLogs = async () => {
  const response = await GO_API.get('/symptoms');
  return response.data || [];
};

export const getTriggerAnalysis = async () => {
  const response = await GO_API.get('/analysis/triggers?min_occurrences=1&time_window_hours=48');
  return response.data || [];
};

export const getInsights = async () => {
  try {
    const triggers = await getTriggerAnalysis();
    const symptoms = await getSymptomLogs();
    
    if (triggers.length === 0) {
      return { message: 'Not enough data yet. Keep logging!' };
    }
    
    const response = await ML_API.post('/insights/generate', {
      trigger_data: triggers.slice(0, 5),
      recent_symptoms: symptoms.slice(0, 10),
      user_context: null
    });
    
    return response.data;
  } catch (error) {
    console.error('Insights error:', error);
    return { message: 'Could not generate insights. Try again later.' };
  }
};
