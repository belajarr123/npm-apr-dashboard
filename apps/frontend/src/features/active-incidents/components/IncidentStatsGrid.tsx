import React from 'react';
import { IncidentStats } from '../active-incidents-types';

interface IncidentStatsGridProps {
  stats: IncidentStats | null;
}

export const IncidentStatsGrid: React.FC<IncidentStatsGridProps> = ({ stats }) => {
  if (!stats) return null;

  return (
    <div className="stats-grid">
      <div className="stat-card critical">
        <div className="stat-header">
          <span className="stat-title">Critical Incidents</span>
          <span className="stat-icon">🚨</span>
        </div>
        <div className="stat-value">{stats.criticalIncidents}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>+{stats.criticalChange} in last hour</span>
        </div>
      </div>

      <div className="stat-card warning">
        <div className="stat-header">
          <span className="stat-title">Under Investigation</span>
          <span className="stat-icon">🔍</span>
        </div>
        <div className="stat-value">{stats.underInvestigation}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>+{stats.investigationChange} new cases</span>
        </div>
      </div>

      <div className="stat-card info">
        <div className="stat-header">
          <span className="stat-title">Avg Response Time</span>
          <span className="stat-icon">⏱️</span>
        </div>
        <div className="stat-value">{stats.avgResponseTime.toFixed(1)}m</div>
        <div className="stat-change down">
          <span>↘️</span>
          <span>{stats.responseTimeChange.toFixed(1)}m improvement</span>
        </div>
      </div>

      <div className="stat-card success">
        <div className="stat-header">
          <span className="stat-title">Resolved Today</span>
          <span className="stat-icon">✅</span>
        </div>
        <div className="stat-value">{stats.resolvedToday}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>{stats.successRate.toFixed(1)}% success rate</span>
        </div>
      </div>
    </div>
  );
};
