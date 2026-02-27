import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import type { CorrelationTimelinePoint } from '../types';

Chart.register(...registerables);

interface CorrelationTimelineChartProps {
  timeline: CorrelationTimelinePoint[];
}

const CorrelationTimelineChart: React.FC<CorrelationTimelineChartProps> = ({ timeline }) => {
  const chartRef = useRef<HTMLCanvasElement>(null);
  const chartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    if (chartRef.current) {
      if (chartInstance.current) {
        chartInstance.current.destroy();
      }

      const ctx = chartRef.current.getContext('2d');
      if (ctx) {
        chartInstance.current = new Chart(ctx, {
          type: 'line',
          data: {
            labels: timeline.map(d => new Date(d.timestamp).toLocaleDateString('id-ID', { month: 'short', day: 'numeric' })),
            datasets: [
              {
                label: 'Critical',
                data: timeline.map(d => d.critical),
                borderColor: '#ef4444',
                backgroundColor: 'rgba(239, 68, 68, 0.1)',
                fill: true,
                tension: 0.4,
                borderWidth: 2,
                pointRadius: 4,
                pointBackgroundColor: '#ef4444'
              },
              {
                label: 'High',
                data: timeline.map(d => d.high),
                borderColor: '#f97316',
                backgroundColor: 'rgba(249, 115, 22, 0.1)',
                fill: true,
                tension: 0.4,
                borderWidth: 2,
                pointRadius: 4,
                pointBackgroundColor: '#f97316'
              },
              {
                label: 'Medium',
                data: timeline.map(d => d.medium),
                borderColor: '#fbbf24',
                backgroundColor: 'rgba(251, 191, 36, 0.1)',
                fill: true,
                tension: 0.4,
                borderWidth: 2,
                pointRadius: 4,
                pointBackgroundColor: '#fbbf24'
              },
              {
                label: 'Low',
                data: timeline.map(d => d.low),
                borderColor: '#22c55e',
                backgroundColor: 'rgba(34, 197, 94, 0.1)',
                fill: true,
                tension: 0.4,
                borderWidth: 2,
                pointRadius: 4,
                pointBackgroundColor: '#22c55e'
              }
            ]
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
                position: 'top',
                labels: {
                  color: '#e8edf4',
                  padding: 15,
                  font: {
                    size: 12
                  },
                  usePointStyle: true
                }
              },
              tooltip: {
                backgroundColor: 'rgba(20, 30, 60, 0.9)',
                titleColor: '#00ffff',
                bodyColor: '#e8edf4',
                borderColor: '#00ffff',
                borderWidth: 1,
                padding: 12,
                displayColors: true
              }
            },
            scales: {
              y: {
                beginAtZero: true,
                stacked: false,
                grid: {
                  color: 'rgba(0, 255, 255, 0.1)'
                },
                ticks: {
                  color: '#8891a3'
                }
              },
              x: {
                grid: {
                  display: false
                },
                ticks: {
                  color: '#8891a3'
                }
              }
            }
          }
        });
      }
    }

    return () => {
      chartInstance.current?.destroy();
    };
  }, [timeline]);

  return (
    <div className="chart-card" style={{
      background: 'rgba(20, 30, 60, 0.6)',
      border: '1px solid rgba(0, 255, 255, 0.2)',
      borderRadius: '12px',
      padding: '20px',
      marginBottom: '30px'
    }}>
      <h3 style={{ fontSize: '1.1rem', fontWeight: '600', marginBottom: '15px', color: '#e8edf4' }}>
        📈 Correlation Events Timeline (Last 7 Days)
      </h3>
      <div style={{ height: '350px' }}>
        <canvas ref={chartRef}></canvas>
      </div>
    </div>
  );
};

export default CorrelationTimelineChart;
