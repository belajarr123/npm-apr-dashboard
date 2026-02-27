import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import { ProtocolBreakdown } from '../top-talker-types';

Chart.register(...registerables);

interface ProtocolBreakdownChartProps {
  protocols: ProtocolBreakdown[];
}

export const ProtocolBreakdownChart: React.FC<ProtocolBreakdownChartProps> = ({ protocols }) => {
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
      type: 'doughnut',
      data: {
        labels: protocols.map(p => p.protocol),
        datasets: [
          {
            data: protocols.map(p => p.bytes),
            backgroundColor: [
              'rgba(0, 255, 255, 0.6)',
              'rgba(170, 0, 255, 0.6)',
              'rgba(255, 170, 0, 0.6)',
              'rgba(0, 255, 136, 0.6)',
              'rgba(255, 0, 102, 0.6)',
            ],
            borderColor: ['#00ffff', '#aa00ff', '#ffaa00', '#00ff88', '#ff0066'],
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
                const protocol = protocols[context.dataIndex];
                return `${protocol.protocol}: ${protocol.trafficPercent}%`;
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
  }, [protocols]);

  return (
    <div className="chart-card">
      <h3>📊 Protocol Breakdown</h3>
      <div className="chart-container-inner">
        <canvas ref={chartRef}></canvas>
      </div>
    </div>
  );
};
