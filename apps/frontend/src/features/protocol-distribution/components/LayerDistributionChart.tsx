import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import { LayerDistribution } from '../protocol-distribution-types';

Chart.register(...registerables);

interface LayerDistributionChartProps {
  layers: LayerDistribution[];
}

export const LayerDistributionChart: React.FC<LayerDistributionChartProps> = ({ layers }) => {
  const chartRef = useRef<HTMLCanvasElement>(null);
  const chartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    if (!chartRef.current) return;
    const ctx = chartRef.current.getContext('2d');
    if (!ctx) return;

    if (chartInstance.current) chartInstance.current.destroy();

    chartInstance.current = new Chart(ctx, {
      type: 'bar',
      data: {
        labels: layers.map(l => l.layerName),
        datasets: [{
          label: 'Traffic Volume',
          data: layers.map(l => l.trafficVolume),
          backgroundColor: ['rgba(0, 255, 255, 0.6)', 'rgba(0, 255, 136, 0.6)', 'rgba(255, 170, 0, 0.6)', 'rgba(170, 0, 255, 0.6)'],
          borderColor: ['#00ffff', '#00ff88', '#ffaa00', '#aa00ff'],
          borderWidth: 2,
        }],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: { display: false },
        },
        scales: {
          x: { ticks: { color: '#8891a3' }, grid: { color: 'rgba(136, 145, 163, 0.1)' } },
          y: {
            beginAtZero: true,
            ticks: { color: '#8891a3' },
            grid: { color: 'rgba(136, 145, 163, 0.1)' },
          },
        },
      },
    });

    return () => {
      if (chartInstance.current) chartInstance.current.destroy();
    };
  }, [layers]);

  return (
    <div className="chart-card">
      <h3>📊 OSI Layer Distribution</h3>
      <div className="chart-container-inner">
        <canvas ref={chartRef}></canvas>
      </div>
    </div>
  );
};
