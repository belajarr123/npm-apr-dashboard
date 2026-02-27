import React, { useEffect, useRef } from 'react';
import { EvidenceTypeDistribution } from '../forensics-types';
import { Chart, ChartConfiguration, registerables } from 'chart.js';

Chart.register(...registerables);

interface EvidenceTypeChartProps {
  distribution: EvidenceTypeDistribution[];
}

export const EvidenceTypeChart: React.FC<EvidenceTypeChartProps> = ({ distribution }) => {
  const chartRef = useRef<HTMLCanvasElement>(null);
  const chartInstanceRef = useRef<Chart | null>(null);

  useEffect(() => {
    if (!chartRef.current || distribution.length === 0) return;

    // Destroy existing chart
    if (chartInstanceRef.current) {
      chartInstanceRef.current.destroy();
    }

    const ctx = chartRef.current.getContext('2d');
    if (!ctx) return;

    const config: ChartConfiguration = {
      type: 'doughnut',
      data: {
        labels: distribution.map(d => d.type),
        datasets: [{
          data: distribution.map(d => d.totalSizeGb),
          backgroundColor: [
            'rgba(0, 255, 255, 0.8)',
            'rgba(170, 0, 255, 0.8)',
            'rgba(255, 0, 102, 0.8)',
            'rgba(255, 170, 0, 0.8)',
            'rgba(0, 255, 136, 0.8)',
          ],
          borderColor: [
            'rgba(0, 255, 255, 1)',
            'rgba(170, 0, 255, 1)',
            'rgba(255, 0, 102, 1)',
            'rgba(255, 170, 0, 1)',
            'rgba(0, 255, 136, 1)',
          ],
          borderWidth: 2,
        }],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: {
            position: 'bottom',
            labels: {
              color: '#e8edf4',
              font: {
                family: "'Rajdhani', sans-serif",
                size: 12,
              },
              padding: 15,
            },
          },
          tooltip: {
            backgroundColor: 'rgba(10, 20, 40, 0.95)',
            titleColor: '#00ffff',
            bodyColor: '#e8edf4',
            borderColor: 'rgba(0, 255, 255, 0.3)',
            borderWidth: 1,
            padding: 12,
            displayColors: true,
            callbacks: {
              label: function(context) {
                const label = context.label || '';
                const value = context.parsed || 0;
                const percentage = distribution[context.dataIndex].percentage.toFixed(1);
                return `${label}: ${value.toFixed(2)} GB (${percentage}%)`;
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
  }, [distribution]);

  return (
    <div className="chart-card">
      <h3>📊 Evidence Types Distribution</h3>
      <div className="chart-container-inner" style={{ height: '300px' }}>
        <canvas ref={chartRef}></canvas>
      </div>
    </div>
  );
};
