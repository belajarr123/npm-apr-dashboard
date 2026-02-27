import React from 'react';
import { useTopTalker } from '../hooks/useTopTalker';
import { TopTalkerStatsGrid } from './TopTalkerStatsGrid';
import { TopTalkersByBytesTable } from './TopTalkersByBytesTable';
import { TopTalkersByConnectionsTable } from './TopTalkersByConnectionsTable';
import { TopConversationsTable } from './TopConversationsTable';
import { TopTalkerTimelineChart } from './TopTalkerTimelineChart';
import { ProtocolBreakdownChart } from './ProtocolBreakdownChart';
import { HostCategoriesChart } from './HostCategoriesChart';
import { TrafficDirectionChart } from './TrafficDirectionChart';
import { GeographicDistributionTable } from './GeographicDistributionTable';
import { TimeRange } from '../top-talker-types';

interface TopTalkerDashboardProps {
  timeRange: TimeRange;
  onTimeRangeChange: (range: TimeRange) => void;
}

export const TopTalkerDashboard: React.FC<TopTalkerDashboardProps> = ({
  timeRange,
  onTimeRangeChange,
}) => {
  const { data, loading, error } = useTopTalker({ timeRange });

  if (loading) return <div className="loading">Loading...</div>;
  if (error) return <div className="error">Error: {error}</div>;
  if (!data) return null;

  return (
    <div className="top-talker-dashboard">
      <div className="dashboard-header">
        <div>
          <h2>Top Talkers Analysis</h2>
          <p>Network hosts and conversations ranked by traffic volume</p>
          <span className="last-update">⏱️ Last Update: {data.lastUpdate}</span>
        </div>
        <div className="time-range-selector">
          {(['1h', '6h', '24h', '7d', '30d'] as TimeRange[]).map((range) => (
            <button
              key={range}
              className={timeRange === range ? 'active' : ''}
              onClick={() => onTimeRangeChange(range)}
            >
              {range}
            </button>
          ))}
        </div>
      </div>

      <TopTalkerStatsGrid stats={data.stats} />
      <TopTalkerTimelineChart timeline={data.timeline} />
      
      <div className="chart-grid">
        <TopTalkersByBytesTable hosts={data.topTalkersByBytes} />
        <TopTalkersByConnectionsTable hosts={data.topTalkersByConnections} />
      </div>

      <TopConversationsTable conversations={data.topConversations} />

      <div className="chart-grid">
        <ProtocolBreakdownChart protocols={data.protocolBreakdown} />
        <HostCategoriesChart categories={data.hostCategories} />
      </div>

      <div className="chart-grid">
        <TrafficDirectionChart directions={data.trafficDirection} />
        <GeographicDistributionTable distribution={data.geographicDistribution} />
      </div>
    </div>
  );
};
