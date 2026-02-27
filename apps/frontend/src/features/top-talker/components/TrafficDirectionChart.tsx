import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import { TrafficDirection } from '../top-talker-types';

Chart.register(...registerables);

interface TrafficDirectionChartProps {
  directions: TrafficDirection[];
}

export const TrafficDirectionChart: React.FC<TrafficDirectionChartProps> = ({ directions }) => {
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
        labels: directions.map(d => d.host),
        datasets: [
          {
            label: 'Inbound',
            data: directions.map(d => d.inboundBytes),
            backgroundColor: 'rgba(0, 255, 136, 0.6)',
            borderColor: '#00ff88',
            borderWidth: 1,
          },
          {
            label: 'Outbound',
            data: directions.map(d => d.outboundBytes),
            backgroundColor: 'rgba(170, 0, 255, 0.6)',
            borderColor: '#aa00ff',
            borderWidth: 1,
          },
        ],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        indexAxis: 'y',
        plugins: {
          legend: {
            display: true,
            labels: { color: '#8891a3' },
          },
        },
        scales: {
          x: {
            stacked: true,
            ticks: { color: '#8891a3' },
            grid: { color: 'rgba(136, 145, 163, 0.1)' },
          },
          y: {
            stacked: true,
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
  }, [directions]);

  return (
    <div className="chart-card">
      <h3>↔️ Traffic Direction</h3>
      <div className="chart-container-inner">
        <canvas ref={chartRef}></canvas>
      </div>
    </div>
  );
};
