import React from 'react';
import type { BandwidthStats, TimeRange } from '../bandwidth-analysis-types';

interface Props {
  stats: BandwidthStats;
  timeRange: TimeRange;
}

function formatBytes(bytes: number): string {
  if (bytes >= 1_099_511_627_776) return `${(bytes / 1_099_511_627_776).toFixed(1)} TB`;
  if (bytes >= 1_073_741_824)     return `${(bytes / 1_073_741_824).toFixed(1)} GB`;
  if (bytes >= 1_048_576)         return `${(bytes / 1_048_576).toFixed(1)} MB`;
  return `${(bytes / 1024).toFixed(1)} KB`;
}

const BandwidthStatsGrid: React.FC<Props> = ({ stats }) => {
  const cardBase: React.CSSProperties = {
    background: 'rgba(20, 30, 60, 0.6)',
    borderRadius: '12px',
    padding: '20px',
    transition: 'all 0.3s ease',
  };

  const headerStyle: React.CSSProperties = {
    display: 'flex',
    justifyContent: 'space-between',
    alignItems: 'center',
    marginBottom: '15px',
  };

  const titleStyle: React.CSSProperties = {
    fontSize: '0.9rem',
    color: '#8891a3',
    textTransform: 'uppercase',
    letterSpacing: '1px',
  };

  const valueStyle = (color: string): React.CSSProperties => ({
    fontSize: '2.5rem',
    fontWeight: '700',
    color,
    fontFamily: "'JetBrains Mono', monospace",
    marginBottom: '10px',
  });

  const changeStyle = (isPositive: boolean, positiveIsGood: boolean): React.CSSProperties => {
    const good = positiveIsGood ? isPositive : !isPositive;
    return {
      display: 'flex',
      alignItems: 'center',
      gap: '5px',
      fontSize: '0.85rem',
      color: good ? '#4ade80' : '#f87171',
    };
  };

  const pct = (v: number) => `${v >= 0 ? '+' : ''}${v.toFixed(1)}%`;

  return (
    <div style={{
      display: 'grid',
      gridTemplateColumns: 'repeat(auto-fit, minmax(240px, 1fr))',
      gap: '20px',
      marginBottom: '30px',
    }}>
      {/* Current Bandwidth */}
      <div style={{ ...cardBase, border: '1px solid rgba(0, 255, 255, 0.3)' }}>
        <div style={headerStyle}>
          <span style={titleStyle}>Current Bandwidth</span>
          <span style={{ fontSize: '1.5rem' }}>📊</span>
        </div>
        <div style={valueStyle('#00ffff')}>{stats.currentBandwidthMbps} <span style={{ fontSize: '1.2rem', opacity: 0.7 }}>Mbps</span></div>
        <div style={changeStyle(true, true)}>
          <span>📈</span>
          <span>{stats.utilizationPercent}% of {stats.capacityMbps} Mbps capacity</span>
        </div>
      </div>

      {/* Peak Today */}
      <div style={{ ...cardBase, border: '1px solid rgba(255, 170, 0, 0.3)' }}>
        <div style={headerStyle}>
          <span style={titleStyle}>Peak Today</span>
          <span style={{ fontSize: '1.5rem' }}>📈</span>
        </div>
        <div style={valueStyle('#ffaa00')}>{stats.peakBandwidthMbps} <span style={{ fontSize: '1.2rem', opacity: 0.7 }}>Mbps</span></div>
        <div style={{ display: 'flex', alignItems: 'center', gap: '5px', fontSize: '0.85rem', color: '#f87171' }}>
          <span>⏰</span>
          <span>At {stats.peakTime} WIB</span>
        </div>
      </div>

      {/* Avg Utilization */}
      <div style={{ ...cardBase, border: '1px solid rgba(34, 197, 94, 0.3)' }}>
        <div style={headerStyle}>
          <span style={titleStyle}>Avg Utilization</span>
          <span style={{ fontSize: '1.5rem' }}>💹</span>
        </div>
        <div style={valueStyle('#22c55e')}>{stats.avgUtilizationPercent}<span style={{ fontSize: '1.2rem', opacity: 0.7 }}>%</span></div>
        <div style={changeStyle(stats.avgChangePercent >= 0, false)}>
          <span>{stats.avgChangePercent >= 0 ? '↗️' : '↘️'}</span>
          <span>{pct(stats.avgChangePercent)} from previous period</span>
        </div>
      </div>

      {/* Total Traffic */}
      <div style={{ ...cardBase, border: '1px solid rgba(255, 0, 102, 0.3)' }}>
        <div style={headerStyle}>
          <span style={titleStyle}>Total Traffic (24h)</span>
          <span style={{ fontSize: '1.5rem' }}>🌐</span>
        </div>
        <div style={valueStyle('#ff0066')}>{formatBytes(stats.totalTrafficBytes)}</div>
        <div style={changeStyle(stats.totalChangePercent >= 0, false)}>
          <span>{stats.totalChangePercent >= 0 ? '↗️' : '↘️'}</span>
          <span>{pct(stats.totalChangePercent)} from yesterday</span>
        </div>
      </div>
    </div>
  );
};

export default BandwidthStatsGrid;
