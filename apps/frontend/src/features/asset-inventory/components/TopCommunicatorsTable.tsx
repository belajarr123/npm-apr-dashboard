import React from 'react';
import type { TopCommunicator } from '../types';

interface TopCommunicatorsTableProps {
  topCommunicators: TopCommunicator[];
}

export const TopCommunicatorsTable: React.FC<TopCommunicatorsTableProps> = ({
  topCommunicators,
}) => {
  const formatBytes = (bytes: number): string => {
    if (bytes === 0) return '0 B';
    const k = 1024;
    const sizes = ['B', 'KB', 'MB', 'GB', 'TB'];
    const i = Math.floor(Math.log(bytes) / Math.log(k));
    return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
  };

  const getAssetTypeStyle = (type: string): string => {
    const styles: { [key: string]: string } = {
      server: 'asset-type server',
      workstation: 'asset-type workstation',
      router: 'asset-type router',
      switch: 'asset-type switch',
      firewall: 'asset-type firewall',
      iot: 'asset-type iot',
      printer: 'asset-type printer',
      mobile: 'asset-type mobile',
      other: 'asset-type other',
    };
    return styles[type] || 'asset-type other';
  };

  return (
    <div className="table-card">
      <h3>🔝 Top Communicators</h3>
      <div style={{ overflowX: 'auto' }}>
        <table>
          <thead>
            <tr>
              <th>Rank</th>
              <th>IP Address</th>
              <th>Hostname</th>
              <th>Type</th>
              <th>Total Traffic</th>
              <th>Connections</th>
            </tr>
          </thead>
          <tbody>
            {topCommunicators.length === 0 ? (
              <tr>
                <td colSpan={6} style={{ textAlign: 'center', padding: '20px' }}>
                  No data available
                </td>
              </tr>
            ) : (
              topCommunicators.map((comm, index) => (
                <tr key={comm.ipAddress}>
                  <td>
                    <strong>#{index + 1}</strong>
                  </td>
                  <td>
                    <code>{comm.ipAddress}</code>
                  </td>
                  <td>{comm.hostname}</td>
                  <td>
                    <span className={getAssetTypeStyle(comm.assetType)}>
                      {comm.assetType}
                    </span>
                  </td>
                  <td>
                    <strong>{formatBytes(comm.totalBytes)}</strong>
                  </td>
                  <td>{comm.connectionCount.toLocaleString()}</td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
};
