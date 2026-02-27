import React from 'react';
import { ForensicsStats } from '../forensics-types';

interface ForensicsStatsGridProps {
  stats: ForensicsStats;
}

export const ForensicsStatsGrid: React.FC<ForensicsStatsGridProps> = ({ stats }) => {
  const formatChange = (change: number) => {
    if (change > 0) return `+${change}`;
    return `${change}`;
  };

  return (
    <div className="stats-grid">
      <div className="stat-card info">
        <div className="stat-header">
          <span className="stat-title">Active Investigations</span>
          <span className="stat-icon">🔬</span>
        </div>
        <div className="stat-value">{stats.activeInvestigations}</div>
        <div className={`stat-change ${stats.investigationsChange >= 0 ? 'up' : 'down'}`}>
          <span>{stats.investigationsChange >= 0 ? '↗️' : '↘️'}</span>
          <span>{Math.abs(stats.investigationsChange)} {stats.investigationsChange >= 0 ? 'started today' : 'closed today'}</span>
        </div>
      </div>

      <div className="stat-card warning">
        <div className="stat-header">
          <span className="stat-title">Evidence Collected</span>
          <span className="stat-icon">📦</span>
        </div>
        <div className="stat-value">{stats.evidenceCollectedGB} GB</div>
        <div className={`stat-change ${stats.evidenceChange >= 0 ? 'up' : 'down'}`}>
          <span>{stats.evidenceChange >= 0 ? '↗️' : '↘️'}</span>
          <span>{formatChange(stats.evidenceChange)} GB today</span>
        </div>
      </div>

      <div className="stat-card success">
        <div className="stat-header">
          <span className="stat-title">Chain of Custody</span>
          <span className="stat-icon">🔗</span>
        </div>
        <div className="stat-value">100%</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>All intact</span>
        </div>
      </div>

      <div className="stat-card critical">
        <div className="stat-header">
          <span className="stat-title">Pending Analysis</span>
          <span className="stat-icon">⏳</span>
        </div>
        <div className="stat-value">{stats.pendingAnalysis}</div>
        <div className={`stat-change ${stats.analysisChange >= 0 ? 'up' : 'down'}`}>
          <span>{stats.analysisChange >= 0 ? '↗️' : '↘️'}</span>
          <span>Artifacts queued</span>
        </div>
      </div>
    </div>
  );
};
