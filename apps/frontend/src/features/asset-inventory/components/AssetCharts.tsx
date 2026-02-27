import React, { useEffect, useRef } from 'react';
import Chart from 'chart.js/auto';
import type { AssetTypeDistribution, CriticalityDistribution } from '../types';

interface AssetChartsProps {
  assetsByType: AssetTypeDistribution[];
  assetsByCriticality: CriticalityDistribution[];
}

export const AssetCharts: React.FC<AssetChartsProps> = ({
  assetsByType,
  assetsByCriticality,
}) => {
  const typeChartRef = useRef<HTMLCanvasElement>(null);
  const critChartRef = useRef<HTMLCanvasElement>(null);
  const typeChartInstance = useRef<Chart | null>(null);
  const critChartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    if (typeChartRef.current && assetsByType.length > 0) {
      // Destroy existing chart
      if (typeChartInstance.current) {
        typeChartInstance.current.destroy();
      }

      const ctx = typeChartRef.current.getContext('2d');
      if (ctx) {
        typeChartInstance.current = new Chart(ctx, {
          type: 'doughnut',
          data: {
            labels: assetsByType.map((item) => item.type),
            datasets: [
              {
                data: assetsByType.map((item) => item.count),
                backgroundColor: [
                  'rgba(0, 255, 255, 0.8)',
                  'rgba(0, 255, 136, 0.8)',
                  'rgba(170, 0, 255, 0.8)',
                  'rgba(255, 0, 170, 0.8)',
                  'rgba(255, 170, 0, 0.8)',
                  'rgba(0, 170, 255, 0.8)',
                  'rgba(255, 85, 0, 0.8)',
                ],
                borderColor: 'rgba(0, 0, 0, 0.1)',
                borderWidth: 2,
              },
            ],
          },
          options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
              legend: {
                position: 'bottom',
                labels: {
                  color: 'var(--text-primary)',
                  font: {
                    family: "'Inter', sans-serif",
                    size: 12,
                  },
                  padding: 10,
                },
              },
              tooltip: {
                backgroundColor: 'rgba(0, 0, 0, 0.8)',
                titleColor: '#fff',
                bodyColor: '#fff',
                borderColor: 'rgba(255, 255, 255, 0.1)',
                borderWidth: 1,
                padding: 12,
                displayColors: true,
                callbacks: {
                  label: (context) => {
                    const label = context.label || '';
                    const value = context.parsed || 0;
                    const total = context.dataset.data.reduce(
                      (a: number, b: number) => a + b,
                      0
                    ) as number;
                    const percentage = ((value / total) * 100).toFixed(1);
                    return `${label}: ${value} (${percentage}%)`;
                  },
                },
              },
            },
          },
        });
      }
    }

    return () => {
      if (typeChartInstance.current) {
        typeChartInstance.current.destroy();
      }
    };
  }, [assetsByType]);

  useEffect(() => {
    if (critChartRef.current && assetsByCriticality.length > 0) {
      // Destroy existing chart
      if (critChartInstance.current) {
        critChartInstance.current.destroy();
      }

      const ctx = critChartRef.current.getContext('2d');
      if (ctx) {
        const criticalityColors: { [key: string]: string } = {
          high: 'rgba(255, 0, 102, 0.8)',
          medium: 'rgba(255, 170, 0, 0.8)',
          low: 'rgba(0, 255, 255, 0.8)',
        };

        critChartInstance.current = new Chart(ctx, {
          type: 'bar',
          data: {
            labels: assetsByCriticality.map((item) => item.criticality),
            datasets: [
              {
                label: 'Assets',
                data: assetsByCriticality.map((item) => item.count),
                backgroundColor: assetsByCriticality.map(
                  (item) => criticalityColors[item.criticality] || 'rgba(128, 128, 128, 0.8)'
                ),
                borderColor: 'rgba(0, 0, 0, 0.1)',
                borderWidth: 2,
                borderRadius: 8,
              },
            ],
          },
          options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
              legend: {
                display: false,
              },
              tooltip: {
                backgroundColor: 'rgba(0, 0, 0, 0.8)',
                titleColor: '#fff',
                bodyColor: '#fff',
                borderColor: 'rgba(255, 255, 255, 0.1)',
                borderWidth: 1,
                padding: 12,
              },
            },
            scales: {
              y: {
                beginAtZero: true,
                grid: {
                  color: 'rgba(255, 255, 255, 0.05)',
                },
                ticks: {
                  color: 'var(--text-secondary)',
                  font: {
                    family: "'Inter', sans-serif",
                  },
                },
              },
              x: {
                grid: {
                  display: false,
                },
                ticks: {
                  color: 'var(--text-secondary)',
                  font: {
                    family: "'Inter', sans-serif",
                  },
                },
              },
            },
          },
        });
      }
    }

    return () => {
      if (critChartInstance.current) {
        critChartInstance.current.destroy();
      }
    };
  }, [assetsByCriticality]);

  return (
    <div className="chart-grid">
      <div className="chart-card">
        <h3>📊 Assets by Type</h3>
        <div className="chart-container-inner">
          <canvas ref={typeChartRef}></canvas>
        </div>
      </div>
      <div className="chart-card">
        <h3>⚡ Assets by Criticality</h3>
        <div className="chart-container-inner">
          <canvas ref={critChartRef}></canvas>
        </div>
      </div>
    </div>
  );
};
