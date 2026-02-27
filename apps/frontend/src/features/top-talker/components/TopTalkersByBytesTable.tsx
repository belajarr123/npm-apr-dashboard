import React from 'react';
import { TopHost } from '../top-talker-types';

interface TopTalkersByBytesTableProps {
  hosts: TopHost[];
}

export const TopTalkersByBytesTable: React.FC<TopTalkersByBytesTableProps> = ({ hosts }) => {
  const formatBytes = (bytes: number): string => {
    if (bytes >= 1000000000) return `${(bytes / 1000000000).toFixed(2)} GB`;
    if (bytes >= 1000000) return `${(bytes / 1000000).toFixed(2)} MB`;
    return `${bytes} B`;
  };

  const getRankClass = (rank: number): string => {
    if (rank === 1) return 'rank-badge rank-1';
    if (rank === 2) return 'rank-badge rank-2';
    if (rank === 3) return 'rank-badge rank-3';
    return '';
  };

  return (
    <div className="table-card">
      <h3>🏆 Top Talkers by Traffic Volume</h3>
      <table>
        <thead>
          <tr>
            <th>Rank</th>
            <th>IP Address</th>
            <th>Hostname</th>
            <th>Total Traffic</th>
            <th>Sent</th>
            <th>Received</th>
            <th>Connections</th>
            <th>% of Total</th>
          </tr>
        </thead>
        <tbody>
          {hosts.map((host) => (
            <tr key={host.rank}>
              <td>
                {host.rank <= 3 ? (
                  <span className={getRankClass(host.rank)}>{host.rank}</span>
                ) : (
                  host.rank
                )}
              </td>
              <td><code>{host.ipAddress}</code></td>
              <td>{host.hostname}</td>
              <td><strong>{formatBytes(host.totalBytes)}</strong></td>
              <td>{formatBytes(host.bytesSent)}</td>
              <td>{formatBytes(host.bytesReceived)}</td>
              <td>{host.connections.toLocaleString()}</td>
              <td>{host.trafficPercent}%</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
