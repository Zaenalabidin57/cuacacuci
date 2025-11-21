import React from 'react'

export default function App() {
  return (
    <view style={{ flex: 1, backgroundColor: '#f3f4f6' }}>
      <view style={{ 
        padding: 20, 
        backgroundColor: '#ffffff',
        borderBottomWidth: 1,
        borderBottomColor: '#e5e7eb'
      }}>
        <text style={{ fontSize: 24, fontWeight: 'bold', color: '#1f2937', marginBottom: 8 }}>
          Weather Drying App
        </text>
        <text style={{ fontSize: 14, color: '#6b7280' }}>
          Check optimal days for drying clothes outdoors
        </text>
      </view>
      
      <view style={{ padding: 20, alignItems: 'center' }}>
        <view style={{
          backgroundColor: '#ffffff',
          borderRadius: 16,
          padding: 24,
          borderWidth: 3,
          borderColor: '#10b981',
          alignItems: 'center',
          minWidth: 160,
          shadowColor: '#000',
          shadowOffset: { width: 0, height: 2 },
          shadowOpacity: 0.1,
          shadowRadius: 4
        }}>
          <text style={{ fontSize: 32, marginBottom: 4 }}>☀️</text>
          <text style={{ fontSize: 48, fontWeight: 'bold', color: '#10b981', marginBottom: 4 }}>
            85
          </text>
          <text style={{ fontSize: 12, color: '#6b7280', marginBottom: 8, textAlign: 'center' }}>
            Excellent
          </text>
          <text style={{ fontSize: 10, color: '#9ca3af' }}>
            Perfect day for drying!
          </text>
        </view>
      </view>
      
      <view style={{ 
        margin: 20, 
        padding: 16, 
        backgroundColor: '#ffffff',
        borderRadius: 12,
        shadowColor: '#000',
        shadowOffset: { width: 0, height: 2 },
        shadowOpacity: 0.1,
        shadowRadius: 4
      }}>
        <text style={{ fontSize: 18, fontWeight: 'bold', color: '#1f2937', marginBottom: 8 }}>
          Today's Conditions
        </text>
        <view style={{ flexDirection: 'row', flexWrap: 'wrap', justifyContent: 'space-between' }}>
          <view style={{
            backgroundColor: '#ffffff',
            borderRadius: 12,
            padding: 16,
            margin: 8,
            borderWidth: 2,
            borderColor: '#ef4444',
            alignItems: 'center',
            minWidth: 100
          }}>
            <text style={{ fontSize: 24, marginBottom: 8 }}>🌡️</text>
            <text style={{ fontSize: 12, color: '#6b7280', marginBottom: 4, textAlign: 'center' }}>
              Temperature
            </text>
            <text style={{ fontSize: 18, fontWeight: 'bold', color: '#ef4444', textAlign: 'center' }}>
              22°C
            </text>
          </view>
          
          <view style={{
            backgroundColor: '#ffffff',
            borderRadius: 12,
            padding: 16,
            margin: 8,
            borderWidth: 2,
            borderColor: '#3b82f6',
            alignItems: 'center',
            minWidth: 100
          }}>
            <text style={{ fontSize: 24, marginBottom: 8 }}>💧</text>
            <text style={{ fontSize: 12, color: '#6b7280', marginBottom: 4, textAlign: 'center' }}>
              Humidity
            </text>
            <text style={{ fontSize: 18, fontWeight: 'bold', color: '#3b82f6', textAlign: 'center' }}>
              45%
            </text>
          </view>
        </view>
      </view>
      
      <view style={{
        flexDirection: 'row',
        backgroundColor: '#ffffff',
        borderTopWidth: 1,
        borderTopColor: '#e5e7eb',
        paddingBottom: 8,
        paddingTop: 8
      }}>
        <view style={{ 
          flex: 1, 
          alignItems: 'center', 
          paddingVertical: 8,
          paddingHorizontal: 4,
          backgroundColor: '#f3f4f6',
          borderRadius: 8,
          marginHorizontal: 8
        }}>
          <text style={{ fontSize: 12, color: '#3b82f6', fontWeight: 'bold', textAlign: 'center' }}>
            🏠 Home
          </text>
        </view>
        
        <view style={{ 
          flex: 1, 
          alignItems: 'center', 
          paddingVertical: 8,
          paddingHorizontal: 4
        }}>
          <text style={{ fontSize: 12, color: '#6b7280', textAlign: 'center' }}>
            📅 Forecast
          </text>
        </view>
        
        <view style={{ 
          flex: 1, 
          alignItems: 'center', 
          paddingVertical: 8,
          paddingHorizontal: 4
        }}>
          <text style={{ fontSize: 12, color: '#6b7280', textAlign: 'center' }}>
            ⚙️ Settings
          </text>
        </view>
      </view>
    </view>
  )
}