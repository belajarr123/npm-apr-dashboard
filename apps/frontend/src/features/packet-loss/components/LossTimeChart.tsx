import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import { HourlyLoss } from '../types';

Chart.register(...registerables);

interface LossTimeChartProps {
  hourlyPattern: HourlyLoss[];
}

export const LossTimeChart: React.FC<LossTimeChartProps> = ({ hourlyPattern }) => {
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
        labels: hourlyPattern.map(p => `${p.hour}:00`),
        datasets: [
          {
            label: 'Loss Rate (%)',
            data: hourlyPattern.map(p => p.lossRate),
            backgroundColor: 'rgba(255, 0, 102, 0.6)',
            borderColor: '#ff0066',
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
  }, [hourlyPattern]);

  return (
    <div className="chart-card">
      <h3>⏰ Loss by Time of Day</h3>
      <div className="chart-container-inner">
        <canvas ref={chartRef}></canvas>
      </div>
    </div>
  );
};
