import React from 'react';
import type { DetectedAnomaly, AnomalyType, SeverityLevel, AnomalyStatus } from '../types';

interface AnomalyTableProps {
  anomalies: DetectedAnomaly[];
}

const getTypeClass = (type: AnomalyType): string => {
  const classes: Record<AnomalyType, string> = {
    traffic: 'anom-type traffic',
    behavior: 'anom-type behavior',
    protocol: 'anom-type protocol',
    temporal: 'anom-type temporal',
    volume: 'anom-type volume',
  };
  return classes[type];
};

const getTypeLabel = (type: AnomalyType): string => {
  const labels: Record<AnomalyType, string> = {
    traffic: 'Traffic Spike',
    behavior: 'Behavior',
    protocol: 'Protocol',
    temporal: 'Temporal',
    volume: 'Volume',
  };
  return labels[type];
};

const getSeverityClass = (severity: SeverityLevel): string => {
  const classes: Record<SeverityLevel, string> = {
    critical: 'severity-critical',
    high: 'severity-high',
    medium: 'severity-medium',
    low: 'severity-low',
  };
  return classes[severity];
};

const getStatusBadge = (status: AnomalyStatus): string => {
  const badges: Record<AnomalyStatus, string> = {
    active: 'status-active',
    investigating: 'status-investigating',
    resolved: 'status-resolved',
    false_positive: 'status-false',
  };
  return badges[status];
};

export const AnomalyTable: React.FC<AnomalyTableProps> = ({ anomalies }) => {
  const formatTimestamp = (timestamp: string): string => {
    const date = new Date(timestamp);
    return date.toLocaleTimeString('en-US', {
      hour12: false,
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit',
    });
  };

  return (
    <div className="table-card">
      <h3>🚨 Detected Anomalies</h3>
      <div className="table-container">
        <table>
          <thead>
            <tr>
              <th>Timestamp</th>
              <th>Type</th>
              <th>Severity</th>
              <th>Description</th>
              <th>Affected Host</th>
              <th>Confidence</th>
              <th>Score</th>
              <th>Status</th>
              <th>Action</th>
            </tr>
          </thead>
          <tbody>
            {anomalies.slice(0, 30).map((anomaly) => (
              <tr key={anomaly.id}>
                <td className="timestamp-cell">{formatTimestamp(anomaly.timestamp)}</td>
                <td>
                  <span className={getTypeClass(anomaly.type)}>
                    {getTypeLabel(anomaly.type)}
                    {anomaly.eventCount > 1 && <span className="event-count"> ({anomaly.eventCount})</span>}
                  </span>
                </td>
                <td>
                  <span className={getSeverityClass(anomaly.severity)}>
                    {anomaly.severity.charAt(0).toUpperCase() + anomaly.severity.slice(1)}
                  </span>
                </td>
                <td>{anomaly.description}</td>
                <td>
                  <code className="ip-address">{anomaly.affectedHost}</code>
                  {anomaly.affectedPort && <span className="port-info">:{anomaly.affectedPort}</span>}
                </td>
                <td className="confidence-cell">{anomaly.confidence.toFixed(0)}%</td>
                <td className="score-cell">
                  <div className="score-bar">
                    <div 
                      className={`score-fill ${anomaly.severity === 'critical' ? 'critical' : anomaly.severity === 'high' ? 'high' : 'normal'}`}
                      style={{ width: `${anomaly.score}%` }}
                    ></div>
                  </div>
                  <span className="score-value">{anomaly.score.toFixed(0)}</span>
                </td>
                <td>
                  <span className={getStatusBadge(anomaly.status)}>
                    {anomaly.status === 'false_positive' ? 'False Positive' : 
                     anomaly.status.charAt(0).toUpperCase() + anomaly.status.slice(1)}
                  </span>
                </td>
                <td>
                  <button className={`action-btn ${anomaly.severity === 'critical' || anomaly.severity === 'high' ? 'alert' : ''}`}>
                    {anomaly.severity === 'critical' || anomaly.severity === 'high' ? 'Investigate' : 'Review'}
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
