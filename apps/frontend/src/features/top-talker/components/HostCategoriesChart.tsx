import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import { HostCategory } from '../top-talker-types';

Chart.register(...registerables);

interface HostCategoriesChartProps {
  categories: HostCategory[];
}

export const HostCategoriesChart: React.FC<HostCategoriesChartProps> = ({ categories }) => {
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
      type: 'pie',
      data: {
        labels: categories.map(c => c.category),
        datasets: [
          {
            data: categories.map(c => c.totalBytes),
            backgroundColor: ['rgba(0, 255, 255, 0.6)', 'rgba(255, 170, 0, 0.6)'],
            borderColor: ['#00ffff', '#ffaa00'],
            borderWidth: 2,
          },
        ],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: {
            position: 'right',
            labels: { color: '#8891a3' },
          },
          tooltip: {
            callbacks: {
              label: (context) => {
                const category = categories[context.dataIndex];
                return `${category.category}: ${category.hostCount} hosts (${category.trafficPercent}%)`;
              },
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
  }, [categories]);

  return (
    <div className="chart-card">
      <h3>🏢 Host Categories</h3>
      <div className="chart-container-inner">
        <canvas ref={chartRef}></canvas>
      </div>
    </div>
  );
};
