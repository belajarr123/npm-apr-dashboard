import React from 'react';
import { HealthIndicator, HealthStatus } from '../types';

interface HealthIndicatorsTableProps {
  indicators: HealthIndicator[];
}

const getHealthStatusClass = (status: HealthStatus): string => {
  switch (status) {
    case 'excellent': return 'health-excellent';
    case 'good':      return 'health-good';
    case 'warning':   return 'health-warning';
    case 'critical':  return 'health-critical';
    default:          return 'health-good';
  }
};

const getHealthStatusText = (status: HealthStatus): string => {
  switch (status) {
    case 'excellent': return 'Excellent';
    case 'good':      return 'Good';
    case 'warning':   return 'Warning';
    case 'critical':  return 'Critical';
    default:          return 'Unknown';
  }
};

const getTrendIcon = (trend: string): string => {
  if (trend.startsWith('+')) return '📈';
  if (trend.startsWith('-')) return '📉';
  return '📊';
};

export const HealthIndicatorsTable: React.FC<HealthIndicatorsTableProps> = ({ indicators }) => {
  return (
    <div className="table-card">
      <h3>❤️ Network Health Indicators</h3>
      <table>
        <thead>
          <tr>
            <th>Metric</th>
            <th>Current</th>
            <th>Threshold</th>
            <th>Status</th>
            <th>24h Trend</th>
          </tr>
        </thead>
        <tbody>
          {indicators.length === 0 ? (
            <tr>
              <td colSpan={5} style={{ textAlign: 'center', padding: '20px', color: '#8891a3' }}>
                No health data available
              </td>
            </tr>
          ) : (
            indicators.map((indicator) => (
              <tr key={indicator.metric}>
                <td>{indicator.metric}</td>
                <td>
                  <strong style={{ fontFamily: "'JetBrains Mono', monospace" }}>
                    {indicator.current}
                  </strong>
                </td>
                <td style={{ color: '#8891a3' }}>{indicator.threshold}</td>
                <td>
                  <span className={getHealthStatusClass(indicator.status)}>
                    {getHealthStatusText(indicator.status)}
                  </span>
                </td>
                <td>
                  {getTrendIcon(indicator.trend)} {indicator.trend}
                </td>
              </tr>
            ))
          )}
        </tbody>
      </table>
    </div>
  );
};
