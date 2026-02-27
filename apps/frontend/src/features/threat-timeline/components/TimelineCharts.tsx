import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import type { TimelinePoint, TimeRange } from '../types';

Chart.register(...registerables);

interface Props {
  mainTimeline: TimelinePoint[];
  criticalTimeline: TimelinePoint[];
  highTimeline: TimelinePoint[];
  timeRange: TimeRange;
}

function formatLabel(ts: string, tr: TimeRange): string {
  const d = new Date(ts);
  if (tr === '1h' || tr === '6h') {
    return d.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' });
  }
  if (tr === '24h') {
    return d.toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' });
  }
  // 7d / 30d
  return d.toLocaleDateString('id-ID', { day: '2-digit', month: 'short' }) +
    ' ' + d.toLocaleTimeString('id-ID', { hour: '2-digit' });
}

const chartCardStyle: React.CSSProperties = {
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

const tooltipPlugin = {
  backgroundColor: 'rgba(20, 30, 60, 0.9)',
  titleColor: '#00ffff',
  bodyColor: '#e8edf4',
  borderColor: '#00ffff',
  borderWidth: 1,
};

const scaleX = {
  grid: { display: false },
  ticks: { color: '#8891a3', maxTicksLimit: 12 },
};

const scaleY = {
  beginAtZero: true,
  grid: { color: 'rgba(0, 255, 255, 0.1)' },
  ticks: { color: '#8891a3' },
};

const TimelineCharts: React.FC<Props> = ({ mainTimeline, criticalTimeline, highTimeline, timeRange }) => {
  const mainRef = useRef<HTMLCanvasElement>(null);
  const critRef = useRef<HTMLCanvasElement>(null);
  const highRef = useRef<HTMLCanvasElement>(null);

  const mainInstance = useRef<Chart | null>(null);
  const critInstance = useRef<Chart | null>(null);
  const highInstance = useRef<Chart | null>(null);

  useEffect(() => {
    // ── Main Timeline ──
    if (mainRef.current) {
      mainInstance.current?.destroy();
      const ctx = mainRef.current.getContext('2d');
      if (ctx) {
        mainInstance.current = new Chart(ctx, {
          type: 'line',
          data: {
            labels: mainTimeline.map(d => formatLabel(d.timestamp, timeRange)),
            datasets: [{
              label: 'Total Threats',
              data: mainTimeline.map(d => d.count),
              borderColor: '#00ffff',
              backgroundColor: 'rgba(0, 255, 255, 0.08)',
              fill: true,
              tension: 0.4,
              borderWidth: 2,
              pointRadius: mainTimeline.length > 60 ? 0 : 2,
              pointBackgroundColor: '#00ffff',
            }],
          },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
              legend: { display: false },
              tooltip: tooltipPlugin,
            },
            scales: { x: scaleX, y: scaleY },
          },
        });
      }
    }

    // ── Critical ──
    if (critRef.current) {
      critInstance.current?.destroy();
      const ctx = critRef.current.getContext('2d');
      if (ctx) {
        critInstance.current = new Chart(ctx, {
          type: 'line',
          data: {
            labels: criticalTimeline.map(d => formatLabel(d.timestamp, timeRange)),
            datasets: [{
              label: 'Critical',
              data: criticalTimeline.map(d => d.count),
              borderColor: '#ff0066',
              backgroundColor: 'rgba(255, 0, 102, 0.1)',
              fill: true,
              tension: 0.4,
              borderWidth: 2,
              pointRadius: criticalTimeline.length > 60 ? 0 : 2,
              pointBackgroundColor: '#ff0066',
            }],
          },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
              legend: { display: false },
              tooltip: { ...tooltipPlugin, titleColor: '#ff0066', borderColor: '#ff0066' },
            },
            scales: {
              x: scaleX,
              y: { ...scaleY, grid: { color: 'rgba(255, 0, 102, 0.1)' } },
            },
          },
        });
      }
    }

    // ── High ──
    if (highRef.current) {
      highInstance.current?.destroy();
      const ctx = highRef.current.getContext('2d');
      if (ctx) {
        highInstance.current = new Chart(ctx, {
          type: 'line',
          data: {
            labels: highTimeline.map(d => formatLabel(d.timestamp, timeRange)),
            datasets: [{
              label: 'High',
              data: highTimeline.map(d => d.count),
              borderColor: '#ffaa00',
              backgroundColor: 'rgba(255, 170, 0, 0.1)',
              fill: true,
              tension: 0.4,
              borderWidth: 2,
              pointRadius: highTimeline.length > 60 ? 0 : 2,
              pointBackgroundColor: '#ffaa00',
            }],
          },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
              legend: { display: false },
              tooltip: { ...tooltipPlugin, titleColor: '#ffaa00', borderColor: '#ffaa00' },
            },
            scales: {
              x: scaleX,
              y: { ...scaleY, grid: { color: 'rgba(255, 170, 0, 0.1)' } },
            },
          },
        });
      }
    }

    return () => {
      mainInstance.current?.destroy();
      critInstance.current?.destroy();
      highInstance.current?.destroy();
    };
  }, [mainTimeline, criticalTimeline, highTimeline, timeRange]);

  return (
    <>
      {/* Main timeline — full width, tall */}
      <div style={{ ...chartCardStyle, marginBottom: '20px' }}>
        <h3 style={titleStyle}>📈 Threat Activity Timeline ({timeRange})</h3>
        <div style={{ height: '400px' }}>
          <canvas ref={mainRef} />
        </div>
      </div>

      {/* Critical & High side by side */}
      <div style={{
        display: 'grid',
        gridTemplateColumns: 'repeat(auto-fit, minmax(400px, 1fr))',
        gap: '20px',
        marginBottom: '20px',
      }}>
        <div style={chartCardStyle}>
          <h3 style={titleStyle}>🔴 Critical Threats Over Time</h3>
          <div style={{ height: '280px' }}>
            <canvas ref={critRef} />
          </div>
        </div>

        <div style={chartCardStyle}>
          <h3 style={titleStyle}>🟠 High Priority Threats Over Time</h3>
          <div style={{ height: '280px' }}>
            <canvas ref={highRef} />
          </div>
        </div>
      </div>
    </>
  );
};

export default TimelineCharts;
