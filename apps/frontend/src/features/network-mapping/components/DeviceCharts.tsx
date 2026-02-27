import React, { useEffect, useRef } from 'react';
import Chart from 'chart.js/auto';
import { DeviceTypeDistribution, DeviceSegmentDistribution } from '../types';

interface DeviceChartsProps {
  devicesByType: DeviceTypeDistribution[];
  devicesBySegment: DeviceSegmentDistribution[];
}

export const DeviceCharts: React.FC<DeviceChartsProps> = ({ devicesByType, devicesBySegment }) => {
  const typeChartRef = useRef<HTMLCanvasElement>(null);
  const segmentChartRef = useRef<HTMLCanvasElement>(null);
  const typeChartInstance = useRef<Chart | null>(null);
  const segmentChartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    if (!typeChartRef.current || !devicesByType.length) return;

    // Destroy previous chart if exists
    if (typeChartInstance.current) {
      typeChartInstance.current.destroy();
    }

    const ctx = typeChartRef.current.getContext('2d');
    if (!ctx) return;

    const colors: Record<string, string> = {
      router: '#00ffff',
      switch: '#00ff88',
      firewall: '#ff0066',
      server: '#ffaa00',
      workstation: '#aa00ff',
      iot: '#ff66cc',
      unknown: '#888888',
    };

    typeChartInstance.current = new Chart(ctx, {
      type: 'doughnut',
      data: {
        labels: devicesByType.map(d => d.type.charAt(0).toUpperCase() + d.type.slice(1)),
        datasets: [{
          data: devicesByType.map(d => d.count),
          backgroundColor: devicesByType.map(d => colors[d.type] || '#888888'),
          borderColor: '#0a0e27',
          borderWidth: 2,
        }],
      },
      options: {
        responsive: true,
        maintainAspectRatio: true,
        plugins: {
          legend: {
            position: 'bottom',
            labels: {
              color: '#e0e0e0',
              padding: 15,
              font: {
                size: 12,
              },
            },
          },
          tooltip: {
            backgroundColor: 'rgba(10, 14, 39, 0.9)',
            titleColor: '#00ffff',
            bodyColor: '#e0e0e0',
            borderColor: '#00ffff',
            borderWidth: 1,
            padding: 12,
            displayColors: true,
          },
        },
      },
    });

    return () => {
      if (typeChartInstance.current) {
        typeChartInstance.current.destroy();
      }
    };
  }, [devicesByType]);

  useEffect(() => {
    if (!segmentChartRef.current || !devicesBySegment.length) return;

    // Destroy previous chart if exists
    if (segmentChartInstance.current) {
      segmentChartInstance.current.destroy();
    }

    const ctx = segmentChartRef.current.getContext('2d');
    if (!ctx) return;

    segmentChartInstance.current = new Chart(ctx, {
      type: 'bar',
      data: {
        labels: devicesBySegment.map(d => d.segment),
        datasets: [{
          label: 'Devices',
          data: devicesBySegment.map(d => d.count),
          backgroundColor: 'rgba(0, 255, 136, 0.3)',
          borderColor: '#00ff88',
          borderWidth: 2,
        }],
      },
      options: {
        responsive: true,
        maintainAspectRatio: true,
        scales: {
          y: {
            beginAtZero: true,
            ticks: {
              color: '#e0e0e0',
            },
            grid: {
              color: 'rgba(255, 255, 255, 0.1)',
            },
          },
          x: {
            ticks: {
              color: '#e0e0e0',
              maxRotation: 45,
              minRotation: 45,
            },
            grid: {
              color: 'rgba(255, 255, 255, 0.1)',
            },
          },
        },
        plugins: {
          legend: {
            display: false,
          },
          tooltip: {
            backgroundColor: 'rgba(10, 14, 39, 0.9)',
            titleColor: '#00ffff',
            bodyColor: '#e0e0e0',
            borderColor: '#00ffff',
            borderWidth: 1,
            padding: 12,
          },
        },
      },
    });

    return () => {
      if (segmentChartInstance.current) {
        segmentChartInstance.current.destroy();
      }
    };
  }, [devicesBySegment]);

  return (
    <div className="chart-grid">
      <div className="chart-card">
        <h3>📊 Devices by Type</h3>
        <div className="chart-container-inner">
          <canvas ref={typeChartRef}></canvas>
        </div>
      </div>
      
      <div className="chart-card">
        <h3>🌐 Devices by Segment</h3>
        <div className="chart-container-inner">
          <canvas ref={segmentChartRef}></canvas>
        </div>
      </div>
    </div>
  );
};
