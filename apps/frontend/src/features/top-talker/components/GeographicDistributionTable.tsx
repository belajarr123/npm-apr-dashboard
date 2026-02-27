import React from 'react';
import { GeographicDistribution } from '../top-talker-types';

interface GeographicDistributionTableProps {
  distribution: GeographicDistribution[];
}

export const GeographicDistributionTable: React.FC<GeographicDistributionTableProps> = ({ distribution }) => {
  const formatBytes = (bytes: number): string => {
    if (bytes >= 1000000000) return `${(bytes / 1000000000).toFixed(2)} GB`;
    if (bytes >= 1000000) return `${(bytes / 1000000).toFixed(2)} MB`;
    return `${bytes} B`;
  };

  return (
    <div className="table-card">
      <h3>🌍 Geographic Distribution</h3>
      <table>
        <thead>
          <tr>
            <th>Country</th>
            <th>Hosts</th>
            <th>Total Traffic</th>
            <th>% of Total</th>
          </tr>
        </thead>
        <tbody>
          {distribution.map((item, idx) => (
            <tr key={idx}>
              <td><strong>{item.country}</strong></td>
              <td>{item.hostCount.toLocaleString()}</td>
              <td>{formatBytes(item.totalBytes)}</td>
              <td>{item.trafficPercent}%</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
