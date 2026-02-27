import React from 'react';
import type { HostAnomalyCount } from '../types';

interface HostAnalysisTableProps {
  hosts: HostAnomalyCount[];
}

export const HostAnalysisTable: React.FC<HostAnalysisTableProps> = ({ hosts }) => {
  const formatTimestamp = (timestamp: string): string => {
    const date = new Date(timestamp);
    const now = new Date();
    const diffMs = now.getTime() - date.getTime();
    const diffMins = Math.floor(diffMs / (1000 * 60));
    
    if (diffMins < 1) return 'Just now';
    if (diffMins < 60) return `${diffMins}m ago`;
    const diffHours = Math.floor(diffMins / 60);
    if (diffHours < 24) return `${diffHours}h ago`;
    return `${Math.floor(diffHours / 24)}d ago`;
  };

  return (
    <div className="table-card">
      <h3>🖥️ Host Anomaly Analysis</h3>
      <div className="table-container">
        <table>
          <thead>
            <tr>
              <th>Host</th>
              <th>Anomaly Count</th>
              <th>Critical</th>
              <th>Risk Score</th>
              <th>Last Anomaly</th>
              <th>Types</th>
              <th>Action</th>
            </tr>
          </thead>
          <tbody>
            {hosts.map((host) => (
              <tr key={host.host}>
                <td><code className="ip-address">{host.host}</code></td>
                <td className="count-cell">{host.anomalyCount}</td>
                <td className="critical-cell">{host.criticalCount}</td>
                <td>
                  <div className="risk-score-container">
                    <div className="risk-bar">
                      <div 
                        className={`risk-fill ${host.riskScore >= 70 ? 'critical' : host.riskScore >= 40 ? 'high' : 'medium'}`}
                        style={{ width: `${host.riskScore}%` }}
                      ></div>
                    </div>
                    <span className="risk-value">{host.riskScore.toFixed(0)}</span>
                  </div>
                </td>
                <td className="time-cell">{formatTimestamp(host.lastAnomaly)}</td>
                <td>
                  <div className="type-tags">
                    {host.anomalyTypes.slice(0, 3).map((type, idx) => (
                      <span key={idx} className="type-tag">{type}</span>
                    ))}
                    {host.anomalyTypes.length > 3 && (
                      <span className="type-tag more">+{host.anomalyTypes.length - 3}</span>
                    )}
                  </div>
                </td>
                <td>
                  <button className={`action-btn ${host.riskScore >= 70 ? 'alert' : ''}`}>
                    {host.riskScore >= 70 ? 'Urgent' : 'Review'}
                  </button>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};
