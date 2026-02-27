import React from 'react';
import type { ThreatStats } from '../types';

interface Props {
  stats: ThreatStats;
}

const formatNum = (n: number): string => {
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(2)}M`;
  if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`;
  return n.toLocaleString();
};

const ThreatStatsGrid: React.FC<Props> = ({ stats }) => {
  return (
    <div style={{
      display: 'grid',
      gridTemplateColumns: 'repeat(auto-fit, minmax(260px, 1fr))',
      gap: '20px',
      marginBottom: '30px',
    }}>
      {/* Critical Threats */}
      <div style={{
        background: 'rgba(20, 30, 60, 0.6)',
        border: '1px solid rgba(255, 0, 102, 0.3)',
        borderRadius: '12px',
        padding: '20px',
        transition: 'all 0.3s ease',
      }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '15px' }}>
          <span style={{ fontSize: '0.9rem', color: '#8891a3', textTransform: 'uppercase', letterSpacing: '1px' }}>
            Critical Threats
          </span>
          <span style={{ fontSize: '1.5rem' }}>🔴</span>
        </div>
        <div style={{
          fontSize: '2.5rem',
          fontWeight: 700,
          color: '#ff0066',
          fontFamily: "'JetBrains Mono', monospace",
          marginBottom: '10px',
        }}>
          {formatNum(stats.criticalCount)}
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: '5px', fontSize: '0.85rem', color: '#f87171' }}>
          <span>↗️</span>
          <span>+{stats.criticalLastHour} in last hour</span>
        </div>
      </div>

      {/* High Priority */}
      <div style={{
        background: 'rgba(20, 30, 60, 0.6)',
        border: '1px solid rgba(255, 153, 0, 0.3)',
        borderRadius: '12px',
        padding: '20px',
        transition: 'all 0.3s ease',
      }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '15px' }}>
          <span style={{ fontSize: '0.9rem', color: '#8891a3', textTransform: 'uppercase', letterSpacing: '1px' }}>
            High Priority
          </span>
          <span style={{ fontSize: '1.5rem' }}>🟠</span>
        </div>
        <div style={{
          fontSize: '2.5rem',
          fontWeight: 700,
          color: '#ffaa00',
          fontFamily: "'JetBrains Mono', monospace",
          marginBottom: '10px',
        }}>
          {formatNum(stats.highCount)}
        </div>
        <div style={{
          display: 'flex', alignItems: 'center', gap: '5px', fontSize: '0.85rem',
          color: stats.highLastHourDelta <= 0 ? '#4ade80' : '#f87171',
        }}>
          <span>{stats.highLastHourDelta <= 0 ? '↘️' : '↗️'}</span>
          <span>{stats.highLastHourDelta <= 0 ? '' : '+'}{stats.highLastHourDelta} from last hour</span>
        </div>
      </div>

      {/* Under Investigation */}
      <div style={{
        background: 'rgba(20, 30, 60, 0.6)',
        border: '1px solid rgba(0, 191, 255, 0.3)',
        borderRadius: '12px',
        padding: '20px',
        transition: 'all 0.3s ease',
      }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '15px' }}>
          <span style={{ fontSize: '0.9rem', color: '#8891a3', textTransform: 'uppercase', letterSpacing: '1px' }}>
            Under Investigation
          </span>
          <span style={{ fontSize: '1.5rem' }}>🔍</span>
        </div>
        <div style={{
          fontSize: '2.5rem',
          fontWeight: 700,
          color: '#00bfff',
          fontFamily: "'JetBrains Mono', monospace",
          marginBottom: '10px',
        }}>
          {formatNum(stats.underInvestigation)}
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: '5px', fontSize: '0.85rem', color: '#f87171' }}>
          <span>↗️</span>
          <span>+{stats.investigationNew} new cases</span>
        </div>
      </div>

      {/* Mitigated Today */}
      <div style={{
        background: 'rgba(20, 30, 60, 0.6)',
        border: '1px solid rgba(34, 197, 94, 0.3)',
        borderRadius: '12px',
        padding: '20px',
        transition: 'all 0.3s ease',
      }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '15px' }}>
          <span style={{ fontSize: '0.9rem', color: '#8891a3', textTransform: 'uppercase', letterSpacing: '1px' }}>
            Mitigated Today
          </span>
          <span style={{ fontSize: '1.5rem' }}>✅</span>
        </div>
        <div style={{
          fontSize: '2.5rem',
          fontWeight: 700,
          color: '#22c55e',
          fontFamily: "'JetBrains Mono', monospace",
          marginBottom: '10px',
        }}>
          {formatNum(stats.mitigatedToday)}
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: '5px', fontSize: '0.85rem', color: '#4ade80' }}>
          <span>↗️</span>
          <span>{stats.mitigationRate.toFixed(1)}% success rate</span>
        </div>
      </div>
    </div>
  );
};

export default ThreatStatsGrid;
