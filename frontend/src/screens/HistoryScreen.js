import React, { useState, useEffect } from 'react';
import { View, Text, ScrollView, StyleSheet, RefreshControl, ActivityIndicator } from 'react-native';
import { useIsFocused } from '@react-navigation/native';
import { getFoodLogs, getSymptomLogs } from '../services/api';

export default function HistoryScreen() {
  const isFocused = useIsFocused();
  const [foods, setFoods] = useState([]);
  const [symptoms, setSymptoms] = useState([]);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);

  const loadData = async () => {
    try {
      setLoading(true);
      const [foodData, symptomData] = await Promise.all([
        getFoodLogs(),
        getSymptomLogs()
      ]);
      setFoods(foodData);
      setSymptoms(symptomData);
    } catch (error) {
      console.error('Failed to load data:', error);
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  };

  useEffect(() => {
    if (isFocused) {
      loadData();
    }
  }, [isFocused]);

  const onRefresh = () => {
    setRefreshing(true);
    loadData();
  };

  if (loading) {
    return (
      <View style={styles.centerContainer}>
        <ActivityIndicator size="large" color="#2196F3" />
      </View>
    );
  }

  return (
    <ScrollView 
      style={styles.container}
      refreshControl={<RefreshControl refreshing={refreshing} onRefresh={onRefresh} />}
    >
      <View style={styles.section}>
        <Text style={styles.sectionTitle}>🍽️ Recent Foods</Text>
        {foods.length === 0 ? (
          <Text style={styles.emptyText}>No food logs yet. Start tracking!</Text>
        ) : (
          foods.map((food, index) => (
            <View key={food.id || index} style={styles.card}>
              <Text style={styles.cardTitle}>{food.description}</Text>
              <Text style={styles.cardTime}>
                {new Date(food.timestamp).toLocaleString()}
              </Text>
              {food.ingredients && food.ingredients.length > 0 && (
                <View style={styles.ingredients}>
                  {food.ingredients.map((ing, idx) => (
                    <View key={idx} style={styles.ingredient}>
                      <Text style={styles.ingredientText}>
                        {ing.name} ({ing.category})
                      </Text>
                    </View>
                  ))}
                </View>
              )}
            </View>
          ))
        )}
      </View>

      <View style={styles.section}>
        <Text style={styles.sectionTitle}>😷 Recent Symptoms</Text>
        {symptoms.length === 0 ? (
          <Text style={styles.emptyText}>No symptoms logged</Text>
        ) : (
          symptoms.map((symptom, index) => (
            <View key={symptom.id || index} style={[styles.card, styles.symptomCard]}>
              <Text style={styles.cardTitle}>{symptom.symptom_type}</Text>
              <Text style={styles.severityText}>Severity: {symptom.severity}/10</Text>
              {symptom.location && (
                <Text style={styles.cardDetail}>Location: {symptom.location}</Text>
              )}
              {symptom.duration && (
                <Text style={styles.cardDetail}>Duration: {symptom.duration} min</Text>
              )}
              <Text style={styles.cardTime}>
                {new Date(symptom.timestamp).toLocaleString()}
              </Text>
            </View>
          ))
        )}
      </View>
    </ScrollView>
  );
}

const styles = StyleSheet.create({
  container: {
    flex: 1,
    backgroundColor: '#f5f5f5',
  },
  centerContainer: {
    flex: 1,
    justifyContent: 'center',
    alignItems: 'center',
  },
  section: {
    padding: 16,
  },
  sectionTitle: {
    fontSize: 22,
    fontWeight: 'bold',
    marginBottom: 12,
    color: '#333',
  },
  card: {
    backgroundColor: '#fff',
    borderRadius: 12,
    padding: 16,
    marginBottom: 12,
    borderLeftWidth: 4,
    borderLeftColor: '#4CAF50',
  },
  symptomCard: {
    borderLeftColor: '#FF5722',
  },
  cardTitle: {
    fontSize: 18,
    fontWeight: '600',
    marginBottom: 8,
    color: '#333',
  },
  cardTime: {
    fontSize: 12,
    color: '#999',
    marginTop: 8,
  },
  cardDetail: {
    fontSize: 14,
    color: '#666',
    marginTop: 4,
  },
  severityText: {
    fontSize: 16,
    fontWeight: '500',
    color: '#FF5722',
    marginBottom: 4,
  },
  ingredients: {
    flexDirection: 'row',
    flexWrap: 'wrap',
    marginTop: 8,
  },
  ingredient: {
    backgroundColor: '#E8F5E9',
    borderRadius: 16,
    paddingVertical: 4,
    paddingHorizontal: 12,
    marginRight: 8,
    marginBottom: 8,
  },
  ingredientText: {
    fontSize: 12,
    color: '#2E7D32',
  },
  emptyText: {
    fontSize: 16,
    color: '#999',
    textAlign: 'center',
    marginTop: 32,
    fontStyle: 'italic',
  },
});
