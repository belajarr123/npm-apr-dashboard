import React from 'react';
import { useActiveThreats } from '../hooks/useActiveThreats';
import { SkeletonLoader } from '../../../shared/ui/SkeletonLoader';
import ThreatStatsGrid from './ThreatStatsGrid';
import ThreatCharts from './ThreatCharts';
import ThreatFeedTable from './ThreatFeedTable';
import ThreatActorsTables from './ThreatActorsTables';

export const ActiveThreatsDashboard: React.FC = () => {
  const { data, isLoading, error } = useActiveThreats();

  // ── Loading ─────────────────────────────────────────────────────────────
  if (isLoading) {
    return (
      <div style={{ padding: '30px' }}>
        <SkeletonLoader type="dashboard" />
      </div>
    );
  }

  // ── Error ───────────────────────────────────────────────────────────────
  if (error) {
    return (
      <div style={{ padding: '30px', textAlign: 'center', color: '#ef4444' }}>
        <h3>Error loading active threats data</h3>
        <p>{error instanceof Error ? error.message : 'An unknown error occurred'}</p>
      </div>
    );
  }

  // ── Empty ───────────────────────────────────────────────────────────────
  if (!data) {
    return (
      <div style={{ padding: '30px', textAlign: 'center', color: '#8891a3' }}>
        <h3>No data available</h3>
      </div>
    );
  }

  // ── Format lastUpdate timestamp ─────────────────────────────────────────
  const lastUpdateStr = (() => {
    const d = new Date(data.lastUpdate);
    const dd = d.getDate().toString().padStart(2, '0');
    const mm = ['Jan','Feb','Mar','Apr','May','Jun','Jul','Aug','Sep','Oct','Nov','Dec'][d.getMonth()];
    const yyyy = d.getFullYear();
    const hh = d.getHours().toString().padStart(2, '0');
    const min = d.getMinutes().toString().padStart(2, '0');
    const ss = d.getSeconds().toString().padStart(2, '0');
    return `${dd} ${mm} ${yyyy}, ${hh}:${min}:${ss} WIB`;
  })();

  // ── Render ──────────────────────────────────────────────────────────────
  return (
    <div style={{ padding: '30px' }}>
      {/* Header */}
      <h2 style={{
        fontFamily: "'Rajdhani', sans-serif",
        fontSize: '2.5rem',
        marginBottom: '10px',
        background: 'linear-gradient(135deg, #ff0066, #ff6600)',
        WebkitBackgroundClip: 'text',
        WebkitTextFillColor: 'transparent',
        backgroundClip: 'text',
      }}>
        Active Threats Dashboard
      </h2>

      <p style={{ color: '#8891a3', marginBottom: '10px', fontSize: '1.1rem' }}>
        Real-time monitoring of active security threats detected by Zeek &amp; Suricata
      </p>

      <span style={{
        display: 'inline-block',
        padding: '6px 12px',
        background: 'rgba(0, 255, 255, 0.1)',
        border: '1px solid rgba(0, 255, 255, 0.3)',
        borderRadius: '6px',
        fontSize: '0.9rem',
        color: '#00ffff',
        marginBottom: '30px',
      }}>
        ⏱️ Last Update: {lastUpdateStr}
      </span>

      {/* Stats Grid */}
      <ThreatStatsGrid stats={data.stats} />

      {/* Charts */}
      <ThreatCharts
        threatTypes={data.threatTypes}
        sourceTimeline={data.sourceTimeline}
        severityDist={data.severityDist}
      />

      {/* Real-time Threat Feed */}
      <ThreatFeedTable entries={data.threatFeed} />

      {/* Top Threat Actors + Attack Vectors */}
      <ThreatActorsTables
        actors={data.threatActors}
        vectors={data.attackVectors}
      />
    </div>
  );
};
