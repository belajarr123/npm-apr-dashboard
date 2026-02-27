import React from 'react';
import type { AnomalyData } from '../types';
import { AnomalyStatsGrid } from './AnomalyStatsGrid';
import { AnomalyTable } from './AnomalyTable';
import { MLMetrics } from './MLMetrics';
import { AnomalyCharts } from './AnomalyCharts';
import { HostAnalysisTable } from './HostAnalysisTable';

interface AnomalyDashboardProps {
  data: AnomalyData;
}

export const AnomalyDashboard: React.FC<AnomalyDashboardProps> = ({ data }) => {
  const formatLastUpdate = (timestamp: string): string => {
    const date = new Date(timestamp);
    return date.toLocaleString('en-US', {
      day: '2-digit',
      month: 'short',
      year: 'numeric',
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
      hour12: false,
    });
  };

  return (
    <div className="anomaly-dashboard">
      <div className="dashboard-header">
        <div>
          <h2 style={{
            fontFamily: "'Rajdhani', sans-serif",
            fontSize: '2.5rem',
            marginBottom: '10px',
            background: 'linear-gradient(135deg, #ff6600, #ff00aa)',
            WebkitBackgroundClip: 'text',
            WebkitTextFillColor: 'transparent',
          }}>
            Network Anomaly Detection
          </h2>
          <p style={{ color: 'var(--text-secondary)', marginBottom: '10px', fontSize: '1.1rem' }}>
            AI-powered detection of abnormal network behavior
          </p>
          <span className="last-update">⏱️ Last Update: {formatLastUpdate(data.lastUpdate)}</span>
        </div>
      </div>

      <AnomalyStatsGrid stats={data.stats} />
      <AnomalyTable anomalies={data.anomalies} />
      <AnomalyCharts timeline={data.timeline} typeDistribution={data.typeDistribution} />
      <MLMetrics metrics={data.mlMetrics} />
      <HostAnalysisTable hosts={data.hostAnalysis} />
    </div>
  );
};
