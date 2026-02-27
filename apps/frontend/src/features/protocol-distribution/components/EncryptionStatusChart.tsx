import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import { EncryptionStatus } from '../protocol-distribution-types';

Chart.register(...registerables);

interface EncryptionStatusChartProps {
  status: EncryptionStatus[];
}

export const EncryptionStatusChart: React.FC<EncryptionStatusChartProps> = ({ status }) => {
  const chartRef = useRef<HTMLCanvasElement>(null);
  const chartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    if (!chartRef.current) return;
    const ctx = chartRef.current.getContext('2d');
    if (!ctx) return;

    if (chartInstance.current) chartInstance.current.destroy();

    chartInstance.current = new Chart(ctx, {
      type: 'pie',
      data: {
        labels: status.map(s => s.status),
        datasets: [{
          data: status.map(s => s.trafficVolume),
          backgroundColor: [
            'rgba(0, 255, 136, 0.7)',
            'rgba(255, 170, 0, 0.7)',
            'rgba(136, 145, 163, 0.5)',
          ],
          borderColor: ['#00ff88', '#ffaa00', '#8891a3'],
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
                const item = status[context.dataIndex];
                return `${item.status}: ${item.trafficPercent}%`;
              },
            },
          },
        },
      },
    });

    return () => {
      if (chartInstance.current) chartInstance.current.destroy();
    };
  }, [status]);

  return (
    <div className="chart-card">
      <h3>🔒 Encryption Status</h3>
      <div className="chart-container-inner">
        <canvas ref={chartRef}></canvas>
      </div>
    </div>
  );
};
