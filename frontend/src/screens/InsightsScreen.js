import React, { useState, useEffect } from 'react';
import { View, Text, ScrollView, StyleSheet, TouchableOpacity, ActivityIndicator, RefreshControl } from 'react-native';
import { getTriggerAnalysis, getInsights } from '../services/api';

export default function InsightsScreen() {
  const [triggers, setTriggers] = useState([]);
  const [insights, setInsights] = useState(null);
  const [loading, setLoading] = useState(true);
  const [refreshing, setRefreshing] = useState(false);

  const loadData = async () => {
    try {
      const [triggerData, insightData] = await Promise.all([
        getTriggerAnalysis(),
        getInsights()
      ]);
      setTriggers(triggerData);
      setInsights(insightData);
    } catch (error) {
      console.error('Failed to load insights:', error);
    } finally {
      setLoading(false);
      setRefreshing(false);
    }
  };

  useEffect(() => {
    loadData();
  }, []);

  const onRefresh = () => {
    setRefreshing(true);
    loadData();
  };

  if (loading) {
    return (
      <View style={styles.centerContainer}>
        <ActivityIndicator size="large" color="#9C27B0" />
      </View>
    );
  }

  return (
    <ScrollView 
      style={styles.container}
      refreshControl={<RefreshControl refreshing={refreshing} onRefresh={onRefresh} />}
    >
      <View style={styles.header}>
        <Text style={styles.title}>📊 Your Insights</Text>
      </View>

      {triggers.length === 0 ? (
        <View style={styles.emptyState}>
          <Text style={styles.emptyTitle}>Not enough data yet</Text>
          <Text style={styles.emptyText}>
            Keep logging your food and symptoms for personalized insights!
          </Text>
        </View>
      ) : (
        <>
          <View style={styles.section}>
            <Text style={styles.sectionTitle}>🚨 Potential Triggers</Text>
            {triggers.slice(0, 5).map((trigger, index) => (
              <View key={index} style={styles.triggerCard}>
                <View style={styles.triggerHeader}>
                  <Text style={styles.triggerName}>{trigger.ingredient_name}</Text>
                  <Text style={styles.triggerScore}>{trigger.trigger_score.toFixed(0)}%</Text>
                </View>
                <Text style={styles.triggerCategory}>Category: {trigger.ingredient_category}</Text>
                <Text style={styles.triggerDetail}>
                  Avg Severity: {trigger.average_severity.toFixed(1)}/10
                </Text>
                <Text style={styles.triggerDetail}>
                  Common Symptom: {trigger.common_symptom_type}
                </Text>
              </View>
            ))}
          </View>

          {insights && insights.key_findings && (
            <View style={styles.section}>
              <Text style={styles.sectionTitle}>💡 AI Insights</Text>
              <View style={styles.insightCard}>
                <Text style={styles.insightTitle}>Key Findings</Text>
                <Text style={styles.insightText}>{insights.key_findings}</Text>
              </View>

              {insights.foods_to_avoid && (
                <View style={styles.insightCard}>
                  <Text style={styles.insightTitle}>🚫 Foods to Avoid</Text>
                  {insights.foods_to_avoid.map((food, idx) => (
                    <Text key={idx} style={styles.listItem}>• {food}</Text>
                  ))}
                </View>
              )}

              {insights.safer_alternatives && (
                <View style={styles.insightCard}>
                  <Text style={styles.insightTitle}>✅ Safer Alternatives</Text>
                  {insights.safer_alternatives.map((alt, idx) => (
                    <Text key={idx} style={styles.listItem}>• {alt}</Text>
                  ))}
                </View>
              )}

              {insights.recommendations && (
                <View style={styles.insightCard}>
                  <Text style={styles.insightTitle}>📋 Recommendations</Text>
                  {insights.recommendations.map((rec, idx) => (
                    <Text key={idx} style={styles.listItem}>• {rec}</Text>
                  ))}
                </View>
              )}
            </View>
          )}
        </>
      )}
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
  header: {
    padding: 16,
    backgroundColor: '#9C27B0',
  },
  title: {
    fontSize: 28,
    fontWeight: 'bold',
    color: '#fff',
  },
  section: {
    padding: 16,
  },
  sectionTitle: {
    fontSize: 20,
    fontWeight: 'bold',
    marginBottom: 12,
    color: '#333',
  },
  triggerCard: {
    backgroundColor: '#fff',
    borderRadius: 12,
    padding: 16,
    marginBottom: 12,
    borderLeftWidth: 4,
    borderLeftColor: '#FF5722',
  },
  triggerHeader: {
    flexDirection: 'row',
    justifyContent: 'space-between',
    alignItems: 'center',
    marginBottom: 8,
  },
  triggerName: {
    fontSize: 18,
    fontWeight: '600',
    color: '#333',
  },
  triggerScore: {
    fontSize: 24,
    fontWeight: 'bold',
    color: '#FF5722',
  },
  triggerCategory: {
    fontSize: 14,
    color: '#666',
    marginBottom: 4,
  },
  triggerDetail: {
    fontSize: 14,
    color: '#666',
    marginTop: 2,
  },
  insightCard: {
    backgroundColor: '#fff',
    borderRadius: 12,
    padding: 16,
    marginBottom: 12,
  },
  insightTitle: {
    fontSize: 16,
    fontWeight: '600',
    marginBottom: 8,
    color: '#9C27B0',
  },
  insightText: {
    fontSize: 15,
    lineHeight: 22,
    color: '#333',
  },
  listItem: {
    fontSize: 15,
    lineHeight: 24,
    color: '#333',
  },
  emptyState: {
    padding: 32,
    alignItems: 'center',
  },
  emptyTitle: {
    fontSize: 22,
    fontWeight: 'bold',
    color: '#333',
    marginBottom: 12,
  },
  emptyText: {
    fontSize: 16,
    color: '#666',
    textAlign: 'center',
    lineHeight: 24,
  },
});
