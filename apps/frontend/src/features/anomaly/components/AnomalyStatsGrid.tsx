import React from 'react';
import type { AnomalyStats } from '../types';

interface AnomalyStatsGridProps {
  stats: AnomalyStats;
}

export const AnomalyStatsGrid: React.FC<AnomalyStatsGridProps> = ({ stats }) => {
  return (
    <div className="stats-grid">
      <div className="stat-card critical">
        <div className="stat-header">
          <span className="stat-title">Active Anomalies</span>
          <span className="stat-icon">🚨</span>
        </div>
        <div className="stat-value">{stats.activeAnomalies}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>+{stats.newAnomalies} new</span>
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
          <span>Being analyzed</span>
        </div>
      </div>

      <div className="stat-card success">
        <div className="stat-header">
          <span className="stat-title">Resolved (24h)</span>
          <span className="stat-icon">✅</span>
        </div>
        <div className="stat-value">{stats.resolved24h}</div>
        <div className="stat-change down">
          <span>↘️</span>
          <span>{stats.falsePositives24h} false positives</span>
        </div>
      </div>

      <div className="stat-card info">
        <div className="stat-header">
          <span className="stat-title">Detection Rate</span>
          <span className="stat-icon">🎯</span>
        </div>
        <div className="stat-value">{stats.detectionRate.toFixed(1)}%</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>Accuracy</span>
        </div>
      </div>
    </div>
  );
};
