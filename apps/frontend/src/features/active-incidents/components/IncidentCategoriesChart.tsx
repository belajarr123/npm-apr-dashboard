import React, { useEffect, useRef } from 'react';
import { Chart, ChartConfiguration } from 'chart.js/auto';
import { IncidentCategory } from '../active-incidents-types';

interface IncidentCategoriesChartProps {
  data: IncidentCategory[];
}

export const IncidentCategoriesChart: React.FC<IncidentCategoriesChartProps> = ({ data }) => {
  const chartRef = useRef<HTMLCanvasElement>(null);
  const chartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    if (!chartRef.current || !data.length) return;

    // Destroy existing chart
    if (chartInstance.current) {
      chartInstance.current.destroy();
    }

    const ctx = chartRef.current.getContext('2d');
    if (!ctx) return;

    const config: ChartConfiguration = {
      type: 'doughnut',
      data: {
        labels: data.map(item => item.category),
        datasets: [
          {
            data: data.map(item => item.count),
            backgroundColor: [
              '#ff0066',
              '#ffaa00',
              '#00ffff',
              '#00ff88',
              '#aa00ff',
              '#ff00ff',
              '#0066ff',
              '#ff6600',
            ],
            borderColor: '#0a0e1a',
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
            labels: {
              color: '#e8edf4',
              font: {
                family: 'JetBrains Mono',
                size: 11,
              },
              padding: 15,
            },
          },
          tooltip: {
            backgroundColor: 'rgba(20, 30, 60, 0.95)',
            titleColor: '#00ffff',
            bodyColor: '#e8edf4',
            borderColor: '#00ffff',
            borderWidth: 1,
            callbacks: {
              label: (context) => {
                const label = context.label || '';
                const value = context.parsed || 0;
                const category = data.find(c => c.category === label);
                const percentage = category ? category.percentage.toFixed(1) : '0';
                return `${label}: ${value} (${percentage}%)`;
              },
            },
          },
        },
      },
    };

    chartInstance.current = new Chart(ctx, config);

    return () => {
      if (chartInstance.current) {
        chartInstance.current.destroy();
      }
    };
  }, [data]);

  return (
    <div className="chart-card">
      <h3>📊 Incident Categories</h3>
      <div className="chart-container-inner" style={{ height: '300px' }}>
        <canvas ref={chartRef}></canvas>
      </div>
    </div>
  );
};
