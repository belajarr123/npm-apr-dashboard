import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import type { ThreatTypeTrend, GeoTrend, TimeRange } from '../types';

Chart.register(...registerables);

interface Props {
  threatTypeTrends: ThreatTypeTrend[];
  geoTrends: GeoTrend[];
  timeRange: TimeRange;
}

function formatLabel(ts: string, tr: TimeRange): string {
  const d = new Date(ts);
  if (tr === '1h' || tr === '6h' || tr === '24h') {
    return d.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' });
  }
  return d.toLocaleDateString('id-ID', { day: '2-digit', month: 'short' }) +
    ' ' + d.toLocaleTimeString('id-ID', { hour: '2-digit' });
}

const TYPE_COLORS = ['#00ffff', '#ff0066', '#ffaa00', '#00ff88', '#aa00ff'];
const GEO_COLORS  = ['#ff6600', '#00ffff', '#ff0066', '#22c55e'];

const cardStyle: React.CSSProperties = {
  background: 'rgba(20, 30, 60, 0.6)',
  border: '1px solid rgba(0, 255, 255, 0.2)',
  borderRadius: '12px',
  padding: '20px',
};

const titleStyle: React.CSSProperties = {
  fontSize: '1.1rem',
  fontWeight: 600,
  marginBottom: '15px',
  color: '#e8edf4',
};

const tooltipBase = {
  backgroundColor: 'rgba(20, 30, 60, 0.9)',
  titleColor: '#00ffff',
  bodyColor: '#e8edf4',
  borderColor: '#00ffff',
  borderWidth: 1,
};

const TrendCharts: React.FC<Props> = ({ threatTypeTrends, geoTrends, timeRange }) => {
  const typeRef = useRef<HTMLCanvasElement>(null);
  const geoRef = useRef<HTMLCanvasElement>(null);
  const typeInstance = useRef<Chart | null>(null);
  const geoInstance = useRef<Chart | null>(null);

  useEffect(() => {
    // ── Threat Type Trends ──
    if (typeRef.current && threatTypeTrends.length > 0) {
      typeInstance.current?.destroy();

      // Use the longest series as the shared label axis
      const longest = threatTypeTrends.reduce((a, b) => (a.points.length >= b.points.length ? a : b));
      const labels = longest.points.map(p => formatLabel(p.timestamp, timeRange));

      const datasets = threatTypeTrends.map((trend, i) => ({
        label: trend.label,
        data: trend.points.map(p => p.count),
        borderColor: TYPE_COLORS[i % TYPE_COLORS.length],
        backgroundColor: TYPE_COLORS[i % TYPE_COLORS.length] + '18',
        fill: false,
        tension: 0.4,
        borderWidth: 2,
        pointRadius: trend.points.length > 60 ? 0 : 2,
        pointBackgroundColor: TYPE_COLORS[i % TYPE_COLORS.length],
      }));

      const ctx = typeRef.current.getContext('2d');
      if (ctx) {
        typeInstance.current = new Chart(ctx, {
          type: 'line',
          data: { labels, datasets },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
              legend: {
                position: 'bottom',
                labels: { color: '#e8edf4', padding: 12, font: { size: 11 } },
              },
              tooltip: tooltipBase,
            },
            scales: {
              x: { grid: { display: false }, ticks: { color: '#8891a3', maxTicksLimit: 10 } },
              y: { beginAtZero: true, grid: { color: 'rgba(0, 255, 255, 0.1)' }, ticks: { color: '#8891a3' } },
            },
          },
        });
      }
    }

    // ── Geographic Trends ──
    if (geoRef.current && geoTrends.length > 0) {
      geoInstance.current?.destroy();

      const longest = geoTrends.reduce((a, b) => (a.points.length >= b.points.length ? a : b));
      const labels = longest.points.map(p => formatLabel(p.timestamp, timeRange));

      const datasets = geoTrends.map((trend, i) => ({
        label: trend.country,
        data: trend.points.map(p => p.count),
        borderColor: GEO_COLORS[i % GEO_COLORS.length],
        backgroundColor: GEO_COLORS[i % GEO_COLORS.length] + '18',
        fill: false,
        tension: 0.4,
        borderWidth: 2,
        pointRadius: trend.points.length > 60 ? 0 : 2,
        pointBackgroundColor: GEO_COLORS[i % GEO_COLORS.length],
      }));

      const ctx = geoRef.current.getContext('2d');
      if (ctx) {
        geoInstance.current = new Chart(ctx, {
          type: 'line',
          data: { labels, datasets },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
              legend: {
                position: 'bottom',
                labels: { color: '#e8edf4', padding: 12, font: { size: 11 } },
              },
              tooltip: tooltipBase,
            },
            scales: {
              x: { grid: { display: false }, ticks: { color: '#8891a3', maxTicksLimit: 10 } },
              y: { beginAtZero: true, grid: { color: 'rgba(0, 255, 255, 0.1)' }, ticks: { color: '#8891a3' } },
            },
          },
        });
      }
    }

    return () => {
      typeInstance.current?.destroy();
      geoInstance.current?.destroy();
    };
  }, [threatTypeTrends, geoTrends, timeRange]);

  return (
    <div style={{
      display: 'grid',
      gridTemplateColumns: 'repeat(auto-fit, minmax(400px, 1fr))',
      gap: '20px',
      marginBottom: '20px',
    }}>
      <div style={cardStyle}>
        <h3 style={titleStyle}>📊 Threat Type Trends</h3>
        <div style={{ height: '300px' }}>
          <canvas ref={typeRef} />
        </div>
      </div>

      <div style={cardStyle}>
        <h3 style={titleStyle}>🌐 Geographic Trends</h3>
        <div style={{ height: '300px' }}>
          <canvas ref={geoRef} />
        </div>
      </div>
    </div>
  );
};

export default TrendCharts;
