import React from 'react';
import { useLatency } from '../hooks/useLatency';
import '../styles/latency.css';

// ─── Smart latency formatter ─────────────────────────────────────────────────
// Input: milliseconds (sudah dikonversi dari ns di backend)
function formatLatency(ms: number): string {
  if (ms === null || ms === undefined || isNaN(ms) || ms === 0) return '0ms';
  const abs = Math.abs(ms);
  if (abs < 1)          return `${(ms * 1000).toFixed(1)}µs`;
  if (abs < 1_000)      return `${ms.toFixed(1)}ms`;
  if (abs < 60_000)     return `${(ms / 1_000).toFixed(2)}s`;
  if (abs < 3_600_000)  return `${(ms / 60_000).toFixed(1)}m`;
  return                      `${(ms / 3_600_000).toFixed(1)}h`;
}

// Format change % — backend mengembalikan nilai persen, bukan ms
function formatChange(pct: number): string {
  if (pct === 0) return '0.0%';
  const sign = pct > 0 ? '+' : '';
  return `${sign}${pct.toFixed(1)}%`;
}

// Heatmap threshold — disesuaikan dengan data real (ms)
// Bucket: < 50ms | 50–200ms | 200ms–1s | > 1s
function heatmapLevel(ms: number): 'low' | 'medium' | 'high' | 'critical' {
  if (ms < 50)    return 'low';
  if (ms < 200)   return 'medium';
  if (ms < 1_000) return 'high';
  return 'critical';
}

interface LatencyDashboardProps {
  timeRange: string;
  onTimeRangeChange: (range: string) => void;
}

