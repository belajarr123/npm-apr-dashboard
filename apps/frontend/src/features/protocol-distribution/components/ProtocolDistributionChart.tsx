import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import { ProtocolDistribution } from '../protocol-distribution-types';

Chart.register(...registerables);

interface ProtocolDistributionChartProps {
  distribution: ProtocolDistribution[];
}

export const ProtocolDistributionChart: React.FC<ProtocolDistributionChartProps> = ({ distribution }) => {
  const chartRef = useRef<HTMLCanvasElement>(null);
  const chartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    if (!chartRef.current) return;
    const ctx = chartRef.current.getContext('2d');
    if (!ctx) return;

    if (chartInstance.current) chartInstance.current.destroy();

    chartInstance.current = new Chart(ctx, {
      type: 'doughnut',
      data: {
        labels: distribution.map(d => d.protocol),
        datasets: [{
          data: distribution.map(d => d.bytes),
          backgroundColor: [
            'rgba(0, 255, 255, 0.7)',
            'rgba(170, 0, 255, 0.7)',
            'rgba(255, 170, 0, 0.7)',
            'rgba(0, 255, 136, 0.7)',
            'rgba(255, 0, 102, 0.7)',
          ],
          borderColor: ['#00ffff', '#aa00ff', '#ffaa00', '#00ff88', '#ff0066'],
          borderWidth: 2,
        }],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: { position: 'right', labels: { color: '#8891a3' } },
          tooltip: {
            callbacks: {
              label: (context) => {
                const proto = distribution[context.dataIndex];
                return `${proto.protocol}: ${proto.trafficPercent}%`;
              },
            },
          },
        },
      },
    });

    return () => {
      if (chartInstance.current) chartInstance.current.destroy();
    };
  }, [distribution]);

  return (
    <div className="chart-card">
      <h3>📊 Overall Protocol Distribution</h3>
      <div className="chart-container-inner" style={{ height: '400px' }}>
        <canvas ref={chartRef}></canvas>
      </div>
    </div>
  );
};
