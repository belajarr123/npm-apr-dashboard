import React from 'react';
import type { AssetStats } from '../types';

interface AssetStatsGridProps {
  stats: AssetStats;
}

export const AssetStatsGrid: React.FC<AssetStatsGridProps> = ({ stats }) => {
  return (
    <div className="stats-grid">
      <div className="stat-card success">
        <div className="stat-header">
          <span className="stat-title">Total Assets</span>
          <span className="stat-icon">📦</span>
        </div>
        <div className="stat-value">{stats.totalAssets.toLocaleString()}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>+{stats.newAssetsToday} new today</span>
        </div>
      </div>

      <div className="stat-card info">
        <div className="stat-header">
          <span className="stat-title">Critical Assets</span>
          <span className="stat-icon">⚡</span>
        </div>
        <div className="stat-value">{stats.criticalAssets.toLocaleString()}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>High priority</span>
        </div>
      </div>

      <div className="stat-card success">
        <div className="stat-header">
          <span className="stat-title">Online Assets</span>
          <span className="stat-icon">🟢</span>
        </div>
        <div className="stat-value">{stats.onlineAssets.toLocaleString()}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>Active now</span>
        </div>
      </div>

      <div className="stat-card critical">
        <div className="stat-header">
          <span className="stat-title">Offline Assets</span>
          <span className="stat-icon">🔴</span>
        </div>
        <div className="stat-value">{stats.offlineAssets.toLocaleString()}</div>
        <div className="stat-change down">
          <span>↘️</span>
          <span>Not responding</span>
        </div>
      </div>
    </div>
  );
};
