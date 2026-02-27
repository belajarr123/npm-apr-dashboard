import React from 'react';
import type { EventStats } from '../types';

interface EventStatsGridProps {
  stats: EventStats;
}

const EventStatsGrid: React.FC<EventStatsGridProps> = ({ stats }) => {
  const formatNumber = (num: number): string => {
    if (num >= 1000000) return `${(num / 1000000).toFixed(2)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(1)}K`;
    return num.toString();
  };

  const formatChange = (change: number): { text: string; isUp: boolean } => {
    const isUp = change >= 0;
    const formatted = formatNumber(Math.abs(change));
    return {
      text: `${isUp ? '+' : '-'}${formatted}`,
      isUp,
    };
  };

  return (
    <div className="stats-grid" style={{
      display: 'grid',
      gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))',
      gap: '20px',
      marginBottom: '30px'
    }}>
      <div className="stat-card info" style={{
        background: 'rgba(20, 30, 60, 0.6)',
        border: '1px solid rgba(0, 191, 255, 0.3)',
        borderRadius: '12px',
        padding: '20px',
        transition: 'all 0.3s ease'
      }}>
        <div className="stat-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '15px' }}>
          <span className="stat-title" style={{ fontSize: '0.9rem', color: '#8891a3', textTransform: 'uppercase', letterSpacing: '1px' }}>
            Total Events (24h)
          </span>
          <span className="stat-icon" style={{ fontSize: '1.5rem' }}>📊</span>
        </div>
        <div className="stat-value" style={{
          fontSize: '2.5rem',
          fontWeight: '700',
          color: '#00bfff',
          fontFamily: "'JetBrains Mono', monospace",
          marginBottom: '10px'
        }}>
          {formatNumber(stats.totalEvents)}
        </div>
        <div className={`stat-change ${stats.totalEventsChange >= 0 ? 'up' : 'down'}`} style={{
          display: 'flex',
          alignItems: 'center',
          gap: '5px',
          fontSize: '0.85rem',
          color: stats.totalEventsChange >= 0 ? '#4ade80' : '#f87171'
        }}>
          <span>{stats.totalEventsChange >= 0 ? '↗️' : '↘️'}</span>
          <span>{formatChange(stats.totalEventsChange).text} from yesterday</span>
        </div>
      </div>

      <div className="stat-card warning" style={{
        background: 'rgba(20, 30, 60, 0.6)',
        border: '1px solid rgba(251, 191, 36, 0.3)',
        borderRadius: '12px',
        padding: '20px',
        transition: 'all 0.3s ease'
      }}>
        <div className="stat-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '15px' }}>
          <span className="stat-title" style={{ fontSize: '0.9rem', color: '#8891a3', textTransform: 'uppercase', letterSpacing: '1px' }}>
            High Severity Events
          </span>
          <span className="stat-icon" style={{ fontSize: '1.5rem' }}>⚠️</span>
        </div>
        <div className="stat-value" style={{
          fontSize: '2.5rem',
          fontWeight: '700',
          color: '#fbbf24',
          fontFamily: "'JetBrains Mono', monospace",
          marginBottom: '10px'
        }}>
          {formatNumber(stats.highSeverityEvents)}
        </div>
        <div className={`stat-change ${stats.highSeverityChange >= 0 ? 'up' : 'down'}`} style={{
          display: 'flex',
          alignItems: 'center',
          gap: '5px',
          fontSize: '0.85rem',
          color: stats.highSeverityChange >= 0 ? '#f87171' : '#4ade80'
        }}>
          <span>{stats.highSeverityChange >= 0 ? '↗️' : '↘️'}</span>
          <span>{formatChange(stats.highSeverityChange).text} {stats.highSeverityChange >= 0 ? 'increase' : 'decrease'}</span>
        </div>
      </div>

      <div className="stat-card success" style={{
        background: 'rgba(20, 30, 60, 0.6)',
        border: '1px solid rgba(34, 197, 94, 0.3)',
        borderRadius: '12px',
        padding: '20px',
        transition: 'all 0.3s ease'
      }}>
        <div className="stat-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '15px' }}>
          <span className="stat-title" style={{ fontSize: '0.9rem', color: '#8891a3', textTransform: 'uppercase', letterSpacing: '1px' }}>
            Events Analyzed
          </span>
          <span className="stat-icon" style={{ fontSize: '1.5rem' }}>✅</span>
        </div>
        <div className="stat-value" style={{
          fontSize: '2.5rem',
          fontWeight: '700',
          color: '#22c55e',
          fontFamily: "'JetBrains Mono', monospace",
          marginBottom: '10px'
        }}>
          {stats.eventsAnalyzedPercent.toFixed(1)}%
        </div>
        <div className="stat-change up" style={{
          display: 'flex',
          alignItems: 'center',
          gap: '5px',
          fontSize: '0.85rem',
          color: '#4ade80'
        }}>
          <span>↗️</span>
          <span>{formatNumber(stats.eventsAnalyzed)} events processed</span>
        </div>
      </div>

      <div className="stat-card critical" style={{
        background: 'rgba(20, 30, 60, 0.6)',
        border: '1px solid rgba(239, 68, 68, 0.3)',
        borderRadius: '12px',
        padding: '20px',
        transition: 'all 0.3s ease'
      }}>
        <div className="stat-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '15px' }}>
          <span className="stat-title" style={{ fontSize: '0.9rem', color: '#8891a3', textTransform: 'uppercase', letterSpacing: '1px' }}>
            Anomalies Detected
          </span>
          <span className="stat-icon" style={{ fontSize: '1.5rem' }}>🔍</span>
        </div>
        <div className="stat-value" style={{
          fontSize: '2.5rem',
          fontWeight: '700',
          color: '#ef4444',
          fontFamily: "'JetBrains Mono', monospace",
          marginBottom: '10px'
        }}>
          {formatNumber(stats.anomaliesDetected)}
        </div>
        <div className={`stat-change ${stats.anomaliesChange >= 0 ? 'up' : 'down'}`} style={{
          display: 'flex',
          alignItems: 'center',
          gap: '5px',
          fontSize: '0.85rem',
          color: stats.anomaliesChange >= 0 ? '#f87171' : '#4ade80'
        }}>
          <span>{stats.anomaliesChange >= 0 ? '↗️' : '↘️'}</span>
          <span>{formatChange(stats.anomaliesChange).text} from yesterday</span>
        </div>
      </div>
    </div>
  );
};

export default EventStatsGrid;
