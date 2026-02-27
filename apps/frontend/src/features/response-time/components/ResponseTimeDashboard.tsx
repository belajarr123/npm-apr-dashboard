import React from 'react';
import { useResponseTime } from '../hooks/useResponseTime';
import { EndpointPerformance } from '../response-time-types'; //
import '../styles/response-time.css'; //

// PERBAIKAN: Menambahkan kembali Interface yang hilang (Error TS2304)
interface ResponseTimeDashboardProps {
  timeRange: string;
  onTimeRangeChange: (range: string) => void;
}

export const ResponseTimeDashboard: React.FC<ResponseTimeDashboardProps> = ({
  timeRange,
  onTimeRangeChange,
}) => {
  const { data, loading, error } = useResponseTime(timeRange); //

  if (loading) return <div className="loading">Loading...</div>; //
  if (error) return <div className="error">Error: {error}</div>; //
  if (!data) return null; //

  return (
    <div className="response-time-dashboard">
      <div className="dashboard-header">
        <div>
          <h2>Application Response Time Monitoring</h2>
          <p>Real-time response time tracking and performance analysis</p>
          <span className="last-update">⏱️ Last Update: {new Date().toLocaleString()}</span>
        </div>
        <div className="time-range-selector">
          {/* PERBAIKAN: Memastikan onTimeRangeChange digunakan (Error TS6133) */}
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
        {/* Stat Cards */}
        <div className="stat-card success">
          <div className="stat-header">
            <span className="stat-title">Avg Response Time</span>
            <span className="stat-icon">⚡</span>
          </div>
          <div className="stat-value">{data.stats.avgResponseTime.toFixed(2)}ms</div>
        </div>

        <div className="stat-card critical">
          <div className="stat-header">
            <span className="stat-title">Slow Requests (&gt;1s)</span>
            <span className="stat-icon">🐌</span>
          </div>
          <div className="stat-value">{data.stats.slowRequests}</div>
          <div className="stat-change up">
            <span>↗️</span>
            <span>{((data.stats.slowRequests / data.stats.totalRequests) * 100).toFixed(1)}% of total</span>
          </div>
        </div>
      </div>

      <div className="table-card">
        <h3>📈 Response Time Percentiles</h3>
        <table>
          <thead>
            <tr>
              <th>Percentile</th>
              <th>Response Time</th>
            </tr>
          </thead>
          <tbody>
            <tr>
              <td><strong>P50</strong></td>
              <td>{data.percentiles.p50.toFixed(2)}ms</td>
            </tr>
            <tr>
              <td><strong>P75</strong></td>
              <td>{data.percentiles.p75.toFixed(2)}ms</td>
            </tr>
            <tr>
              <td><strong>P90</strong></td>
              <td>{data.percentiles.p90.toFixed(2)}ms</td>
            </tr>
            <tr>
              <td><strong>P95</strong></td>
              <td>{data.percentiles.p95.toFixed(2)}ms</td>
            </tr>
            <tr>
              <td><strong>P99</strong></td>
              <td>{data.percentiles.p99.toFixed(2)}ms</td>
            </tr>
          </tbody>
        </table>
      </div>

      <div className="table-card">
        <h3>🎯 Endpoint Performance</h3>
        <table>
          <thead>
            <tr>
              <th>Endpoint</th>
              <th>Request Count</th>
              <th>Avg Response</th>
              <th>P95 Response</th>
            </tr>
          </thead>
          <tbody>
            {/* Menggunakan endpointPerformance sesuai response-time-types.ts */}
            {data.endpointPerformance.map((ep: EndpointPerformance, idx: number) => (
              <tr key={idx}>
                <td><code>{ep.endpoint}</code></td>
                <td>{ep.requestCount}</td>
                <td>{ep.avgResponseTime.toFixed(2)}ms</td>
                <td>{ep.p95ResponseTime.toFixed(2)}ms</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
};