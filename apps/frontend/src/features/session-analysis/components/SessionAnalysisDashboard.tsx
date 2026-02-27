import React, { useState } from 'react';
import { useSessionAnalysis } from '../hooks/useSessionAnalysis';
import { SessionStatsGrid } from './SessionStatsGrid';
import { ActiveSessionsTable } from './ActiveSessionsTable';
import { LongSessionsTable } from './LongSessionsTable';
import { SessionCharts } from './SessionCharts';
import { SkeletonLoader } from '@/shared/ui/SkeletonLoader';
import type { SessionFilters } from '../types';

export const SessionAnalysisDashboard: React.FC = () => {
  const [filters, setFilters] = useState<SessionFilters>({
    protocol: 'all',
    state: 'all',
    search: '',
  });

  const { data, loading, error } = useSessionAnalysis(filters);

  const formatLastUpdate = (dateString: string): string => {
    const date = new Date(dateString);
    return date.toLocaleString('id-ID', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    });
  };

  if (loading && !data) return <div className="dashboard-container"><SkeletonLoader type="dashboard" /></div>;
  if (error) {
    return (
      <div className="dashboard-container">
        <div style={{ padding: '40px', textAlign: 'center', background: 'var(--bg-secondary)', borderRadius: '12px' }}>
          <span style={{ fontSize: '48px' }}>⚠️</span>
          <h3 style={{ marginTop: '16px' }}>Error Loading Data</h3>
          <p style={{ color: 'var(--text-secondary)', marginTop: '8px' }}>{error.message}</p>
        </div>
      </div>
    );
  }
  if (!data) return null;

  return (
    <div className="dashboard-container">
      <div style={{ marginBottom: '24px' }}>
        <h2 style={{
          fontFamily: "'Rajdhani', sans-serif",
          fontSize: '2.5rem',
          marginBottom: '10px',
          background: 'linear-gradient(135deg, #00ff88, #ffaa00)',
          WebkitBackgroundClip: 'text',
          WebkitTextFillColor: 'transparent',
        }}>
          Network Session Analysis
        </h2>
        <p style={{ color: 'var(--text-secondary)', marginBottom: '10px', fontSize: '1.1rem' }}>
          Monitor and analyze network sessions and connections
        </p>
        <span className="last-update">⏱️ Last Update: {formatLastUpdate(data.lastUpdate)} WIB</span>
      </div>

      <div style={{
        marginBottom: '24px',
        padding: '16px',
        background: 'var(--bg-secondary)',
        borderRadius: '12px',
        border: '1px solid var(--border-color)',
        display: 'flex',
        gap: '12px',
        flexWrap: 'wrap',
      }}>
        <div style={{ flex: '1 1 200px' }}>
          <label style={{ display: 'block', marginBottom: '6px', fontSize: '0.9rem', color: 'var(--text-secondary)' }}>
            Protocol
          </label>
          <select
            value={filters.protocol}
            onChange={(e) => setFilters({ ...filters, protocol: e.target.value })}
            style={{
              width: '100%',
              padding: '8px 12px',
              background: 'var(--bg-tertiary)',
              border: '1px solid var(--border-color)',
              borderRadius: '6px',
              color: 'var(--text-primary)',
            }}
          >
            <option value="all">All Protocols</option>
            <option value="http">HTTP</option>
            <option value="https">HTTPS</option>
            <option value="ssh">SSH</option>
            <option value="dns">DNS</option>
          </select>
        </div>

        <div style={{ flex: '1 1 200px' }}>
          <label style={{ display: 'block', marginBottom: '6px', fontSize: '0.9rem', color: 'var(--text-secondary)' }}>
            State
          </label>
          <select
            value={filters.state}
            onChange={(e) => setFilters({ ...filters, state: e.target.value })}
            style={{
              width: '100%',
              padding: '8px 12px',
              background: 'var(--bg-tertiary)',
              border: '1px solid var(--border-color)',
              borderRadius: '6px',
              color: 'var(--text-primary)',
            }}
          >
            <option value="all">All States</option>
            <option value="established">Established</option>
            <option value="suspicious">Suspicious</option>
            <option value="closed">Closed</option>
          </select>
        </div>
      </div>

      <SessionStatsGrid stats={data.stats} />
      <ActiveSessionsTable sessions={data.activeSessions} />
      <SessionCharts sessionTimeline={data.sessionTimeline} protocolDist={data.protocolDist} />
      <LongSessionsTable longSessions={data.longSessions} />
    </div>
  );
};
