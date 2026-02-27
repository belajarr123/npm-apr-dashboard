import React from 'react';
import { DiscoveryScan } from '../types';

interface DiscoveryScansTableProps {
  scans: DiscoveryScan[];
}

export const DiscoveryScansTable: React.FC<DiscoveryScansTableProps> = ({ scans }) => {
  const getStatusClass = (status: string): string => {
    const statusMap: Record<string, string> = {
      complete: 'status-online',
      running: 'status-investigating',
      failed: 'status-offline',
    };
    return statusMap[status.toLowerCase()] || 'status-offline';
  };

  const formatLastRun = (lastRun: string): string => {
    const date = new Date(lastRun);
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffMins = Math.floor(diffMs / 60000);
    const diffHours = Math.floor(diffMins / 60);
    const diffDays = Math.floor(diffHours / 24);

    if (diffMins < 60) return `${diffMins}m ago`;
    if (diffHours < 24) return `${diffHours}h ago`;
    return `${diffDays}d ago`;
  };

  return (
    <div className="table-card">
      <h3>📡 Discovery Scans</h3>
      <div style={{ marginBottom: '15px' }}>
        <button className="filter-btn primary">➕ New Scan</button>
      </div>
      <table>
        <thead>
          <tr>
            <th>Scan Name</th>
            <th>Target Range</th>
            <th>Status</th>
            <th>Discovered</th>
            <th>Duration</th>
            <th>Last Run</th>
            <th>Action</th>
          </tr>
        </thead>
        <tbody>
          {scans.map((scan) => (
            <tr key={scan.id}>
              <td><strong>{scan.name}</strong></td>
              <td><code>{scan.targetRange}</code></td>
              <td>
                <span className={getStatusClass(scan.status)}>
                  {scan.status.charAt(0).toUpperCase() + scan.status.slice(1)}
                </span>
              </td>
              <td>{scan.discoveredCount} devices</td>
              <td>{scan.duration}</td>
              <td>{scan.status === 'running' ? 'In Progress' : formatLastRun(scan.lastRun)}</td>
              <td>
                <button className="action-btn">View</button>
                {scan.status !== 'running' ? (
                  <button className="action-btn primary">Run</button>
                ) : (
                  <button className="action-btn">Stop</button>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
