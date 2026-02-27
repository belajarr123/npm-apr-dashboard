// components/GeoStatsGrid.tsx

import React from 'react';
import type { GeoStats } from '../types';

interface GeoStatsGridProps {
  stats: GeoStats;
}

export const GeoStatsGrid: React.FC<GeoStatsGridProps> = ({ stats }) => {
  const formatNumber = (num: number): string => {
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
      title: 'Unique Countries',
      value: stats.uniqueCountries,
      icon: '🌍',
      subtitle: 'Global reach',
      className: 'stat-card success',
      trend: 'up',
    },
    {
      title: 'Connections',
      value: formatNumber(stats.connections24h),
      icon: '🔗',
      subtitle: 'Last 24h',
      className: 'stat-card info',
      trend: 'up',
    },
    {
      title: 'High-Risk Countries',
      value: stats.highRiskCountries,
      icon: '⚠️',
      subtitle: stats.blockedCountries > 0 ? `${stats.blockedCountries} blocked` : 'Monitored',
      className: 'stat-card warning',
      trend: stats.highRiskCountries > 5 ? 'up' : 'neutral',
    },
    {
      title: 'Anomalies',
      value: stats.anomalies,
      icon: '🚨',
      subtitle: 'Geographic alerts',
      className: 'stat-card critical',
      trend: stats.anomalies > 10 ? 'down' : 'neutral',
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
