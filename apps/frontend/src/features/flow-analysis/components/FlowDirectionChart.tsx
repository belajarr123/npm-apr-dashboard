import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import { FlowDirection } from '../flow-types';

Chart.register(...registerables);

interface FlowDirectionChartProps {
  directions: FlowDirection[];
}

export const FlowDirectionChart: React.FC<FlowDirectionChartProps> = ({ directions = [] }) => {
  const chartRef = useRef<HTMLCanvasElement>(null);
  const chartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    // Proteksi: Jangan jalankan jika elemen canvas belum ada atau data kosong
    if (!chartRef.current || !directions || directions.length === 0) return;

    const ctx = chartRef.current.getContext('2d');
    if (!ctx) return;

    // Bersihkan instance lama jika ada (mencegah memory leak & tumpang tindih)
    if (chartInstance.current) {
      chartInstance.current.destroy();
    }

    chartInstance.current = new Chart(ctx, {
      type: 'pie',
      data: {
        labels: directions.map(d => d.direction),
        datasets: [
          {
            data: directions.map(d => d.flowCount),
            backgroundColor: [
              'rgba(0, 255, 255, 0.6)',
              'rgba(170, 0, 255, 0.6)',
              'rgba(0, 255, 136, 0.6)',
            ],
            borderColor: [
              '#00ffff',
              '#aa00ff',
              '#00ff88',
            ],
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
              color: '#8891a3',
              font: { family: "'Rajdhani', sans-serif" } 
            },
          },
          tooltip: {
            callbacks: {
              label: (context) => {
                const label = context.label || '';
                const value = context.parsed;
                // Proteksi akses array indeks
                const percent = directions[context.dataIndex]?.percent || 0;
                return `${label}: ${value.toLocaleString()} (${percent}%)`;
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
  }, [directions]);

  return (
    <div className="table-card">
      <h3>🌐 Flow Direction Distribution</h3>
      <div className="chart-container-inner" style={{ height: '250px', position: 'relative' }}>
        {!directions || directions.length === 0 ? (
          <div className="no-data-msg" style={{ 
            display: 'flex', justifyContent: 'center', alignItems: 'center', height: '100%', color: '#8891a3' 
          }}>
            No direction data available
          </div>
        ) : (
          <canvas ref={chartRef}></canvas>
        )}
      </div>
    </div>
  );
};