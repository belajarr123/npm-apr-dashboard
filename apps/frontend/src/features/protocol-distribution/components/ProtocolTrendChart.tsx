import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import { ProtocolTrend } from '../protocol-distribution-types';

Chart.register(...registerables);

interface ProtocolTrendChartProps {
  trends: ProtocolTrend[];
}

export const ProtocolTrendChart: React.FC<ProtocolTrendChartProps> = ({ trends }) => {
  const chartRef = useRef<HTMLCanvasElement>(null);
  const chartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    if (!chartRef.current || trends.length === 0) return;
    const ctx = chartRef.current.getContext('2d');
    if (!ctx) return;

    if (chartInstance.current) chartInstance.current.destroy();

    const allProtocols = Array.from(new Set(trends.flatMap(t => Object.keys(t.protocols))));
    const colors = ['#00ffff', '#aa00ff', '#ffaa00', '#00ff88', '#ff0066'];

    const datasets = allProtocols.map((protocol, idx) => ({
      label: protocol,
      data: trends.map(t => t.protocols[protocol] || 0),
      borderColor: colors[idx % colors.length],
      backgroundColor: colors[idx % colors.length] + '20',
      borderWidth: 2,
      fill: false,
      tension: 0.4,
    }));

    chartInstance.current = new Chart(ctx, {
      type: 'line',
      data: {
        labels: trends.map(t => new Date(t.timestamp).toLocaleTimeString()),
        datasets,
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        interaction: { mode: 'index', intersect: false },
        plugins: {
          legend: { display: true, labels: { color: '#8891a3' } },
        },
        scales: {
          x: { ticks: { color: '#8891a3' }, grid: { color: 'rgba(136, 145, 163, 0.1)' } },
          y: {
            beginAtZero: true,
            ticks: { color: '#8891a3' },
            grid: { color: 'rgba(136, 145, 163, 0.1)' },
          },
        },
      },
    });

    return () => {
      if (chartInstance.current) chartInstance.current.destroy();
    };
  }, [trends]);

  return (
    <div className="chart-card">
      <h3>📈 Protocol Traffic Trends (24h)</h3>
      <div className="chart-container-inner" style={{ height: '400px' }}>
        <canvas ref={chartRef}></canvas>
      </div>
    </div>
  );
};
