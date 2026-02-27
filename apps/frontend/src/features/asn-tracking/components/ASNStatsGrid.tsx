import React from 'react';
import type { ASNStats } from '../types';

interface ASNStatsGridProps {
  stats: ASNStats;
}

export const ASNStatsGrid: React.FC<ASNStatsGridProps> = ({ stats }) => {
  const formatNumber = (num: number): string => {
    if (num >= 1000000) {
      return (num / 1000000).toFixed(1) + 'M';
    }
    if (num >= 1000) {
      return (num / 1000).toFixed(1) + 'K';
    }
    return num.toString();
  };

  return (
    <div className="stats-grid">
      <div className="stat-card success">
        <div className="stat-header">
          <span className="stat-title">Unique ASNs</span>
          <span className="stat-icon">🏢</span>
        </div>
        <div className="stat-value">{stats.uniqueASNs.toLocaleString()}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>+{stats.newASNsToday} new today</span>
        </div>
      </div>

      <div className="stat-card info">
        <div className="stat-header">
          <span className="stat-title">Total Networks</span>
          <span className="stat-icon">🌐</span>
        </div>
        <div className="stat-value">{formatNumber(stats.totalNetworks)}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>IP ranges</span>
        </div>
      </div>

      <div className="stat-card warning">
        <div className="stat-header">
          <span className="stat-title">Suspicious ASNs</span>
          <span className="stat-icon">⚠️</span>
        </div>
        <div className="stat-value">{stats.suspiciousASNs.toLocaleString()}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>Under review</span>
        </div>
      </div>

      <div className="stat-card critical">
        <div className="stat-header">
          <span className="stat-title">Blocked ASNs</span>
          <span className="stat-icon">🚫</span>
        </div>
        <div className="stat-value">{stats.blockedASNs.toLocaleString()}</div>
        <div className="stat-change down">
          <span>↘️</span>
          <span>Blacklisted</span>
        </div>
      </div>
    </div>
  );
};
