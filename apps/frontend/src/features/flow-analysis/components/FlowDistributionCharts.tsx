import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import { FlowDistribution } from '../flow-types';

Chart.register(...registerables);

interface FlowDistributionChartsProps {
  sizeDistribution: FlowDistribution[];
  durationDistribution: FlowDistribution[];
}

export const FlowDistributionCharts: React.FC<FlowDistributionChartsProps> = ({
  sizeDistribution = [],
  durationDistribution = [],
}) => {
  const sizeChartRef = useRef<HTMLCanvasElement>(null);
  const durationChartRef = useRef<HTMLCanvasElement>(null);
  const sizeChartInstance = useRef<Chart | null>(null);
  const durationChartInstance = useRef<Chart | null>(null);

  // Chart 1: Size Distribution
  useEffect(() => {
    // Proteksi: Pastikan ref ada dan data tidak null/kosong
    if (!sizeChartRef.current || !sizeDistribution || sizeDistribution.length === 0) return;

    const ctx = sizeChartRef.current.getContext('2d');
    if (!ctx) return;

    if (sizeChartInstance.current) {
      sizeChartInstance.current.destroy();
    }

    sizeChartInstance.current = new Chart(ctx, {
      type: 'doughnut',
      data: {
        labels: sizeDistribution.map(d => d.category),
        datasets: [
          {
            data: sizeDistribution.map(d => d.count),
            backgroundColor: [
              'rgba(0, 255, 255, 0.6)',
              'rgba(170, 0, 255, 0.6)',
              'rgba(255, 170, 0, 0.6)',
              'rgba(0, 255, 136, 0.6)',
            ],
            borderColor: ['#00ffff', '#aa00ff', '#ffaa00', '#00ff88'],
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
            labels: { color: '#8891a3', font: { family: 'Rajdhani' } },
          },
        },
      },
    });

    return () => sizeChartInstance.current?.destroy();
  }, [sizeDistribution]);

  // Chart 2: Duration Distribution
  useEffect(() => {
    // Proteksi: Pastikan ref ada dan data tidak null/kosong
    if (!durationChartRef.current || !durationDistribution || durationDistribution.length === 0) return;

    const ctx = durationChartRef.current.getContext('2d');
    if (!ctx) return;

    if (durationChartInstance.current) {
      durationChartInstance.current.destroy();
    }

    durationChartInstance.current = new Chart(ctx, {
      type: 'doughnut',
      data: {
        labels: durationDistribution.map(d => d.category),
        datasets: [
          {
            data: durationDistribution.map(d => d.count),
            backgroundColor: [
              'rgba(0, 255, 255, 0.6)',
              'rgba(170, 0, 255, 0.6)',
              'rgba(255, 170, 0, 0.6)',
              'rgba(0, 255, 136, 0.6)',
            ],
            borderColor: ['#00ffff', '#aa00ff', '#ffaa00', '#00ff88'],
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
            labels: { color: '#8891a3', font: { family: 'Rajdhani' } },
          },
        },
      },
    });

    return () => durationChartInstance.current?.destroy();
  }, [durationDistribution]);

  return (
    <div className="chart-grid">
      <div className="chart-card">
        <h3>📊 Flow Distribution by Size</h3>
        <div className="chart-container-inner" style={{ height: '250px', position: 'relative' }}>
          {!sizeDistribution || sizeDistribution.length === 0 ? (
            <div className="no-data-placeholder">No size distribution data</div>
          ) : (
            <canvas ref={sizeChartRef}></canvas>
          )}
        </div>
      </div>

      <div className="chart-card">
        <h3>⏱️ Flow Duration Distribution</h3>
        <div className="chart-container-inner" style={{ height: '250px', position: 'relative' }}>
          {!durationDistribution || durationDistribution.length === 0 ? (
            <div className="no-data-placeholder">No duration distribution data</div>
          ) : (
            <canvas ref={durationChartRef}></canvas>
          )}
        </div>
      </div>
    </div>
  );
};