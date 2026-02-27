import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import { FlowTimelinePoint } from '../flow-types';

Chart.register(...registerables);

interface FlowTimelineChartProps {
  timeline: FlowTimelinePoint[];
}

export const FlowTimelineChart: React.FC<FlowTimelineChartProps> = ({ timeline }) => {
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
            label: 'Flow Count',
            data: timeline.map(p => p.flowCount),
            borderColor: '#00ffff',
            backgroundColor: 'rgba(0, 255, 255, 0.1)',
            borderWidth: 2,
            fill: true,
            tension: 0.4,
            yAxisID: 'y',
          },
          {
            label: 'Flows/Sec',
            data: timeline.map(p => p.flowsPerSec),
            borderColor: '#aa00ff',
            backgroundColor: 'rgba(170, 0, 255, 0.1)',
            borderWidth: 2,
            fill: true,
            tension: 0.4,
            yAxisID: 'y1',
          },
        ],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        interaction: {
          mode: 'index',
          intersect: false,
        },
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
            type: 'linear',
            display: true,
            position: 'left',
            beginAtZero: true,
            ticks: { color: '#8891a3' },
            grid: { color: 'rgba(136, 145, 163, 0.1)' },
            title: {
              display: true,
              text: 'Flow Count',
              color: '#00ffff',
            },
          },
          y1: {
            type: 'linear',
            display: true,
            position: 'right',
            beginAtZero: true,
            ticks: { color: '#8891a3' },
            grid: { drawOnChartArea: false },
            title: {
              display: true,
              text: 'Flows/Sec',
              color: '#aa00ff',
            },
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
      <h3>📊 Flow Timeline (Last 2 Hours)</h3>
      <div style={{ height: '300px' }}>
        <canvas ref={chartRef}></canvas>
      </div>
    </div>
  );
};
