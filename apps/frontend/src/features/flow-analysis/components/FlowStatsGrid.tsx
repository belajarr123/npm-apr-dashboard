import React from 'react';
import { FlowStats } from '../flow-types';

interface FlowStatsGridProps {
  stats: FlowStats;
}

export const FlowStatsGrid: React.FC<FlowStatsGridProps> = ({ stats }) => {
  const formatNumber = (num: number): string => {
    if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(1)}K`;
    return num.toLocaleString();
  };

  const formatBytes = (bytes: number): string => {
    if (bytes >= 1000000000) return `${(bytes / 1000000000).toFixed(0)} GB`;
    if (bytes >= 1000000) return `${(bytes / 1000000).toFixed(0)} MB`;
    if (bytes >= 1000) return `${(bytes / 1000).toFixed(0)} KB`;
    return `${bytes} B`;
  };

  return (
    <div className="stats-grid">
      <div className="stat-card info">
        <div className="stat-header">
          <span className="stat-title">Active Flows</span>
          <span className="stat-icon">🌊</span>
        </div>
        <div className="stat-value">{formatNumber(stats.activeFlows)}</div>
        <div className={`stat-change ${stats.activeFlowsChange > 0 ? 'up' : 'down'}`}>
          <span>{stats.activeFlowsChange > 0 ? '↗️' : '↘️'}</span>
          <span>{Math.abs(stats.activeFlowsChange) > 0 ? `${formatNumber(Math.abs(stats.activeFlowsChange))} from last hour` : 'No change'}</span>
        </div>
      </div>

      <div className="stat-card warning">
        <div className="stat-header">
          <span className="stat-title">Flows/Second</span>
          <span className="stat-icon">📊</span>
        </div>
        <div className="stat-value">{formatNumber(stats.flowsPerSecond)}</div>
        <div className={`stat-change ${stats.flowsPerSecChange > 0 ? 'up' : 'down'}`}>
          <span>{stats.flowsPerSecChange > 0 ? '↗️' : '↘️'}</span>
          <span>Peak traffic</span>
        </div>
      </div>

      <div className="stat-card success">
        <div className="stat-header">
          <span className="stat-title">Avg Flow Duration</span>
          <span className="stat-icon">⏱️</span>
        </div>
        <div className="stat-value">{stats.avgFlowDuration.toFixed(1)}s</div>
        <div className={`stat-change ${stats.avgDurationChange < 0 ? 'down' : 'up'}`}>
          <span>{stats.avgDurationChange < 0 ? '↘️' : '↗️'}</span>
          <span>{Math.abs(stats.avgDurationChange).toFixed(1)}s {stats.avgDurationChange < 0 ? 'shorter' : 'longer'}</span>
        </div>
      </div>

      <div className="stat-card critical">
        <div className="stat-header">
          <span className="stat-title">Total Traffic (1h)</span>
          <span className="stat-icon">📈</span>
        </div>
        <div className="stat-value">{formatBytes(stats.totalTrafficBytes)}</div>
        <div className={`stat-change ${stats.totalTrafficChange > 0 ? 'up' : 'down'}`}>
          <span>{stats.totalTrafficChange > 0 ? '↗️' : '↘️'}</span>
          <span>{formatBytes(Math.abs(stats.totalTrafficChange))} {stats.totalTrafficChange > 0 ? 'increase' : 'decrease'}</span>
        </div>
      </div>
    </div>
  );
};
