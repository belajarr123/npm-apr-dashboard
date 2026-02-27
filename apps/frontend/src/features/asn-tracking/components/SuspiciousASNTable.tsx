import React from 'react';
import type { SuspiciousASN } from '../types';

interface SuspiciousASNTableProps {
  suspiciousActivity: SuspiciousASN[];
}

export const SuspiciousASNTable: React.FC<SuspiciousASNTableProps> = ({ suspiciousActivity }) => {
  const formatTime = (dateString: string): string => {
    const date = new Date(dateString);
    const now = new Date();
    const diff = Math.floor((now.getTime() - date.getTime()) / 1000);
    if (diff < 60) return `${diff}s ago`;
    if (diff < 3600) return `${Math.floor(diff / 60)}m ago`;
    if (diff < 86400) return `${Math.floor(diff / 3600)}h ago`;
    return date.toLocaleString();
  };

  const getSeverityStyle = (severity: string): string => {
    const styles: { [key: string]: string } = {
      critical: 'sev-critical',
      high: 'sev-high',
      medium: 'sev-medium',
      low: 'sev-low',
    };
    return styles[severity] || 'sev-low';
  };

  const getAlertTypeLabel = (type: string): string => {
    const labels: { [key: string]: string } = {
      port_scan: 'Port Scanning',
      brute_force: 'Brute Force',
      ddos: 'DDoS Attack',
      malware: 'Malware',
      phishing: 'Phishing',
      c2_communication: 'C2 Communication',
      data_exfiltration: 'Data Exfiltration',
    };
    return labels[type] || type;
  };

  return (
    <div className="table-card">
      <h3>⚠️ Suspicious ASN Activity</h3>
      <div style={{ overflowX: 'auto' }}>
        <table>
          <thead>
            <tr>
              <th>ASN</th>
              <th>Organization</th>
              <th>Alert Type</th>
              <th>Severity</th>
              <th>Connections</th>
              <th>Detected</th>
              <th>Description</th>
            </tr>
          </thead>
          <tbody>
            {suspiciousActivity.length === 0 ? (
              <tr>
                <td colSpan={7} style={{ textAlign: 'center', padding: '20px', color: 'var(--text-secondary)' }}>
                  ✅ No suspicious activity detected
                </td>
              </tr>
            ) : (
              suspiciousActivity.map((activity, idx) => (
                <tr key={`${activity.asn}-${idx}`}>
                  <td><code>{activity.asn}</code></td>
                  <td><strong>{activity.organization}</strong></td>
                  <td>{getAlertTypeLabel(activity.alertType)}</td>
                  <td>
                    <span className={getSeverityStyle(activity.severity)}>
                      {activity.severity}
                    </span>
                  </td>
                  <td>{activity.connections.toLocaleString()}</td>
                  <td style={{ fontSize: '0.9rem' }}>{formatTime(activity.detectedAt)}</td>
                  <td style={{ fontSize: '0.9rem' }}>{activity.description}</td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
};
