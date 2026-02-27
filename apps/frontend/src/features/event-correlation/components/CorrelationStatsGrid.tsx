import React from 'react';
import type { CorrelationStats } from '../types';

interface CorrelationStatsGridProps {
  stats: CorrelationStats;
}

const CorrelationStatsGrid: React.FC<CorrelationStatsGridProps> = ({ stats }) => {
  const formatNumber = (num: number): string => {
    if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(0)}K`;
    return num.toString();
  };

  return (
    <div className="stats-grid" style={{
      display: 'grid',
      gridTemplateColumns: 'repeat(auto-fit, minmax(280px, 1fr))',
      gap: '20px',
      marginBottom: '30px'
    }}>
      <div className="stat-card critical" style={{
        background: 'rgba(20, 30, 60, 0.6)',
        border: '1px solid rgba(239, 68, 68, 0.3)',
        borderRadius: '12px',
        padding: '20px',
        transition: 'all 0.3s ease'
      }}>
        <div className="stat-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '15px' }}>
          <span className="stat-title" style={{ fontSize: '0.9rem', color: '#8891a3', textTransform: 'uppercase', letterSpacing: '1px' }}>
            Correlated Incidents
          </span>
          <span className="stat-icon" style={{ fontSize: '1.5rem' }}>🔗</span>
        </div>
        <div className="stat-value" style={{
          fontSize: '2.5rem',
          fontWeight: '700',
          color: '#ef4444',
          fontFamily: "'JetBrains Mono', monospace",
          marginBottom: '10px'
        }}>
          {stats.correlatedIncidents}
        </div>
        <div className="stat-change up" style={{
          display: 'flex',
          alignItems: 'center',
          gap: '5px',
          fontSize: '0.85rem',
          color: '#f87171'
        }}>
          <span>↗️</span>
          <span>+{stats.correlatedIncidentsChange} new correlations</span>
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
            Active Correlation Rules
          </span>
          <span className="stat-icon" style={{ fontSize: '1.5rem' }}>📜</span>
        </div>
        <div className="stat-value" style={{
          fontSize: '2.5rem',
          fontWeight: '700',
          color: '#fbbf24',
          fontFamily: "'JetBrains Mono', monospace",
          marginBottom: '10px'
        }}>
          {stats.activeRules}
        </div>
        <div className="stat-change up" style={{
          display: 'flex',
          alignItems: 'center',
          gap: '5px',
          fontSize: '0.85rem',
          color: '#fbbf24'
        }}>
          <span>↗️</span>
          <span>{stats.rulesTriggered} rules triggered</span>
        </div>
      </div>

      <div className="stat-card info" style={{
        background: 'rgba(20, 30, 60, 0.6)',
        border: '1px solid rgba(0, 191, 255, 0.3)',
        borderRadius: '12px',
        padding: '20px',
        transition: 'all 0.3s ease'
      }}>
        <div className="stat-header" style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '15px' }}>
          <span className="stat-title" style={{ fontSize: '0.9rem', color: '#8891a3', textTransform: 'uppercase', letterSpacing: '1px' }}>
            Events Correlated
          </span>
          <span className="stat-icon" style={{ fontSize: '1.5rem' }}>🎯</span>
        </div>
        <div className="stat-value" style={{
          fontSize: '2.5rem',
          fontWeight: '700',
          color: '#00bfff',
          fontFamily: "'JetBrains Mono', monospace",
          marginBottom: '10px'
        }}>
          {formatNumber(stats.eventsCorrelated)}
        </div>
        <div className="stat-change up" style={{
          display: 'flex',
          alignItems: 'center',
          gap: '5px',
          fontSize: '0.85rem',
          color: '#4ade80'
        }}>
          <span>↗️</span>
          <span>{stats.correlationPercentage.toFixed(1)}% of total events</span>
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
            Accuracy Rate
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
          {stats.accuracyRate.toFixed(1)}%
        </div>
        <div className="stat-change up" style={{
          display: 'flex',
          alignItems: 'center',
          gap: '5px',
          fontSize: '0.85rem',
          color: '#4ade80'
        }}>
          <span>↗️</span>
          <span>+{stats.accuracyImprovement.toFixed(1)}% improvement</span>
        </div>
      </div>
    </div>
  );
};

export default CorrelationStatsGrid;