export const LatencyDashboard: React.FC<LatencyDashboardProps> = ({
  timeRange,
  onTimeRangeChange,
}) => {
  const { data, loading, error } = useLatency(timeRange);

  if (loading) return <div className="loading">Loading...</div>;
  if (error)   return <div className="error">Error: {error}</div>;
  if (!data)   return null;

  return (
    <div className="latency-dashboard">

      {/* ── Header ── */}
      <div className="dashboard-header">
        <div>
          <h2>Network Latency Monitoring</h2>
          <p>Real-time latency tracking and round-trip time analysis</p>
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

      {/* ── Stat Cards ── */}
      <div className="stats-grid">

        <div className="stat-card success">
          <div className="stat-header">
            <span className="stat-title">Avg Latency</span>
            <span className="stat-icon">⚡</span>
          </div>
          <div className="stat-value">{formatLatency(data.stats.avgLatency)}</div>
          <div className={`stat-change ${data.stats.avgChange < 0 ? 'down' : 'up'}`}>
            <span>{data.stats.avgChange < 0 ? '↘️' : '↗️'}</span>
            <span>
              {formatChange(data.stats.avgChange)}{' '}
              {data.stats.avgChange < 0 ? 'improvement' : 'increase'}
            </span>
          </div>
        </div>

        <div className="stat-card info">
          <div className="stat-header">
            <span className="stat-title">P95 Latency</span>
            <span className="stat-icon">📊</span>
          </div>
          <div className="stat-value">{formatLatency(data.stats.p95Latency)}</div>
          <div className={`stat-change ${data.stats.p95Change < 0 ? 'down' : 'up'}`}>
            <span>{data.stats.p95Change < 0 ? '↘️' : '↗️'}</span>
            <span>
              {formatChange(data.stats.p95Change)}{' '}
              {data.stats.p95Change < 0 ? 'better' : 'worse'}
            </span>
          </div>
        </div>

        <div className="stat-card warning">
          <div className="stat-header">
            <span className="stat-title">Max Latency (1h)</span>
            <span className="stat-icon">📈</span>
          </div>
          <div className="stat-value">{formatLatency(data.stats.maxLatency)}</div>
          <div className="stat-change up">
            <span>↗️</span>
            <span>Spike detected</span>
          </div>
        </div>

        <div className="stat-card critical">
          <div className="stat-header">
            <span className="stat-title">Jitter</span>
            <span className="stat-icon">📉</span>
          </div>
          <div className="stat-value">{formatLatency(data.stats.jitter)}</div>
          <div className="stat-change up">
            <span>↗️</span>
            <span>variance</span>
          </div>
        </div>

      </div>

      {/* ── Percentiles Table ── */}
      <div className="table-card">
        <h3>📈 Latency Percentiles</h3>
        <table>
          <thead>
            <tr>
              <th>Percentile</th>
              <th>Latency</th>
              <th>Status</th>
            </tr>
          </thead>
          <tbody>
            {data.percentiles.map((p, idx) => (
              <tr key={idx}>
                <td><strong>{p.percentile}</strong></td>
                <td>{formatLatency(p.latency)}</td>
                <td>
                  <span className={`latency-${p.status.toLowerCase()}`}>
                    {p.status}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* ── Endpoints Table ── */}
      <div className="table-card">
        <h3>🎯 Monitored Endpoints Latency</h3>
        <table>
          <thead>
            <tr>
              <th>Endpoint</th>
              <th>Type</th>
              <th>Current RTT</th>
              <th>Avg (1h)</th>
              <th>Min</th>
              <th>Max</th>
              <th>Jitter</th>
              <th>Status</th>
            </tr>
          </thead>
          <tbody>
            {data.endpoints.map((ep, idx) => (
              <tr key={idx}>
                <td><code>{ep.endpoint}</code></td>
                <td>{ep.type}</td>
                <td>{formatLatency(ep.currentRTT)}</td>
                <td>{formatLatency(ep.avgRTT)}</td>
                <td>{formatLatency(ep.minRTT)}</td>
                <td>{formatLatency(ep.maxRTT)}</td>
                <td>{formatLatency(ep.jitter)}</td>
                <td>
                  <span className={`status-${ep.status.toLowerCase()}`}>
                    {ep.status}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* ── Heatmap ── */}
      <div className="table-card">
        <h3>🔥 Latency Heatmap (Last 24 Hours)</h3>
        <div className="heatmap-time">
          {data.heatmap.map((row, idx) => (
            <div key={idx} className="heatmap-row">
              <div className="heatmap-label">{row.timeRange}</div>
              <div className="heatmap-cells">
                {row.cells.map((cell, cellIdx) => (
                  <div
                    key={cellIdx}
                    className="heatmap-cell"
                    data-latency={heatmapLevel(cell)}
                    title={formatLatency(cell)}
                  />
                ))}
              </div>
            </div>
          ))}
        </div>
        <div className="heatmap-legend">
          <span className="legend-item">
            <div className="legend-color" style={{ background: '#00ff88' }} />
            Low (&lt;50ms)
          </span>
          <span className="legend-item">
            <div className="legend-color" style={{ background: '#00ffff' }} />
            Medium (50–200ms)
          </span>
          <span className="legend-item">
            <div className="legend-color" style={{ background: '#ffaa00' }} />
            High (200ms–1s)
          </span>
          <span className="legend-item">
            <div className="legend-color" style={{ background: '#ff0066' }} />
            Critical (&gt;1s)
          </span>
        </div>
      </div>

      {/* ── Trends ── */}
      <div className="table-card">
        <h3>⏱️ Latency Trends</h3>
        <div className="trend-grid">
          {data.trends.map((trend, idx) => (
            <div key={idx} className="trend-item">
              <div className="trend-label">{trend.period}</div>
              <div className="trend-value">{formatLatency(trend.value)}</div>
              <div className={`trend-change ${trend.change < 0 ? 'down' : 'up'}`}>
                {trend.change < 0 ? '↘️' : '↗️'}{' '}
                {formatChange(trend.change)}
              </div>
            </div>
          ))}
        </div>
      </div>

    </div>
  );
};