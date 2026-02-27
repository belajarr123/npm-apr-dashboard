import React, { useEffect, useRef } from 'react';
import { AnalysisProgress } from '../forensics-types';
import { Chart, ChartConfiguration, registerables } from 'chart.js';

Chart.register(...registerables);

interface AnalysisProgressChartProps {
  progress: AnalysisProgress[];
}

export const AnalysisProgressChart: React.FC<AnalysisProgressChartProps> = ({ progress }) => {
  const chartRef = useRef<HTMLCanvasElement>(null);
  const chartInstanceRef = useRef<Chart | null>(null);

  useEffect(() => {
    if (!chartRef.current || progress.length === 0) return;

    // Destroy existing chart
    if (chartInstanceRef.current) {
      chartInstanceRef.current.destroy();
    }

    const ctx = chartRef.current.getContext('2d');
    if (!ctx) return;

    const config: ChartConfiguration = {
      type: 'bar',
      data: {
        labels: progress.map(p => p.stage),
        datasets: [{
          label: 'Progress (%)',
          data: progress.map(p => p.progress),
          backgroundColor: progress.map(p => {
            if (p.status === 'complete') return 'rgba(0, 255, 136, 0.6)';
            if (p.status === 'in_progress') return 'rgba(0, 255, 255, 0.6)';
            return 'rgba(136, 145, 163, 0.3)';
          }),
          borderColor: progress.map(p => {
            if (p.status === 'complete') return 'rgba(0, 255, 136, 1)';
            if (p.status === 'in_progress') return 'rgba(0, 255, 255, 1)';
            return 'rgba(136, 145, 163, 0.5)';
          }),
          borderWidth: 2,
        }],
      },
      options: {
        indexAxis: 'y',
        responsive: true,
        maintainAspectRatio: false,
        scales: {
          x: {
            beginAtZero: true,
            max: 100,
            grid: {
              color: 'rgba(136, 145, 163, 0.1)',
            },
            ticks: {
              color: '#8891a3',
              font: {
                family: "'JetBrains Mono', monospace",
              },
              callback: function(value) {
                return value + '%';
              }
            },
          },
          y: {
            grid: {
              display: false,
            },
            ticks: {
              color: '#e8edf4',
              font: {
                family: "'Rajdhani', sans-serif",
                size: 12,
              },
            },
          },
        },
        plugins: {
          legend: {
            display: false,
          },
          tooltip: {
            backgroundColor: 'rgba(10, 20, 40, 0.95)',
            titleColor: '#00ffff',
            bodyColor: '#e8edf4',
            borderColor: 'rgba(0, 255, 255, 0.3)',
            borderWidth: 1,
            padding: 12,
            callbacks: {
              label: function(context) {
                const status = progress[context.dataIndex].status;
                const statusText = status === 'complete' ? 'Complete' : 
                                 status === 'in_progress' ? 'In Progress' : 'Pending';
                return `Progress: ${context.parsed.x}% (${statusText})`;
              }
            }
          },
        },
      },
    };

    chartInstanceRef.current = new Chart(ctx, config);

    return () => {
      if (chartInstanceRef.current) {
        chartInstanceRef.current.destroy();
      }
    };
  }, [progress]);

  return (
    <div className="chart-card">
      <h3>📈 Analysis Progress</h3>
      <div className="chart-container-inner" style={{ height: '300px' }}>
        <canvas ref={chartRef}></canvas>
      </div>
    </div>
  );
};
