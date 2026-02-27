import React from 'react';
import type { TimelineStats, TimeRange } from '../types';

interface Props {
  stats: TimelineStats;
  timeRange: TimeRange;
}

const RANGE_LABEL: Record<TimeRange, string> = {
  '1h': '1h',
  '6h': '6h',
  '24h': '24h',
  '7d': '7d',
  '30d': '30d',
};

function formatNum(n: number): string {
  if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`;
  if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`;
  return n.toLocaleString();
}

const TimelineStatsGrid: React.FC<Props> = ({ stats, timeRange }) => {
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
      {/* Total Threats */}
      <div style={{ ...cardBase, border: '1px solid rgba(255, 0, 102, 0.3)' }}>
        <div style={headerStyle}>
          <span style={titleStyle}>Total Threats ({RANGE_LABEL[timeRange]})</span>
          <span style={{ fontSize: '1.5rem' }}>📊</span>
        </div>
        <div style={valueStyle('#ff0066')}>{formatNum(stats.totalThreats)}</div>
        <div style={changeStyle(stats.totalChangePercent >= 0, false)}>
          <span>{stats.totalChangePercent >= 0 ? '↗️' : '↘️'}</span>
          <span>{pct(stats.totalChangePercent)} from previous period</span>
        </div>
      </div>

      {/* Peak Hour */}
      <div style={{ ...cardBase, border: '1px solid rgba(255, 170, 0, 0.3)' }}>
        <div style={headerStyle}>
          <span style={titleStyle}>Peak Hour</span>
          <span style={{ fontSize: '1.5rem' }}>⏰</span>
        </div>
        <div style={valueStyle('#ffaa00')}>{stats.peakHour}</div>
        <div style={{ display: 'flex', alignItems: 'center', gap: '5px', fontSize: '0.85rem', color: '#f87171' }}>
          <span>↗️</span>
          <span>{formatNum(stats.peakHourCount)} threats detected</span>
        </div>
      </div>

      {/* Average / Hour */}
      <div style={{ ...cardBase, border: '1px solid rgba(0, 191, 255, 0.3)' }}>
        <div style={headerStyle}>
          <span style={titleStyle}>Average / Hour</span>
          <span style={{ fontSize: '1.5rem' }}>📈</span>
        </div>
        <div style={valueStyle('#00bfff')}>{formatNum(stats.averagePerHour)}</div>
        <div style={changeStyle(stats.averageChangePercent >= 0, false)}>
          <span>{stats.averageChangePercent >= 0 ? '↗️' : '↘️'}</span>
          <span>{pct(stats.averageChangePercent)} from avg</span>
        </div>
      </div>

      {/* Detection Rate */}
      <div style={{ ...cardBase, border: '1px solid rgba(34, 197, 94, 0.3)' }}>
        <div style={headerStyle}>
          <span style={titleStyle}>Detection Rate</span>
          <span style={{ fontSize: '1.5rem' }}>🎯</span>
        </div>
        <div style={valueStyle('#22c55e')}>{stats.detectionRate.toFixed(1)}%</div>
        <div style={changeStyle(stats.detectionRateChange >= 0, true)}>
          <span>{stats.detectionRateChange >= 0 ? '↗️' : '↘️'}</span>
          <span>{pct(stats.detectionRateChange)} improvement</span>
        </div>
      </div>
    </div>
  );
};

export default TimelineStatsGrid;
