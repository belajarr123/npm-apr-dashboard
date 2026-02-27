import React, { useEffect, useRef } from 'react';
import Chart from 'chart.js/auto';
import type { TimelinePoint, ProtocolDist } from '../types';

interface SessionChartsProps {
  sessionTimeline: TimelinePoint[];
  protocolDist: ProtocolDist[];
}

export const SessionCharts: React.FC<SessionChartsProps> = ({ sessionTimeline, protocolDist }) => {
  const timelineChartRef = useRef<HTMLCanvasElement>(null);
  const protocolChartRef = useRef<HTMLCanvasElement>(null);
  const timelineChartInstance = useRef<Chart | null>(null);
  const protocolChartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    if (timelineChartRef.current && sessionTimeline.length > 0) {
      if (timelineChartInstance.current) timelineChartInstance.current.destroy();

      const ctx = timelineChartRef.current.getContext('2d');
      if (ctx) {
        timelineChartInstance.current = new Chart(ctx, {
          type: 'line',
          data: {
            labels: sessionTimeline.map(p => new Date(p.timestamp).toLocaleTimeString()),
            datasets: [{
              label: 'Session Count',
              data: sessionTimeline.map(p => p.sessionCount),
              borderColor: '#00ff88',
              backgroundColor: 'rgba(0, 255, 136, 0.1)',
              fill: true,
              tension: 0.4,
            }],
          },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            scales: {
              y: { beginAtZero: true, ticks: { color: 'var(--text-secondary)' }, grid: { color: 'rgba(255,255,255,0.05)' } },
              x: { ticks: { color: 'var(--text-secondary)' }, grid: { display: false } },
            },
            plugins: { legend: { labels: { color: 'var(--text-primary)' } } },
          },
        });
      }
    }
    return () => { if (timelineChartInstance.current) timelineChartInstance.current.destroy(); };
  }, [sessionTimeline]);

  useEffect(() => {
    if (protocolChartRef.current && protocolDist.length > 0) {
      if (protocolChartInstance.current) protocolChartInstance.current.destroy();

      const ctx = protocolChartRef.current.getContext('2d');
      if (ctx) {
        protocolChartInstance.current = new Chart(ctx, {
          type: 'doughnut',
          data: {
            labels: protocolDist.map(p => p.protocol.toUpperCase()),
            datasets: [{
              data: protocolDist.map(p => p.count),
              backgroundColor: ['#00ffff', '#00ff88', '#aa00ff', '#ff00aa', '#ffaa00'],
            }],
          },
          options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: { legend: { position: 'bottom', labels: { color: 'var(--text-primary)' } } },
          },
        });
      }
    }
    return () => { if (protocolChartInstance.current) protocolChartInstance.current.destroy(); };
  }, [protocolDist]);

  return (
    <div className="chart-grid">
      <div className="chart-card">
        <h3>📊 Session Timeline</h3>
        <div style={{ height: '300px' }}><canvas ref={timelineChartRef}></canvas></div>
      </div>
      <div className="chart-card">
        <h3>🎯 Sessions by Protocol</h3>
        <div className="chart-container-inner"><canvas ref={protocolChartRef}></canvas></div>
      </div>
    </div>
  );
};
