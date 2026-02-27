import React from 'react';
import { NetworkOverviewData } from '../types';
import { NetworkStatsGrid } from './NetworkStatsGrid';
import { TopologyDiagram } from './TopologyDiagram';
import { TrafficCharts } from './TrafficCharts';
import { TopTalkersTable } from './TopTalkersTable';
import { NetworkSegments } from './NetworkSegments';
import { HealthIndicatorsTable } from './HealthIndicatorsTable';

interface NetworkOverviewDashboardProps {
  data: NetworkOverviewData;
}

export const NetworkOverviewDashboard: React.FC<NetworkOverviewDashboardProps> = ({ data }) => {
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
    <div className="dashboard-container">
      <div className="dashboard-header">
        <h2 style={{
          fontFamily: "'Rajdhani', sans-serif",
          fontSize: '2.5rem',
          marginBottom: '10px',
          background: 'linear-gradient(135deg, #00ffff, #00ff88)',
          WebkitBackgroundClip: 'text',
          WebkitTextFillColor: 'transparent',
        }}>
          Network Overview Dashboard
        </h2>
        <p style={{
          color: 'var(--text-secondary)',
          marginBottom: '10px',
          fontSize: '1.1rem',
        }}>
          Complete visibility into your network infrastructure and traffic
        </p>
        <span className="last-update">
          ⏱️ Last Update: {formatLastUpdate(data.lastUpdate)}
        </span>
      </div>

      <NetworkStatsGrid stats={data.stats} />
      <TopologyDiagram topology={data.topologyHealth} />
      <TrafficCharts
        trafficTimeline={data.trafficTimeline}
        protocolDist={data.protocolDist}
      />
      <TopTalkersTable topTalkers={data.topTalkers} />
      <NetworkSegments segments={data.networkSegments} />
      <HealthIndicatorsTable indicators={data.healthIndicators} />
    </div>
  );
};
