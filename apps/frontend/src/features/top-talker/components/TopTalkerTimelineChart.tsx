import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import { TopTalkerTimeline } from '../top-talker-types';

Chart.register(...registerables);

interface TopTalkerTimelineChartProps {
  timeline: TopTalkerTimeline[];
}

export const TopTalkerTimelineChart: React.FC<TopTalkerTimelineChartProps> = ({ timeline }) => {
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
      type: 'bar',
      data: {
        labels: timeline.map(p => new Date(p.timestamp).toLocaleTimeString()),
        datasets: [
          {
            label: 'Traffic (Bytes)',
            data: timeline.map(p => p.bytes),
            backgroundColor: 'rgba(0, 255, 255, 0.6)',
            borderColor: '#00ffff',
            borderWidth: 1,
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
            callbacks: {
              afterLabel: (context) => {
                const index = context.dataIndex;
                return `Top Host: ${timeline[index].topHost}`;
              },
            },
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
      <h3>📊 Top Talker Timeline</h3>
      <div style={{ height: '300px' }}>
        <canvas ref={chartRef}></canvas>
      </div>
    </div>
  );
};
