import React from 'react';
import { NetworkStats } from '../types';

interface NetworkStatsGridProps {
  stats: NetworkStats;
}

/**
 * Format a number to short notation: 1247 → "1.2K", 234000 → "234K", 1200000 → "1.2M"
 */
const formatShort = (value: number): string => {
  if (value >= 1_000_000) return `${(value / 1_000_000).toFixed(1)}M`;
  if (value >= 1_000)     return `${(value / 1_000).toFixed(0)}K`;
  return `${value}`;
};

/**
 * Format delta for connections: show "0.5K increase" or "2K decrease"
 */
const formatDelta = (delta: number): string => {
  const abs = Math.abs(delta);
  return formatShort(abs);
};

export const NetworkStatsGrid: React.FC<NetworkStatsGridProps> = ({ stats }) => {
  return (
    <div className="stats-grid">

      {/* Total Devices */}
      <div className="stat-card success">
        <div className="stat-header">
          <span className="stat-title">Total Devices</span>
          <span className="stat-icon">🖥️</span>
        </div>
        <div className="stat-value">
          {stats.totalDevices.toLocaleString()}
        </div>
        <div className={`stat-change ${stats.devicesDelta >= 0 ? 'up' : 'down'}`}>
          <span>{stats.devicesDelta >= 0 ? '↗️' : '↘️'}</span>
          <span>
            {stats.devicesDelta === 0
              ? '0 new today'
              : `${stats.devicesDelta >= 0 ? '+' : '-'}${Math.abs(stats.devicesDelta)} ${stats.devicesDelta >= 0 ? 'new' : 'removed'} today`}
          </span>
        </div>
      </div>

      {/* Network Bandwidth */}
      <div className="stat-card info">
        <div className="stat-header">
          <span className="stat-title">Network Bandwidth</span>
          <span className="stat-icon">📊</span>
        </div>
        <div className="stat-value">
          {stats.bandwidthGbps.toFixed(1)} Gbps
        </div>
        <div className={`stat-change ${stats.bandwidthPercent < 80 ? 'up' : 'down'}`}>
          <span>{stats.bandwidthPercent < 80 ? '↗️' : '⚠️'}</span>
          <span>{stats.bandwidthPercent}% utilization</span>
        </div>
      </div>

      {/* Active Connections */}
      <div className="stat-card warning">
        <div className="stat-header">
          <span className="stat-title">Active Connections</span>
          <span className="stat-icon">🔗</span>
        </div>
        <div className="stat-value">
          {formatShort(stats.activeConnections)}
        </div>
        <div className={`stat-change ${stats.connectionsDelta >= 0 ? 'up' : 'down'}`}>
          <span>{stats.connectionsDelta >= 0 ? '↗️' : '↘️'}</span>
          <span>
            {stats.connectionsDelta === 0
              ? 'No change'
              : `${stats.connectionsDelta >= 0 ? '+' : '-'}${formatDelta(stats.connectionsDelta)} ${stats.connectionsDelta >= 0 ? 'increase' : 'decrease'}`}
          </span>
        </div>
      </div>

      {/* Network Issues */}
      <div className="stat-card critical">
        <div className="stat-header">
          <span className="stat-title">Network Issues</span>
          <span className="stat-icon">⚠️</span>
        </div>
        <div className="stat-value">
          {stats.networkIssues}
        </div>
        <div className={`stat-change ${stats.issuesResolved > 0 ? 'down' : 'up'}`}>
          <span>{stats.issuesResolved > 0 ? '↘️' : '↗️'}</span>
          <span>
            {stats.issuesResolved > 0
              ? `-${stats.issuesResolved} resolved`
              : stats.networkIssues === 0
              ? 'monitoring'
              : `${stats.networkIssues} active`}
          </span>
        </div>
      </div>

    </div>
  );
};
