import React, { useState } from 'react';
import { useASNTracking } from '../hooks/useASNTracking';
import { ASNStatsGrid } from './ASNStatsGrid';
import { TopASNsTable } from './TopASNsTable';
import { ASNCharts } from './ASNCharts';
import { SuspiciousASNTable } from './SuspiciousASNTable';
import { SkeletonLoader } from '@/shared/ui/SkeletonLoader';
import type { ASNFilters } from '../types';

export const ASNTrackingDashboard: React.FC = () => {
  const [filters, setFilters] = useState<ASNFilters>({
    reputation: 'all',
    country: 'all',
    search: '',
  });

  const { data, loading, error } = useASNTracking(filters);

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

  if (loading && !data) {
    return (
      <div className="dashboard-container">
        <SkeletonLoader type="dashboard" />
      </div>
    );
  }

  if (error) {
    return (
      <div className="dashboard-container">
        <div style={{ padding: '40px', textAlign: 'center', background: 'var(--bg-secondary)', borderRadius: '12px' }}>
          <span style={{ fontSize: '48px' }}>⚠️</span>
          <h3 style={{ marginTop: '16px', color: 'var(--text-primary)' }}>Error Loading Data</h3>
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
          background: 'linear-gradient(135deg, #ff6600, #ff00aa)',
          WebkitBackgroundClip: 'text',
          WebkitTextFillColor: 'transparent',
        }}>
          ASN (Autonomous System) Tracking
        </h2>
        <p style={{ color: 'var(--text-secondary)', marginBottom: '10px', fontSize: '1.1rem' }}>
          Monitor and analyze traffic by Autonomous System Numbers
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
            Reputation
          </label>
          <select
            value={filters.reputation}
            onChange={(e) => setFilters({ ...filters, reputation: e.target.value })}
            style={{
              width: '100%',
              padding: '8px 12px',
              background: 'var(--bg-tertiary)',
              border: '1px solid var(--border-color)',
              borderRadius: '6px',
              color: 'var(--text-primary)',
            }}
          >
            <option value="all">All Reputation</option>
            <option value="good">Good</option>
            <option value="neutral">Neutral</option>
            <option value="bad">Bad</option>
          </select>
        </div>

        <div style={{ flex: '1 1 200px' }}>
          <label style={{ display: 'block', marginBottom: '6px', fontSize: '0.9rem', color: 'var(--text-secondary)' }}>
            Country
          </label>
          <select
            value={filters.country}
            onChange={(e) => setFilters({ ...filters, country: e.target.value })}
            style={{
              width: '100%',
              padding: '8px 12px',
              background: 'var(--bg-tertiary)',
              border: '1px solid var(--border-color)',
              borderRadius: '6px',
              color: 'var(--text-primary)',
            }}
          >
            <option value="all">All Countries</option>
            <option value="US">United States</option>
            <option value="CN">China</option>
            <option value="RU">Russia</option>
            <option value="DE">Germany</option>
            <option value="GB">United Kingdom</option>
          </select>
        </div>
      </div>

      <ASNStatsGrid stats={data.stats} />
      <TopASNsTable topASNs={data.topASNs} />
      <ASNCharts trafficByASN={data.trafficByASN} asnDistribution={data.asnDistribution} />
      <SuspiciousASNTable suspiciousActivity={data.suspiciousActivity} />
    </div>
  );
};
