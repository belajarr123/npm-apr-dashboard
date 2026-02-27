import React from 'react';
import { MappingStats } from '../types';

interface MappingStatsGridProps {
  stats: MappingStats;
}

export const MappingStatsGrid: React.FC<MappingStatsGridProps> = ({ stats }) => {
  return (
    <div className="stats-grid">
      <div className="stat-card success">
        <div className="stat-header">
          <span className="stat-title">Discovered Devices</span>
          <span className="stat-icon">🔍</span>
        </div>
        <div className="stat-value">{stats.discoveredDevices.toLocaleString()}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>100% mapped</span>
        </div>
      </div>

      <div className="stat-card info">
        <div className="stat-header">
          <span className="stat-title">Network Segments</span>
          <span className="stat-icon">🗺️</span>
        </div>
        <div className="stat-value">{stats.networkSegments}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>Active segments</span>
        </div>
      </div>

      <div className="stat-card warning">
        <div className="stat-header">
          <span className="stat-title">Active Scans</span>
          <span className="stat-icon">📡</span>
        </div>
        <div className="stat-value">{stats.activeScans}</div>
        <div className="stat-change up">
          <span>↗️</span>
          <span>In progress</span>
        </div>
      </div>

      <div className="stat-card critical">
        <div className="stat-header">
          <span className="stat-title">Unmapped Devices</span>
          <span className="stat-icon">❓</span>
        </div>
        <div className="stat-value">{stats.unmappedDevices}</div>
        <div className="stat-change down">
          <span>↘️</span>
          <span>Needs attention</span>
        </div>
      </div>
    </div>
  );
};
