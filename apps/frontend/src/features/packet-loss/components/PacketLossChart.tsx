import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import { PacketLossTimelinePoint } from '../types';

Chart.register(...registerables);

interface PacketLossChartProps {
  timeline: PacketLossTimelinePoint[];
}

export const PacketLossChart: React.FC<PacketLossChartProps> = ({ timeline }) => {
  const chartRef = useRef<HTMLCanvasElement>(null);
  const chartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    if (!chartRef.current) return;

    const ctx = chartRef.current.getContext('2d');
    if (!ctx) return;

    if (chartInstance.current) {
      chartInstance.current.destroy();
    }

    chartInstance.current = new Chart(ctx, {
      type: 'line',
      data: {
        labels: timeline.map(p => new Date(p.timestamp).toLocaleTimeString()),
        datasets: [
          {
            label: 'Packet Loss Rate (%)',
            data: timeline.map(p => p.lossRate),
            borderColor: '#ff0066',
            backgroundColor: 'rgba(255, 0, 102, 0.1)',
            borderWidth: 2,
            fill: true,
            tension: 0.4,
          },
        ],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: {
            display: true,
            labels: { color: '#8891a3' },
          },
          tooltip: {
            mode: 'index',
            intersect: false,
          },
        },
        scales: {
          x: {
            ticks: { color: '#8891a3' },
            grid: { color: 'rgba(136, 145, 163, 0.1)' },
          },
          y: {
            beginAtZero: true,
            ticks: { color: '#8891a3' },
            grid: { color: 'rgba(136, 145, 163, 0.1)' },
          },
        },
      },
    });

    return () => {
      if (chartInstance.current) {
        chartInstance.current.destroy();
      }
    };
  }, [timeline]);

  return (
    <div className="chart-card">
      <h3>📊 Real-time Packet Loss Rate</h3>
      <div style={{ height: '300px' }}>
        <canvas ref={chartRef}></canvas>
      </div>
    </div>
  );
};
