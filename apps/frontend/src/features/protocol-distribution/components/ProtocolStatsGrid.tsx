import React from 'react';
import { ProtocolStats } from '../protocol-distribution-types';

interface ProtocolStatsGridProps {
  stats: ProtocolStats;
}

export const ProtocolStatsGrid: React.FC<ProtocolStatsGridProps> = ({ stats }) => {
  return (
    <div className="stats-grid">
      <div className="stat-card info">
        <div className="stat-header">
          <span className="stat-title">Dominant Protocol</span>
          <span className="stat-icon">👑</span>
        </div>
        <div className="stat-value">{stats.dominantProtocol}</div>
        <div className="stat-change up">
          <span>📊</span>
          <span>{stats.dominantPercent}% of traffic</span>
        </div>
      </div>

      <div className="stat-card warning">
        <div className="stat-header">
          <span className="stat-title">Active Protocols</span>
          <span className="stat-icon">🔢</span>
        </div>
        <div className="stat-value">{stats.activeProtocols}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>Different protocols</span>
        </div>
      </div>

      <div className="stat-card success">
        <div className="stat-header">
          <span className="stat-title">Application Layer</span>
          <span className="stat-icon">📡</span>
        </div>
        <div className="stat-value">{stats.applicationPercent.toFixed(1)}%</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>Layer 7 traffic</span>
        </div>
      </div>

      <div className="stat-card critical">
        <div className="stat-header">
          <span className="stat-title">Encrypted Traffic</span>
          <span className="stat-icon">🔒</span>
        </div>
        <div className="stat-value">{stats.encryptedPercent.toFixed(1)}%</div>
        <div className={`stat-change ${stats.encryptedChange >= 0 ? 'up' : 'down'}`}>
          <span>{stats.encryptedChange >= 0 ? '↗️' : '↘️'}</span>
          <span>{stats.encryptedChange >= 0 ? '+' : ''}{stats.encryptedChange.toFixed(1)}% {stats.encryptedChange >= 0 ? 'increase' : 'decrease'}</span>
        </div>
      </div>
    </div>
  );
};
