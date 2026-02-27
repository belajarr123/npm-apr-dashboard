import React, { useState } from 'react';
import { useThreatTimeline } from '../hooks/useThreatTimeline';
import { SkeletonLoader } from '../../../shared/ui/SkeletonLoader';
import type { TimeRange } from '../types';
import TimelineStatsGrid from './TimelineStatsGrid';
import TimelineCharts from './TimelineCharts';
import ThreatHeatmap from './ThreatHeatmap';
import TrendCharts from './TrendCharts';
import KeyEventsTimeline from './KeyEventsTimeline';

const TIME_RANGES: { label: string; value: TimeRange }[] = [
  { label: '1 Hour',  value: '1h' },
  { label: '6 Hours', value: '6h' },
  { label: '24 Hours',value: '24h' },
  { label: '7 Days',  value: '7d' },
  { label: '30 Days', value: '30d' },
];

export const ThreatTimelineDashboard: React.FC = () => {
  const [timeRange, setTimeRange] = useState<TimeRange>('7d');
  const { data, isLoading, error } = useThreatTimeline({ timeRange });

  // ── loading ──
  if (isLoading) {
    return (
      <div style={{ padding: '30px' }}>
        <SkeletonLoader type="dashboard" />
      </div>
    );
  }

  // ── error ──
  if (error) {
    return (
      <div style={{ padding: '30px', textAlign: 'center', color: '#ef4444' }}>
        <h3>Error loading threat timeline data</h3>
        <p>{error instanceof Error ? error.message : 'An unknown error occurred'}</p>
      </div>
    );
  }

  // ── empty ──
  if (!data) {
    return (
      <div style={{ padding: '30px', textAlign: 'center', color: '#8891a3' }}>
        <h3>No data available</h3>
      </div>
    );
  }

  // ── format lastUpdate ──
  const lastUpdate = new Date(data.lastUpdate).toLocaleString('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    timeZone: 'Asia/Jakarta',
  });

  return (
    <div style={{ padding: '30px' }}>
      {/* ── Header ── */}
      <h2 style={{
        fontFamily: "'Rajdhani', sans-serif",
        fontSize: '2.5rem',
        marginBottom: '10px',
        background: 'linear-gradient(135deg, #ff6600, #ffaa00)',
        WebkitBackgroundClip: 'text',
        WebkitTextFillColor: 'transparent',
        backgroundClip: 'text',
      }}>
        Threat Timeline Analysis
      </h2>

      <p style={{ color: '#8891a3', marginBottom: '10px', fontSize: '1.1rem' }}>
        Historical threat patterns and trend analysis
      </p>

      <span style={{
        display: 'inline-block',
        padding: '6px 12px',
        background: 'rgba(0, 255, 255, 0.1)',
        border: '1px solid rgba(0, 255, 255, 0.3)',
        borderRadius: '6px',
        fontSize: '0.9rem',
        color: '#00ffff',
        marginBottom: '25px',
      }}>
        ⏱️ Last Update: {lastUpdate} WIB
      </span>

      {/* ── Time Range Selector ── */}
      <div style={{ display: 'flex', gap: '10px', flexWrap: 'wrap', marginBottom: '30px' }}>
        {TIME_RANGES.map(tr => {
          const isActive = timeRange === tr.value;
          return (
            <button
              key={tr.value}
              onClick={() => setTimeRange(tr.value)}
              style={{
                background: isActive ? '#00f0ff' : 'rgba(0, 240, 255, 0.1)',
                border: `1px solid ${isActive ? '#00f0ff' : 'rgba(0, 240, 255, 0.3)'}`,
                color: isActive ? '#0a0e1a' : '#00f0ff',
                padding: '8px 16px',
                borderRadius: '6px',
                cursor: 'pointer',
                fontSize: '0.9rem',
                fontWeight: isActive ? 600 : 400,
                transition: 'all 0.3s ease',
              }}
            >
              {tr.label}
            </button>
          );
        })}
      </div>

      {/* ── Stats ── */}
      <TimelineStatsGrid stats={data.stats} timeRange={timeRange} />

      {/* ── Main + Severity Charts ── */}
      <TimelineCharts
        mainTimeline={data.mainTimeline}
        criticalTimeline={data.criticalTimeline}
        highTimeline={data.highTimeline}
        timeRange={timeRange}
      />

      {/* ── Heatmap ── */}
      <ThreatHeatmap heatmap={data.heatmap} />

      {/* ── Threat Type & Geo Trends ── */}
      <TrendCharts
        threatTypeTrends={data.threatTypeTrends}
        geoTrends={data.geoTrends}
        timeRange={timeRange}
      />

      {/* ── Key Events ── */}
      <KeyEventsTimeline keyEvents={data.keyEvents} />
    </div>
  );
};
