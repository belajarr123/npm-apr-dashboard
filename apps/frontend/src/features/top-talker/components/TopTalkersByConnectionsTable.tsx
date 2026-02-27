import React from 'react';
import { TopHost } from '../top-talker-types';

interface TopTalkersByConnectionsTableProps {
  hosts: TopHost[];
}

export const TopTalkersByConnectionsTable: React.FC<TopTalkersByConnectionsTableProps> = ({ hosts }) => {
  const formatBytes = (bytes: number): string => {
    if (bytes >= 1000000000) return `${(bytes / 1000000000).toFixed(2)} GB`;
    if (bytes >= 1000000) return `${(bytes / 1000000).toFixed(2)} MB`;
    return `${bytes} B`;
  };

  return (
    <div className="table-card">
      <h3>🔗 Top Talkers by Connections</h3>
      <table>
        <thead>
          <tr>
            <th>Rank</th>
            <th>IP Address</th>
            <th>Hostname</th>
            <th>Connections</th>
            <th>Total Traffic</th>
            <th>Type</th>
          </tr>
        </thead>
        <tbody>
          {hosts.map((host) => (
            <tr key={host.rank}>
              <td>{host.rank}</td>
              <td><code>{host.ipAddress}</code></td>
              <td>{host.hostname}</td>
              <td><strong>{host.connections.toLocaleString()}</strong></td>
              <td>{formatBytes(host.totalBytes)}</td>
              <td>
                <span className={`host-type-badge ${host.hostType.toLowerCase()}`}>
                  {host.hostType}
                </span>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
