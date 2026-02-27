import React from 'react';
import { TracingStats } from '../transaction-tracing-types';

interface TracingStatsGridProps {
  stats: TracingStats | null;
}

export const TracingStatsGrid: React.FC<TracingStatsGridProps> = ({ stats }) => {
  if (!stats) return null;

  const formatNumber = (num: number): string => {
    if (num >= 1000) {
      return `${(num / 1000).toFixed(1)}K`;
    }
    return num.toString();
  };

  const formatDuration = (ms: number): string => {
    return `${Math.round(ms)}ms`;
  };

  return (
    <div className="stats-grid">
      {/* Active Traces Card */}
      <div className="stat-card info">
        <div className="stat-header">
          <span className="stat-title">Active Traces</span>
          <span className="stat-icon">🔍</span>
        </div>
        <div className="stat-value">{formatNumber(stats.activeTracesPerMin)}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>Per minute</span>
        </div>
      </div>

      {/* Avg Duration Card */}
      <div className="stat-card success">
        <div className="stat-header">
          <span className="stat-title">Avg Trace Duration</span>
          <span className="stat-icon">⏱️</span>
        </div>
        <div className="stat-value">{formatDuration(stats.avgTraceDurationMs)}</div>
        <div className="stat-change down">
          <span>↘️</span>
          <span>{stats.durationImprovement > 0 ? '+' : ''}{stats.durationImprovement}% Change</span>
        </div>
      </div>

      {/* Slow Traces Card */}
      <div className="stat-card warning">
        <div className="stat-header">
          <span className="stat-title">Slow Traces</span>
          <span className="stat-icon">🐌</span>
        </div>
        <div className="stat-value">{formatNumber(stats.slowTracesCount)}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>{stats.slowTracesPercentage.toFixed(1)}% of total</span>
        </div>
      </div>

      {/* Failed Traces Card */}
      <div className="stat-card critical">
        <div className="stat-header">
          <span className="stat-title">Failed Traces</span>
          <span className="stat-icon">❌</span>
        </div>
        <div className="stat-value">{formatNumber(stats.failedTracesCount)}</div>
        <div className="stat-change down">
          <span>↘️</span>
          <span>{stats.failedTracesRate.toFixed(1)}% error rate</span>
        </div>
      </div>
    </div>
  );
};