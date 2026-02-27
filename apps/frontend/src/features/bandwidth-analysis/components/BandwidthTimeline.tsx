import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import type { TimelinePoint, TimeRange } from '../bandwidth-analysis-types';

Chart.register(...registerables);

interface Props {
  timeline: TimelinePoint[];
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
  return d.toLocaleDateString('id-ID', { day: '2-digit', month: 'short' }) +
    ' ' + d.toLocaleTimeString('id-ID', { hour: '2-digit' });
}

function bytesToMbps(bytes: number, intervalSec: number): number {
  return (bytes * 8) / intervalSec / 1_000_000;
}

function getIntervalSeconds(tr: TimeRange): number {
  switch (tr) {
    case '1h':  return 300;    // 5 min
    case '6h':  return 1800;   // 30 min
    case '24h': return 3600;   // 1 h
    case '7d':  return 21600;  // 6 h
    case '30d': return 86400;  // 1 d
  }
}

const BandwidthTimeline: React.FC<Props> = ({ timeline, timeRange }) => {
  const canvasRef = useRef<HTMLCanvasElement>(null);
  const chartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    if (!canvasRef.current) return;
    chartInstance.current?.destroy();

    const intervalSec = getIntervalSeconds(timeRange);
    const labels = timeline.map(d => formatLabel(d.timestamp, timeRange));
    const inData = timeline.map(d => bytesToMbps(d.inBytes, intervalSec));
    const outData = timeline.map(d => bytesToMbps(d.outBytes, intervalSec));

    const ctx = canvasRef.current.getContext('2d');
    if (!ctx) return;

    chartInstance.current = new Chart(ctx, {
      type: 'line',
      data: {
        labels,
        datasets: [
          {
            label: 'Download (In)',
            data: inData,
            borderColor: '#00ffff',
            backgroundColor: 'rgba(0, 255, 255, 0.12)',
            fill: true,
            tension: 0.4,
            borderWidth: 2,
            pointRadius: timeline.length > 60 ? 0 : 2,
            pointBackgroundColor: '#00ffff',
          },
          {
            label: 'Upload (Out)',
            data: outData,
            borderColor: '#ff6600',
            backgroundColor: 'rgba(255, 102, 0, 0.1)',
            fill: true,
            tension: 0.4,
            borderWidth: 2,
            pointRadius: timeline.length > 60 ? 0 : 2,
            pointBackgroundColor: '#ff6600',
          },
        ],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: {
            position: 'bottom',
            labels: { color: '#e8edf4', padding: 16, font: { size: 12 } },
          },
          tooltip: {
            backgroundColor: 'rgba(20, 30, 60, 0.9)',
            titleColor: '#00ffff',
            bodyColor: '#e8edf4',
            borderColor: '#00ffff',
            borderWidth: 1,
            callbacks: {
              label: (ctx) => ` ${ctx.dataset.label}: ${(ctx.parsed.y ?? 0).toFixed(1)} Mbps`,
            },
          },
        },
        scales: {
          x: {
            grid: { display: false },
            ticks: { color: '#8891a3', maxTicksLimit: 12 },
          },
          y: {
            beginAtZero: true,
            grid: { color: 'rgba(0, 255, 255, 0.08)' },
            ticks: {
              color: '#8891a3',
              callback: (val) => `${val} Mbps`,
            },
          },
        },
      },
    });

    return () => { chartInstance.current?.destroy(); };
  }, [timeline, timeRange]);

  return (
    <div style={{
      background: 'rgba(20, 30, 60, 0.6)',
      border: '1px solid rgba(0, 255, 255, 0.2)',
      borderRadius: '12px',
      padding: '20px',
      marginBottom: '20px',
    }}>
      <h3 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '15px', color: '#e8edf4' }}>
        📈 Bandwidth Timeline ({timeRange})
      </h3>
      <div style={{ height: '350px' }}>
        <canvas ref={canvasRef} />
      </div>
    </div>
  );
};

export default BandwidthTimeline;