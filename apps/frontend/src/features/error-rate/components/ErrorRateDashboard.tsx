import React from 'react';
import { useErrorRate } from '../hooks/useErrorRate';
import '../styles/error-rate.css';

interface ErrorRateDashboardProps {
  timeRange: string;
  onTimeRangeChange: (range: string) => void;
}

export const ErrorRateDashboard: React.FC<ErrorRateDashboardProps> = ({
  timeRange,
  onTimeRangeChange,
}) => {
  const { data, loading, error } = useErrorRate(timeRange);

  if (loading) {
    return (
      <div className="error-rate-dashboard">
        <div className="loading" style={{ 
          display: 'flex', 
          justifyContent: 'center', 
          alignItems: 'center', 
          height: '400px',
          fontSize: '1.5rem',
          color: '#00ffff'
        }}>
          ⏳ Loading Error Rate Data...
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="error-rate-dashboard">
        <div className="error" style={{ 
          display: 'flex', 
          flexDirection: 'column',
          justifyContent: 'center', 
          alignItems: 'center', 
          height: '400px',
          fontSize: '1.2rem',
          color: '#ff0066',
          gap: '20px'
        }}>
          <div>❌ Error Loading Data</div>
          <div style={{ fontSize: '1rem', color: '#8891a3' }}>{error}</div>
          <div style={{ fontSize: '0.9rem', color: '#ffaa00' }}>
            Check console for details. Using mock data if available...
          </div>
        </div>
      </div>
    );
  }

  if (!data) return null;

  return (
    <div className="error-rate-dashboard">
      <div className="dashboard-header">
        <div>
          <h2>Application Error Rate Monitoring</h2>
          <p>Real-time error tracking, analysis, and alerting</p>
          <span className="last-update">⏱️ Last Update: {data.lastUpdate}</span>
        </div>
        <div className="time-range-selector">
          {['1h', '6h', '24h', '7d', '30d'].map((range) => (
            <button
              key={range}
              className={timeRange === range ? 'active' : ''}
              onClick={() => onTimeRangeChange(range)}
            >
              {range}
            </button>
          ))}
        </div>
      </div>

      <div className="stats-grid">
        <div className="stat-card success">
          <div className="stat-header">
            <span className="stat-title">Overall Error Rate</span>
            <span className="stat-icon">📉</span>
          </div>
          <div className="stat-value">{(data.stats.overallErrorRate ?? 0).toFixed(2)}%</div>
          <div className={`stat-change ${(data.stats.errorRateChange ?? 0) < 0 ? 'down' : 'up'}`}>
            <span>{(data.stats.errorRateChange ?? 0) < 0 ? '↘️' : '↗️'}</span>
            <span>{Math.abs(data.stats.errorRateChange ?? 0).toFixed(2)}% {(data.stats.errorRateChange ?? 0) < 0 ? 'improvement' : 'increase'}</span>
          </div>
        </div>

        <div className="stat-card critical">
          <div className="stat-header">
            <span className="stat-title">Total Errors (1h)</span>
            <span className="stat-icon">❌</span>
          </div>
          <div className="stat-value">{(data.stats.totalErrors ?? 0).toLocaleString()}</div>
          <div className="stat-change up">
            <span>↗️</span>
            <span>+{data.stats.totalErrorsChange ?? 0} from last hour</span>
          </div>
        </div>

        <div className="stat-card warning">
          <div className="stat-header">
            <span className="stat-title">5xx Server Errors</span>
            <span className="stat-icon">🔴</span>
          </div>
          <div className="stat-value">{data.stats.serverErrors5xx ?? 0}</div>
          <div className="stat-change up">
            <span>↗️</span>
            <span>{(data.stats.serverErrorPercent ?? 0).toFixed(1)}% of errors</span>
          </div>
        </div>

        <div className="stat-card info">
          <div className="stat-header">
            <span className="stat-title">4xx Client Errors</span>
            <span className="stat-icon">⚠️</span>
          </div>
          <div className="stat-value">{data.stats.clientErrors4xx ?? 0}</div>
          <div className="stat-change up">
            <span>↗️</span>
            <span>{(data.stats.clientErrorPercent ?? 0).toFixed(1)}% of errors</span>
          </div>
        </div>
      </div>

      <div className="table-card">
        <h3>❌ Recent Errors</h3>
        <table>
          <thead>
            <tr>
              <th>Timestamp</th>
              <th>Endpoint</th>
              <th>Status Code</th>
              <th>Error Type</th>
              <th>Message</th>
              <th>User Impact</th>
            </tr>
          </thead>
          <tbody>
            {data.recentErrors && data.recentErrors.length > 0 ? (
              data.recentErrors.map((err, idx) => (
                <tr key={idx}>
                  <td>{err.timestamp}</td>
                  <td><code>{err.endpoint}</code></td>
                  <td><span className={`error-badge error-${err.statusCode}`}>{err.statusCode}</span></td>
                  <td>{err.errorType}</td>
                  <td>{err.message}</td>
                  <td><span className={`impact-${err.impact.toLowerCase()}`}>{err.impact}</span></td>
                </tr>
              ))
            ) : (
              <tr>
                <td colSpan={6} style={{ textAlign: 'center', color: '#8891a3' }}>
                  No recent errors
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      <div className="table-card">
        <h3>🎯 Error Rate by Endpoint</h3>
        <table>
          <thead>
            <tr>
              <th>Endpoint</th>
              <th>Total Requests</th>
              <th>Errors</th>
              <th>Error Rate</th>
              <th>Most Common Error</th>
              <th>Status</th>
            </tr>
          </thead>
          <tbody>
            {data.endpointErrorRates && data.endpointErrorRates.length > 0 ? (
              data.endpointErrorRates.map((ep, idx) => (
                <tr key={idx}>
                  <td><code>{ep.endpoint}</code></td>
                  <td>{(ep.totalRequests ?? 0).toLocaleString()}</td>
                  <td>{ep.errors ?? 0}</td>
                  <td>
                    <div className="error-rate-bar">
                      <div className="error-rate-fill" style={{ width: `${(ep.errorRate ?? 0) * 10}%` }}></div>
                    </div>
                    <strong className={(ep.errorRate ?? 0) > 1 ? 'error-high' : (ep.errorRate ?? 0) > 0.5 ? 'error-medium' : 'error-low'}>
                      {(ep.errorRate ?? 0).toFixed(1)}%
                    </strong>
                  </td>
                  <td>{ep.mostCommonError}</td>
                  <td><span className={`status-${ep.status.toLowerCase()}`}>{ep.status}</span></td>
                </tr>
              ))
            ) : (
              <tr>
                <td colSpan={6} style={{ textAlign: 'center', color: '#8891a3' }}>
                  No endpoint data available
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      <div className="table-card">
        <h3>🔍 Top Error Messages</h3>
        <table>
          <thead>
            <tr>
              <th>Rank</th>
              <th>Error Message</th>
              <th>Count</th>
              <th>% of Total</th>
            </tr>
          </thead>
          <tbody>
            {data.topErrorMessages && data.topErrorMessages.length > 0 ? (
              data.topErrorMessages.map((msg) => (
                <tr key={msg.rank}>
                  <td>
                    {msg.rank <= 3 ? (
                      <span className={`rank-badge rank-${msg.rank}`}>{msg.rank}</span>
                    ) : (
                      msg.rank
                    )}
                  </td>
                  <td>{msg.message}</td>
                  <td>{msg.count}</td>
                  <td>{msg.percent}%</td>
                </tr>
              ))
            ) : (
              <tr>
                <td colSpan={4} style={{ textAlign: 'center', color: '#8891a3' }}>
                  No error message data
                </td>
              </tr>
            )}
          </tbody>
        </table>
      </div>

      <div className="table-card">
        <h3>🚨 Active Error Alerts</h3>
        <div className="alerts-grid">
          {data.activeAlerts && data.activeAlerts.length > 0 ? (
            data.activeAlerts.map((alert, idx) => (
              <div key={idx} className={`alert-card ${alert.severity}`}>
                <div className="alert-icon">
                  {alert.severity === 'critical' ? '🔴' : alert.severity === 'warning' ? '⚠️' : 'ℹ️'}
                </div>
                <div className="alert-content">
                  <div className="alert-title">{alert.title}</div>
                  <div className="alert-desc">{alert.description}</div>
                  <div className="alert-time">Started: {alert.startedAt}</div>
                </div>
              </div>
            ))
          ) : (
            <div style={{ textAlign: 'center', color: '#00ff88', padding: '20px' }}>
              ✅ No active alerts - All systems normal
            </div>
          )}
        </div>
      </div>
    </div>
  );
};