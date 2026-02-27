import React from 'react';
import type { SessionStats } from '../types';

interface SessionStatsGridProps {
  stats: SessionStats;
}

export const SessionStatsGrid: React.FC<SessionStatsGridProps> = ({ stats }) => {
  const formatDuration = (seconds: number): string => {
    if (seconds < 60) return `${Math.round(seconds)}s`;
    return `${Math.round(seconds / 60)}m`;
  };


  return (
    <div className="stats-grid">
      <div className="stat-card success">
        <div className="stat-header">
          <span className="stat-title">Active Sessions</span>
          <span className="stat-icon">🔗</span>
        </div>
        <div className="stat-value">{stats.activeSessions.toLocaleString()}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>Live connections</span>
        </div>
      </div>

      <div className="stat-card info">
        <div className="stat-header">
          <span className="stat-title">Avg Duration</span>
          <span className="stat-icon">⏱️</span>
        </div>
        <div className="stat-value">{formatDuration(stats.avgDuration)}</div>
        <div className="stat-change down">
          <span>↘️</span>
          <span>Per session</span>
        </div>
      </div>

      <div className="stat-card warning">
        <div className="stat-header">
          <span className="stat-title">Long Sessions</span>
          <span className="stat-icon">⏰</span>
        </div>
        <div className="stat-value">{stats.longSessions.toLocaleString()}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>&gt; 1 hour</span>
        </div>
      </div>

      <div className="stat-card critical">
        <div className="stat-header">
          <span className="stat-title">Failed Sessions</span>
          <span className="stat-icon">❌</span>
        </div>
        <div className="stat-value">{stats.failedSessions.toLocaleString()}</div>
        <div className="stat-change down">
          <span>↘️</span>
          <span>Connection errors</span>
        </div>
      </div>
    </div>
  );
};