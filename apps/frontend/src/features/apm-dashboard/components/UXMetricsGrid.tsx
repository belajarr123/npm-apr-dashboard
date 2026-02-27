import React from 'react';
import { UXMetric } from '../apm-types';

interface UXMetricsGridProps {
  metrics: UXMetric[];
}

const formatMetricValue = (metric: UXMetric): string => {
  const name = metric.name.toLowerCase();
  if (name.includes('apdex')) {
    return (metric.value / 1000).toFixed(2);
  }
  // description sudah diformat backend: "1.8s" / "850ms"
  return metric.description || `${metric.value}ms`;
};

const getThreshold = (name: string): string => {
  const n = name.toLowerCase();
  if (n.includes('apdex'))             return '≥ 0.94 Excellent';
  if (n.includes('page load'))         return '< 3,000ms';
  if (n.includes('interactive'))       return '< 5,000ms';
  if (n.includes('contentful'))        return '< 2,000ms';
  return '—';
};

export const UXMetricsGrid: React.FC<UXMetricsGridProps> = ({ metrics }) => {
  const getStatusBadgeStyle = (status: string): React.CSSProperties => {
    switch (status.toLowerCase()) {
      case 'excellent': return { color: '#00ff88', border: '1px solid #00ff88', background: 'rgba(0,255,136,0.08)' };
      case 'good':      return { color: '#00ffff', border: '1px solid #00ffff', background: 'rgba(0,255,255,0.08)' };
      case 'fair':      return { color: '#ffaa00', border: '1px solid #ffaa00', background: 'rgba(255,170,0,0.08)' };
      default:          return { color: '#ff0066', border: '1px solid #ff0066', background: 'rgba(255,0,102,0.08)' };
    }
  };

  const getScoreBarColor = (status: string): string => {
    switch (status.toLowerCase()) {
      case 'excellent': return 'linear-gradient(90deg, #00ff88, #00ffff)';
      case 'good':      return 'linear-gradient(90deg, #00ffff, #aa00ff)';
      case 'fair':      return 'linear-gradient(90deg, #ffaa00, #ff6600)';
      default:          return 'linear-gradient(90deg, #ff0066, #aa0000)';
    }
  };

  return (
    <div className="table-card">
      <h3>👤 User Experience Metrics</h3>
      <table>
        <thead>
          <tr>
            <th>Metric</th>
            <th>Value</th>
            <th>Threshold</th>
            <th>Score</th>
            <th style={{ minWidth: '120px' }}>Performance Bar</th>
            <th>Status</th>
          </tr>
        </thead>
        <tbody>
          {metrics.length === 0 ? (
            <tr>
              <td colSpan={6} style={{ textAlign: 'center', color: '#8891a3', padding: '24px' }}>
                No UX metrics available
              </td>
            </tr>
          ) : (
            metrics.map((metric, index) => (
              <tr key={index}>
                <td style={{ fontWeight: 600, whiteSpace: 'nowrap' }}>{metric.name}</td>
                <td style={{
                  fontFamily: 'JetBrains Mono, monospace',
                  fontSize: '14px',
                  fontWeight: 700,
                  color: '#00ffff',
                }}>
                  {formatMetricValue(metric)}
                </td>
                <td style={{ color: '#8891a3', fontSize: '12px', whiteSpace: 'nowrap' }}>
                  {getThreshold(metric.name)}
                </td>
                <td style={{
                  fontFamily: 'JetBrains Mono, monospace',
                  color: metric.percentage >= 70 ? '#00ff88' : metric.percentage >= 40 ? '#ffaa00' : '#ff0066',
                  fontWeight: 600,
                }}>
                  {metric.percentage}%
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
                      width: `${Math.min(metric.percentage, 100)}%`,
                      height: '100%',
                      borderRadius: '4px',
                      background: getScoreBarColor(metric.status),
                      transition: 'width 0.3s ease',
                    }} />
                  </div>
                </td>
                <td>
                  <span style={{
                    ...getStatusBadgeStyle(metric.status),
                    padding: '2px 10px',
                    borderRadius: '4px',
                    fontSize: '12px',
                    fontWeight: 600,
                    textTransform: 'capitalize',
                  }}>
                    {metric.status}
                  </span>
                </td>
              </tr>
            ))
          )}
        </tbody>
      </table>
    </div>
  );
};