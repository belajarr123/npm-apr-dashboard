import React from 'react';
import { APMStats } from '../apm-types';

interface APMStatsGridProps {
  stats: APMStats | null;
}

export const APMStatsGrid: React.FC<APMStatsGridProps> = ({ stats }) => {
  if (!stats) return null;

  const formatNumber = (num: number): string => {
    if (num >= 1000) {
      return `${(num / 1000).toFixed(1)}K`;
    }
    return num.toString();
  };

  return (
    <div className="stats-grid">
      <div className="stat-card success">
        <div className="stat-header">
          <span className="stat-title">Overall Health</span>
          <span className="stat-icon">💚</span>
        </div>
        <div className="stat-value">{stats.overall_health.toFixed(1)}%</div>
        <div className={`stat-change ${stats.health_change >= 0 ? 'up' : 'down'}`}>
          <span>{stats.health_change >= 0 ? '↗️' : '↘️'}</span>
          <span>{stats.health_change >= 0 ? '+' : ''}{stats.health_change.toFixed(1)}% from yesterday</span>
        </div>
      </div>

      <div className="stat-card info">
        <div className="stat-header">
          <span className="stat-title">Avg Response Time</span>
          <span className="stat-icon">⚡</span>
        </div>
        <div className="stat-value">{stats.avg_response_time}ms</div>
        <div className={`stat-change ${stats.response_change >= 0 ? 'up' : 'down'}`}>
          <span>{stats.response_change >= 0 ? '↗️' : '↘️'}</span>
          <span>{stats.response_change >= 0 ? '+' : ''}{stats.response_change}ms {stats.response_change < 0 ? 'improvement' : 'slower'}</span>
        </div>
      </div>

      <div className="stat-card warning">
        <div className="stat-header">
          <span className="stat-title">Error Rate</span>
          <span className="stat-icon">⚠️</span>
        </div>
        <div className="stat-value">{stats.error_rate.toFixed(2)}%</div>
        <div className={`stat-change ${stats.error_rate_change >= 0 ? 'up' : 'down'}`}>
          <span>{stats.error_rate_change >= 0 ? '↗️' : '↘️'}</span>
          <span>{stats.error_rate_change >= 0 ? '+' : ''}{stats.error_rate_change.toFixed(2)}% spike</span>
        </div>
      </div>

      <div className="stat-card critical">
        <div className="stat-header">
          <span className="stat-title">Active Users</span>
          <span className="stat-icon">👥</span>
        </div>
        <div className="stat-value">{formatNumber(stats.active_users)}</div>
        <div className={`stat-change ${stats.active_user_change >= 0 ? 'up' : 'down'}`}>
          <span>{stats.active_user_change >= 0 ? '↗️' : '↘️'}</span>
          <span>{stats.active_user_change >= 0 ? '+' : ''}{formatNumber(stats.active_user_change)} peak hour</span>
        </div>
      </div>
    </div>
  );
};
