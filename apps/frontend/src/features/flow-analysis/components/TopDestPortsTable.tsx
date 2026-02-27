import React from 'react';
import { TopDestPort } from '../flow-types';

interface TopDestPortsTableProps {
  ports: TopDestPort[];
}

export const TopDestPortsTable: React.FC<TopDestPortsTableProps> = ({ ports }) => {
  const formatBytes = (bytes: number): string => {
    if (bytes >= 1000000000) return `${(bytes / 1000000000).toFixed(0)} GB`;
    if (bytes >= 1000000) return `${(bytes / 1000000).toFixed(0)} MB`;
    return `${bytes} B`;
  };

  return (
    <div className="table-card">
      <h3>📥 Top Destination Ports</h3>
      <table>
        <thead>
          <tr>
            <th>Port</th>
            <th>Service</th>
            <th>Flow Count</th>
            <th>Total Bytes</th>
            <th>% of Traffic</th>
          </tr>
        </thead>
        <tbody>
          {ports.map((port, idx) => (
            <tr key={idx}>
              <td><strong>{port.port}</strong></td>
              <td>{port.service}</td>
              <td>{port.flowCount.toLocaleString()}</td>
              <td>{formatBytes(port.totalBytes)}</td>
              <td>{port.trafficPercent}%</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
