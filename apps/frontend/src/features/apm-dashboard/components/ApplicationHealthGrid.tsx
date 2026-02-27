import React from 'react';
import { ApplicationHealth } from '../apm-types';

interface ApplicationHealthGridProps {
  applications: ApplicationHealth[];
}

export const ApplicationHealthGrid: React.FC<ApplicationHealthGridProps> = ({ applications }) => {
  const getStatusBadgeStyle = (status: string): React.CSSProperties => {
    switch (status) {
      case 'healthy':  return { color: '#00ff88', border: '1px solid #00ff88', background: 'rgba(0,255,136,0.08)' };
      case 'warning':  return { color: '#ffaa00', border: '1px solid #ffaa00', background: 'rgba(255,170,0,0.08)' };
      case 'critical': return { color: '#ff0066', border: '1px solid #ff0066', background: 'rgba(255,0,102,0.08)' };
      default:         return { color: '#8891a3', border: '1px solid #8891a3', background: 'transparent' };
    }
  };

  const getStatusText = (status: string): string => {
    switch (status) {
      case 'healthy':  return 'Healthy';
      case 'warning':  return 'Degraded';
      case 'critical': return 'Critical';
      default:         return 'Unknown';
    }
  };

  const getUptimeColor = (uptime: number): string => {
    if (uptime >= 99.5) return '#00ff88';
    if (uptime >= 97.0) return '#ffaa00';
    return '#ff0066';
  };

  const getUptimeBarColor = (uptime: number): string => {
    if (uptime >= 99.5) return 'linear-gradient(90deg, #00ff88, #00ffff)';
    if (uptime >= 97.0) return 'linear-gradient(90deg, #ffaa00, #ff6600)';
    return 'linear-gradient(90deg, #ff0066, #aa0000)';
  };

  const formatLastCheck = (lastCheck: string | Date): string => {
    const date    = new Date(lastCheck);
    const now     = new Date();
    const diffMin = Math.floor((now.getTime() - date.getTime()) / 60000);
    if (diffMin < 1)  return 'Just now';
    if (diffMin < 60) return `${diffMin}m ago`;
    const diffH = Math.floor(diffMin / 60);
    if (diffH < 24)   return `${diffH}h ago`;
    return date.toLocaleDateString();
  };

  const healthyCount  = applications.filter(a => a.status === 'healthy').length;
  const warningCount  = applications.filter(a => a.status === 'warning').length;
  const criticalCount = applications.filter(a => a.status === 'critical').length;

  return (
    <div className="table-card">
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '12px' }}>
        <h3 style={{ margin: 0 }}>📊 Application Health Status</h3>
        <div style={{ display: 'flex', gap: '16px', fontSize: '12px' }}>
          <span style={{ color: '#00ff88' }}>✅ {healthyCount} Healthy</span>
          {warningCount  > 0 && <span style={{ color: '#ffaa00' }}>⚠️ {warningCount} Degraded</span>}
          {criticalCount > 0 && <span style={{ color: '#ff0066' }}>❌ {criticalCount} Critical</span>}
          <span style={{ color: '#8891a3' }}>Total: {applications.length}</span>
        </div>
      </div>

      <table>
        <thead>
          <tr>
            <th>Endpoint / Service</th>
            <th>Status</th>
            <th>Uptime %</th>
            <th style={{ minWidth: '120px' }}>Uptime Bar</th>
            <th>Last Seen</th>
          </tr>
        </thead>
        <tbody>
          {applications.length === 0 ? (
            <tr>
              <td colSpan={5} style={{ textAlign: 'center', color: '#8891a3', padding: '24px' }}>
                No endpoint data available
              </td>
            </tr>
          ) : (
            applications.map((app) => (
              <tr key={app.name}>
                <td style={{ fontFamily: 'JetBrains Mono, monospace', fontSize: '13px' }}>
                  {app.name}
                </td>
                <td>
                  <span style={{
                    ...getStatusBadgeStyle(app.status),
                    padding: '2px 10px',
                    borderRadius: '4px',
                    fontSize: '12px',
                    fontWeight: 600,
                    whiteSpace: 'nowrap',
                  }}>
                    {getStatusText(app.status)}
                  </span>
                </td>
                <td style={{
                  color: getUptimeColor(app.uptime),
                  fontFamily: 'JetBrains Mono, monospace',
                  fontWeight: 600,
                }}>
                  {app.uptime.toFixed(2)}%
                </td>
                <td>
                  <div style={{
                    background: 'rgba(136,145,163,0.1)',
                    borderRadius: '4px',
                    height: '6px',
                    width: '100%',
                    minWidth: '100px',
                  }}>
                    <div style={{
                      width: `${Math.min(app.uptime, 100)}%`,
                      height: '100%',
                      borderRadius: '4px',
                      background: getUptimeBarColor(app.uptime),
                    }} />
                  </div>
                </td>
                <td style={{ color: '#8891a3', fontSize: '12px', whiteSpace: 'nowrap' }}>
                  {formatLastCheck(app.last_check)}
                </td>
              </tr>
            ))
          )}
        </tbody>
      </table>
    </div>
  );
};