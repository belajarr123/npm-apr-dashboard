import React from 'react';
import { TopTalkerStats } from '../top-talker-types';

interface TopTalkerStatsGridProps {
  stats: TopTalkerStats;
}

export const TopTalkerStatsGrid: React.FC<TopTalkerStatsGridProps> = ({ stats }) => {
  const formatNumber = (num: number): string => {
    if (num >= 1000000) return `${(num / 1000000).toFixed(1)}M`;
    if (num >= 1000) return `${(num / 1000).toFixed(1)}K`;
    return num.toLocaleString();
  };

  const formatBytes = (bytes: number): string => {
    if (bytes >= 1000000000) return `${(bytes / 1000000000).toFixed(1)} GB`;
    if (bytes >= 1000000) return `${(bytes / 1000000).toFixed(1)} MB`;
    if (bytes >= 1000) return `${(bytes / 1000).toFixed(1)} KB`;
    return `${bytes} B`;
  };

  return (
    <div className="stats-grid">
      <div className="stat-card info">
        <div className="stat-header">
          <span className="stat-title">Total Hosts</span>
          <span className="stat-icon">💻</span>
        </div>
        <div className="stat-value">{formatNumber(stats.totalHosts)}</div>
        <div className={`stat-change ${stats.totalHostsChange > 0 ? 'up' : 'down'}`}>
          <span>{stats.totalHostsChange > 0 ? '↗️' : '↘️'}</span>
          <span>{formatNumber(Math.abs(stats.totalHostsChange))} {stats.totalHostsChange > 0 ? 'increase' : 'decrease'}</span>
        </div>
      </div>

      <div className="stat-card warning">
        <div className="stat-header">
          <span className="stat-title">Conversations</span>
          <span className="stat-icon">💬</span>
        </div>
        <div className="stat-value">{formatNumber(stats.totalConversations)}</div>
        <div className={`stat-change ${stats.conversationsChange > 0 ? 'up' : 'down'}`}>
          <span>{stats.conversationsChange > 0 ? '↗️' : '↘️'}</span>
          <span>{formatNumber(Math.abs(stats.conversationsChange))} {stats.conversationsChange > 0 ? 'more' : 'less'}</span>
        </div>
      </div>

      <div className="stat-card success">
        <div className="stat-header">
          <span className="stat-title">Total Traffic</span>
          <span className="stat-icon">📊</span>
        </div>
        <div className="stat-value">{formatBytes(stats.totalTrafficBytes)}</div>
        <div className={`stat-change ${stats.trafficChange > 0 ? 'up' : 'down'}`}>
          <span>{stats.trafficChange > 0 ? '↗️' : '↘️'}</span>
          <span>{formatBytes(Math.abs(stats.trafficChange))} change</span>
        </div>
      </div>

      <div className="stat-card critical">
        <div className="stat-header">
          <span className="stat-title">Avg/Host</span>
          <span className="stat-icon">📈</span>
        </div>
        <div className="stat-value">{formatBytes(stats.avgBytesPerHost)}</div>
        <div className={`stat-change ${stats.avgBytesChange > 0 ? 'up' : 'down'}`}>
          <span>{stats.avgBytesChange > 0 ? '↗️' : '↘️'}</span>
          <span>{formatBytes(Math.abs(stats.avgBytesChange))} change</span>
        </div>
      </div>
    </div>
  );
};
