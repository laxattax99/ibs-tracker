import React from 'react';
import { NavigationContainer } from '@react-navigation/native';
import { createBottomTabNavigator } from '@react-navigation/bottom-tabs';
import LogFoodScreen from './src/screens/LogFoodScreen';
import LogSymptomScreen from './src/screens/LogSymptomScreen';
import HistoryScreen from './src/screens/HistoryScreen';
import InsightsScreen from './src/screens/InsightsScreen';

const Tab = createBottomTabNavigator();

export default function App() {
  return (
    <NavigationContainer>
      <Tab.Navigator
        screenOptions={{
          tabBarActiveTintColor: '#2196F3',
          tabBarInactiveTintColor: '#757575',
          tabBarStyle: {
            paddingBottom: 5,
            paddingTop: 5,
            height: 60,
          },
          headerStyle: {
            backgroundColor: '#2196F3',
          },
          headerTintColor: '#fff',
          headerTitleStyle: {
            fontWeight: 'bold',
          },
        }}
      >
        <Tab.Screen 
          name="Log Food" 
          component={LogFoodScreen}
          options={{
            tabBarLabel: 'Log Food',
            tabBarIcon: () => '🍽️',
          }}
        />
        <Tab.Screen 
          name="Log Symptom" 
          component={LogSymptomScreen}
          options={{
            tabBarLabel: 'Symptoms',
            tabBarIcon: () => '😷',
          }}
        />
        <Tab.Screen 
          name="History" 
          component={HistoryScreen}
          options={{
            tabBarLabel: 'History',
            tabBarIcon: () => '📜',
          }}
        />
        <Tab.Screen 
          name="Insights" 
          component={InsightsScreen}
          options={{
            tabBarLabel: 'Insights',
            tabBarIcon: () => '📊',
          }}
        />
      </Tab.Navigator>
    </NavigationContainer>
  );
}
