import React from 'react';
import { useProtocolDistribution } from '../hooks/useProtocolDistribution';
import { ProtocolStatsGrid } from './ProtocolStatsGrid';
import { ProtocolDistributionChart } from './ProtocolDistributionChart';
import { ProtocolTrendChart } from './ProtocolTrendChart';
import { ProtocolDetailsTable } from './ProtocolDetailsTable';
import { LayerDistributionChart } from './LayerDistributionChart';
import { LayerBreakdown } from './LayerBreakdown';
import { ApplicationProtocolsGrid } from './ApplicationProtocolsGrid';
import { EncryptionStatusChart } from './EncryptionStatusChart';
import { SecurityRecommendations } from './SecurityRecommendations';
import { TimeRange } from '../protocol-distribution-types';

interface ProtocolDistributionDashboardProps {
  timeRange: TimeRange;
  onTimeRangeChange: (range: TimeRange) => void;
}

export const ProtocolDistributionDashboard: React.FC<ProtocolDistributionDashboardProps> = ({
  timeRange,
  onTimeRangeChange,
}) => {
  const { data, loading, error } = useProtocolDistribution({ timeRange });

  if (loading) return <div className="loading">Loading...</div>;
  if (error) return <div className="error">Error: {error}</div>;
  if (!data) return null;

  return (
    <div className="protocol-distribution-dashboard">
      <div className="dashboard-header">
        <div>
          <h2>Protocol Distribution & Analysis</h2>
          <p>Network protocol usage patterns and traffic composition analysis</p>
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

      <ProtocolStatsGrid stats={data.stats} />

      <div className="chart-grid">
        <ProtocolDistributionChart distribution={data.protocolDistribution} />
        <ProtocolTrendChart trends={data.protocolTrends} />
      </div>

      <ProtocolDetailsTable details={data.protocolDetails} />

      <div className="chart-grid">
        <LayerDistributionChart layers={data.layerDistribution} />
        <LayerBreakdown layers={data.layerDistribution} />
      </div>

      <ApplicationProtocolsGrid protocols={data.applicationProtocols} />

      <div className="chart-grid">
        <EncryptionStatusChart status={data.encryptionStatus} />
        <SecurityRecommendations recommendations={data.securityRecommendations} />
      </div>
    </div>
  );
};
