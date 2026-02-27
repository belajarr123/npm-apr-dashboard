import React from 'react';
import { ResourceUsage } from '../apm-types';

interface ResourceUsageGridProps {
  resources: ResourceUsage[];
}

export const ResourceUsageGrid: React.FC<ResourceUsageGridProps> = ({ resources }) => {
  const getResourceIcon = (name: string): string => {
    if (name.toLowerCase().includes('cpu'))     return '🖥️';
    if (name.toLowerCase().includes('memory'))  return '💾';
    if (name.toLowerCase().includes('disk'))    return '💿';
    if (name.toLowerCase().includes('network')) return '🌐';
    return '📊';
  };

  const getUsageColor = (pct: number, available: boolean): string => {
    if (!available) return '#8891a3';
    if (pct >= 90)  return '#ff0066';
    if (pct >= 70)  return '#ffaa00';
    return '#00ff88';
  };

  const getBarColor = (pct: number): string => {
    if (pct >= 90) return 'linear-gradient(90deg, #ff0066, #aa0000)';
    if (pct >= 70) return 'linear-gradient(90deg, #ffaa00, #ff6600)';
    return 'linear-gradient(90deg, #00ff88, #00ffff)';
  };

  const getStatusBadgeStyle = (pct: number, available: boolean): React.CSSProperties => {
    if (!available) return { color: '#8891a3', border: '1px solid #8891a3', background: 'transparent' };
    if (pct >= 90)  return { color: '#ff0066', border: '1px solid #ff0066', background: 'rgba(255,0,102,0.08)' };
    if (pct >= 70)  return { color: '#ffaa00', border: '1px solid #ffaa00', background: 'rgba(255,170,0,0.08)' };
    return { color: '#00ff88', border: '1px solid #00ff88', background: 'rgba(0,255,136,0.08)' };
  };

  const getStatusText = (pct: number, available: boolean): string => {
    if (!available) return 'N/A';
    if (pct >= 90)  return 'Critical';
    if (pct >= 70)  return 'Warning';
    return 'Normal';
  };

  const hasUnavailable = resources.some(r => r.percentage === 0);

  return (
    <div className="table-card">
      <h3>⚙️ System Resource Usage</h3>
      <table>
        <thead>
          <tr>
            <th>Resource</th>
            <th>Usage</th>
            <th>Detail</th>
            <th style={{ minWidth: '150px' }}>Utilization Bar</th>
            <th>Status</th>
          </tr>
        </thead>
        <tbody>
          {resources.map((resource, index) => {
            const available = resource.percentage > 0;
            const pct       = Math.min(resource.percentage, 100);

            return (
              <tr key={index} style={{ opacity: available ? 1 : 0.55 }}>
                <td>
                  <span style={{ marginRight: '8px' }}>{getResourceIcon(resource.name)}</span>
                  <span style={{ fontWeight: 600 }}>{resource.name}</span>
                </td>
                <td style={{
                  fontFamily: 'JetBrains Mono, monospace',
                  fontSize: '16px',
                  fontWeight: 700,
                  color: getUsageColor(pct, available),
                }}>
                  {available ? `${Math.round(pct)}%` : '—'}
                </td>
                <td style={{ color: '#8891a3', fontSize: '12px' }}>
                  {available ? resource.detail : 'Not available in data source'}
                </td>
                <td>
                  {available ? (
                    <div style={{
                      background: 'rgba(136,145,163,0.1)',
                      borderRadius: '4px',
                      height: '8px',
                      width: '100%',
                      minWidth: '120px',
                    }}>
                      <div style={{
                        width: `${pct}%`,
                        height: '100%',
                        borderRadius: '4px',
                        background: getBarColor(pct),
                        transition: 'width 0.3s ease',
                      }} />
                    </div>
                  ) : (
                    // Striped bar untuk N/A
                    <div style={{
                      height: '8px',
                      minWidth: '120px',
                      borderRadius: '4px',
                      background: 'repeating-linear-gradient(45deg, rgba(136,145,163,0.1) 0px, rgba(136,145,163,0.1) 4px, transparent 4px, transparent 8px)',
                      border: '1px solid rgba(136,145,163,0.2)',
                    }} />
                  )}
                </td>
                <td>
                  <span style={{
                    ...getStatusBadgeStyle(pct, available),
                    padding: '2px 10px',
                    borderRadius: '4px',
                    fontSize: '12px',
                    fontWeight: 600,
                    whiteSpace: 'nowrap',
                  }}>
                    {getStatusText(pct, available)}
                  </span>
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>

      {hasUnavailable && (
        <div style={{
          marginTop: '12px',
          padding: '8px 12px',
          background: 'rgba(136,145,163,0.05)',
          borderRadius: '6px',
          border: '1px solid rgba(136,145,163,0.1)',
          fontSize: '11px',
          color: '#8891a3',
        }}>
          ℹ️ CPU, Memory, and Disk metrics require a system monitoring agent (e.g., Metricbeat).
          Only Network is available from NDR data source.
        </div>
      )}
    </div>
  );
};