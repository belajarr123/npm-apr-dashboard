// components/DPIStatsGrid.tsx

import React from 'react';
import type { DPIStats } from '../types';

interface DPIStatsGridProps {
  stats: DPIStats;
}

export const DPIStatsGrid: React.FC<DPIStatsGridProps> = ({ stats }) => {
  const formatNumber = (num: number): string => {
    if (num >= 1000000000) {
      return `${(num / 1000000000).toFixed(1)}B`;
    }
    if (num >= 1000000) {
      return `${(num / 1000000).toFixed(1)}M`;
    }
    if (num >= 1000) {
      return `${(num / 1000).toFixed(1)}K`;
    }
    return num.toString();
  };

  const statCards = [
    {
      title: 'Packets Analyzed',
      value: formatNumber(stats.packetsLast24h),
      icon: '📦',
      subtitle: 'Last 24h',
      className: 'stat-card success',
      trend: 'up',
    },
    {
      title: 'Protocols Detected',
      value: stats.protocolsDetected,
      icon: '🌐',
      subtitle: 'Active protocols',
      className: 'stat-card info',
      trend: 'up',
    },
    {
      title: 'Suspicious Patterns',
      value: stats.suspiciousPatterns,
      icon: '⚠️',
      subtitle: 'Anomalies found',
      className: 'stat-card warning',
      trend: stats.suspiciousPatterns > 100 ? 'up' : 'neutral',
    },
    {
      title: 'Malicious Payloads',
      value: stats.maliciousPayloads,
      icon: '🚨',
      subtitle: stats.blockedPackets > 0 ? `${stats.blockedPackets} blocked` : 'Blocked',
      className: 'stat-card critical',
      trend: 'down',
    },
  ];

  return (
    <div className="stats-grid">
      {statCards.map((card, index) => (
        <div key={index} className={card.className}>
          <div className="stat-header">
            <span className="stat-title">{card.title}</span>
            <span className="stat-icon">{card.icon}</span>
          </div>
          <div className="stat-value">{card.value}</div>
          <div className={`stat-change ${card.trend}`}>
            {card.trend === 'up' && <span>↗️</span>}
            {card.trend === 'down' && <span>↘️</span>}
            <span>{card.subtitle}</span>
          </div>
        </div>
      ))}
    </div>
  );
};
