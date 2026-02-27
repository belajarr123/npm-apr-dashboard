import React, { useEffect, useRef } from 'react';
import { Chart, ChartConfiguration } from 'chart.js/auto';
import { IncidentTimeline } from '../active-incidents-types';

interface IncidentTimelineChartProps {
  data: IncidentTimeline[];
}

export const IncidentTimelineChart: React.FC<IncidentTimelineChartProps> = ({ data }) => {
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

    const labels = data.map(item => {
      const date = new Date(item.timestamp);
      return date.toLocaleTimeString('en-US', { hour: '2-digit', minute: '2-digit' });
    });

    const config: ChartConfiguration = {
      type: 'line',
      data: {
        labels,
        datasets: [
          {
            label: 'Critical',
            data: data.map(item => item.criticalCount),
            borderColor: '#ff0066',
            backgroundColor: 'rgba(255, 0, 102, 0.1)',
            tension: 0.4,
            fill: true,
          },
          {
            label: 'High',
            data: data.map(item => item.highCount),
            borderColor: '#ffaa00',
            backgroundColor: 'rgba(255, 170, 0, 0.1)',
            tension: 0.4,
            fill: true,
          },
          {
            label: 'Medium',
            data: data.map(item => item.mediumCount),
            borderColor: '#00ffff',
            backgroundColor: 'rgba(0, 255, 255, 0.1)',
            tension: 0.4,
            fill: true,
          },
        ],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: {
            labels: {
              color: '#e8edf4',
              font: {
                family: 'JetBrains Mono',
              },
            },
          },
          tooltip: {
            backgroundColor: 'rgba(20, 30, 60, 0.95)',
            titleColor: '#00ffff',
            bodyColor: '#e8edf4',
            borderColor: '#00ffff',
            borderWidth: 1,
          },
        },
        scales: {
          y: {
            beginAtZero: true,
            ticks: {
              color: '#8891a3',
              font: {
                family: 'JetBrains Mono',
              },
            },
            grid: {
              color: 'rgba(0, 255, 255, 0.1)',
            },
          },
          x: {
            ticks: {
              color: '#8891a3',
              font: {
                family: 'JetBrains Mono',
              },
            },
            grid: {
              color: 'rgba(0, 255, 255, 0.1)',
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
      <h3>📊 Incident Timeline (Last 24 Hours)</h3>
      <div style={{ height: '350px' }}>
        <canvas ref={chartRef}></canvas>
      </div>
    </div>
  );
};
