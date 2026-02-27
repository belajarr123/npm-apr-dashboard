import React from 'react';
import { TopSource } from '../flow-types';

interface TopSourcesTableProps {
  sources: TopSource[];
}

export const TopSourcesTable: React.FC<TopSourcesTableProps> = ({ sources }) => {
  const formatBytes = (bytes: number): string => {
    if (bytes >= 1000000000) return `${(bytes / 1000000000).toFixed(0)} GB`;
    if (bytes >= 1000000) return `${(bytes / 1000000).toFixed(0)} MB`;
    return `${bytes} B`;
  };

  const getRankBadgeClass = (rank: number): string => {
    if (rank === 1) return 'rank-badge rank-1';
    if (rank === 2) return 'rank-badge rank-2';
    if (rank === 3) return 'rank-badge rank-3';
    return '';
  };

  return (
    <div className="table-card">
      <h3>📤 Top Source IPs by Flows</h3>
      <table>
        <thead>
          <tr>
            <th>Rank</th>
            <th>Source IP</th>
            <th>Hostname</th>
            <th>Flow Count</th>
            <th>Total Bytes</th>
            <th>Avg Duration</th>
          </tr>
        </thead>
        <tbody>
          {sources.map((source) => (
            <tr key={source.rank}>
              <td>
                {source.rank <= 3 ? (
                  <span className={getRankBadgeClass(source.rank)}>{source.rank}</span>
                ) : (
                  source.rank
                )}
              </td>
              <td><code>{source.sourceIp}</code></td>
              <td>{source.hostname}</td>
              <td>{source.flowCount.toLocaleString()}</td>
              <td>{formatBytes(source.totalBytes)}</td>
              <td>{source.avgDuration}s</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
