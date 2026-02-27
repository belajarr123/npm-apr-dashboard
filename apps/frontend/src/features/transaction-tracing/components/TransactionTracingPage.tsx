import React, { useState } from 'react';
import { TransactionTracingDashboard } from './TransactionTracingDashboard';
import { TimeRange } from '../transaction-tracing-types';

export const TransactionTracingPage: React.FC = () => {
  const [timeRange, setTimeRange] = useState<TimeRange>('1h');

  const handleTimeRangeChange = (newTimeRange: TimeRange) => {
    setTimeRange(newTimeRange);
  };

  const formatLastUpdate = (): string => {
    const now = new Date();
    return now.toLocaleString('id-ID', { 
      day: '2-digit',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
      timeZone: 'Asia/Jakarta'
    }) + ' WIB';
  };

  return (
    <div className="transaction-tracing-page" style={{ padding: '20px' }}>
      <div className="page-header" style={{ marginBottom: '30px' }}>
        <h2 style={{
          fontFamily: "'Rajdhani', sans-serif",
          fontSize: '2.5rem',
          marginBottom: '10px',
          background: 'linear-gradient(135deg, #00ffff, #aa00ff)',
          WebkitBackgroundClip: 'text',
          WebkitTextFillColor: 'transparent',
          fontWeight: 700
        }}>
          Distributed Transaction Tracing
        </h2>
        <p style={{ 
          color: '#8891a3', 
          marginBottom: '20px', 
          fontSize: '1.1rem' 
        }}>
          End-to-end request flow tracking across microservices
        </p>
        
        <div style={{ 
          display: 'flex', 
          justifyContent: 'space-between', 
          alignItems: 'center',
          background: 'rgba(20, 30, 60, 0.4)',
          padding: '15px 20px',
          borderRadius: '12px',
          border: '1px solid rgba(0, 255, 255, 0.1)'
        }}>
          <span className="last-update" style={{ color: '#00ffff', fontSize: '0.9rem' }}>
            ⏱️ Last Update: {formatLastUpdate()}
          </span>
          <div style={{ display: 'flex', gap: '10px' }}>
            {(['15m', '1h', '6h', '24h'] as TimeRange[]).map((tr) => (
              <button
                key={tr}
                className={`time-range-btn ${timeRange === tr ? 'active' : ''}`}
                onClick={() => handleTimeRangeChange(tr)}
                style={{
                  padding: '6px 16px',
                  borderRadius: '8px',
                  border: timeRange === tr ? '1px solid #00ffff' : '1px solid rgba(136, 145, 163, 0.3)',
                  background: timeRange === tr ? 'rgba(0, 255, 255, 0.1)' : 'transparent',
                  color: timeRange === tr ? '#00ffff' : '#8891a3',
                  cursor: 'pointer',
                  fontSize: '0.85rem',
                  transition: 'all 0.2s ease',
                  fontWeight: timeRange === tr ? 600 : 400
                }}
              >
                {tr}
              </button>
            ))}
          </div>
        </div>
      </div>
      
      {/* Dashboard Component */}
      <TransactionTracingDashboard timeRange={timeRange} />
    </div>
  );
};