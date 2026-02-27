// components/DPICharts.tsx

import React, { useEffect, useRef } from 'react';
import Chart from 'chart.js/auto';
import type { DPITimelinePoint, ProtocolAnalysis } from '../types';

interface DPIChartsProps {
  timeline: DPITimelinePoint[];
  protocols: ProtocolAnalysis[];
}

export const DPICharts: React.FC<DPIChartsProps> = ({ timeline, protocols }) => {
  const timelineChartRef = useRef<HTMLCanvasElement>(null);
  const protocolChartRef = useRef<HTMLCanvasElement>(null);
  const timelineChartInstance = useRef<Chart | null>(null);
  const protocolChartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    // Timeline Chart
    if (timelineChartRef.current && timeline.length > 0) {
      const ctx = timelineChartRef.current.getContext('2d');
      if (ctx) {
        if (timelineChartInstance.current) {
          timelineChartInstance.current.destroy();
        }

        const labels = timeline.map((t) => {
          const date = new Date(t.timestamp);
          return date.toLocaleTimeString('en-US', {
            hour: '2-digit',
            minute: '2-digit',
            hour12: false,
          });
        });

        timelineChartInstance.current = new Chart(ctx, {
          type: 'line',
          data: {
            labels,
            datasets: [
              {
                label: 'Packets',
                data: timeline.map((t) => t.packetCount),
                borderColor: 'rgba(0, 255, 255, 1)',
                backgroundColor: 'rgba(0, 255, 255, 0.1)',
                borderWidth: 2,
                fill: true,
                tension: 0.4,
                pointRadius: 3,
                pointBackgroundColor: 'rgba(0, 255, 255, 1)',
                yAxisID: 'y',
              },
              {
                label: 'Suspicious',
                data: timeline.map((t) => t.suspicious),
                borderColor: 'rgba(255, 170, 0, 1)',
                backgroundColor: 'rgba(255, 170, 0, 0.1)',
                borderWidth: 2,
                fill: true,
                tension: 0.4,
                pointRadius: 3,
                pointBackgroundColor: 'rgba(255, 170, 0, 1)',
                yAxisID: 'y1',
              },
            ],
          },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            interaction: {
              mode: 'index',
              intersect: false,
            },
            plugins: {
              legend: {
                position: 'top',
                labels: {
                  color: '#8891a3',
                  padding: 15,
                  font: {
                    size: 12,
                  },
                },
              },
              tooltip: {
                backgroundColor: 'rgba(10, 14, 39, 0.95)',
                titleColor: '#00ffff',
                bodyColor: '#fff',
                borderColor: 'rgba(0, 255, 255, 0.3)',
                borderWidth: 1,
                padding: 12,
              },
            },
            scales: {
              x: {
                grid: {
                  color: 'rgba(136, 145, 163, 0.1)',
                },
                ticks: {
                  color: '#8891a3',
                  maxRotation: 45,
                  minRotation: 45,
                },
              },
              y: {
                type: 'linear',
                display: true,
                position: 'left',
                grid: {
                  color: 'rgba(136, 145, 163, 0.1)',
                },
                ticks: {
                  color: '#8891a3',
                  callback: function (value) {
                    if (typeof value === 'number') {
                      if (value >= 1000000) return `${(value / 1000000).toFixed(1)}M`;
                      if (value >= 1000) return `${(value / 1000).toFixed(1)}K`;
                      return value.toString();
                    }
                    return value;
                  },
                },
              },
              y1: {
                type: 'linear',
                display: true,
                position: 'right',
                grid: {
                  drawOnChartArea: false,
                },
                ticks: {
                  color: '#8891a3',
                },
              },
            },
          },
        });
      }
    }

    // Protocol Distribution Doughnut Chart
    if (protocolChartRef.current && protocols.length > 0) {
      const ctx = protocolChartRef.current.getContext('2d');
      if (ctx) {
        if (protocolChartInstance.current) {
          protocolChartInstance.current.destroy();
        }

        const topProtocols = protocols.slice(0, 8);
        const colors = [
          'rgba(0, 255, 255, 0.8)',
          'rgba(255, 0, 170, 0.8)',
          'rgba(0, 255, 136, 0.8)',
          'rgba(255, 170, 0, 0.8)',
          'rgba(136, 0, 255, 0.8)',
          'rgba(255, 68, 68, 0.8)',
          'rgba(68, 255, 255, 0.8)',
          'rgba(255, 255, 68, 0.8)',
        ];

        protocolChartInstance.current = new Chart(ctx, {
          type: 'doughnut',
          data: {
            labels: topProtocols.map((p) => p.protocol),
            datasets: [
              {
                data: topProtocols.map((p) => p.packetCount),
                backgroundColor: colors,
                borderColor: 'rgba(10, 14, 39, 1)',
                borderWidth: 2,
              },
            ],
          },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
              legend: {
                position: 'bottom',
                labels: {
                  color: '#8891a3',
                  padding: 15,
                  font: {
                    size: 12,
                  },
                },
              },
              tooltip: {
                backgroundColor: 'rgba(10, 14, 39, 0.95)',
                titleColor: '#00ffff',
                bodyColor: '#fff',
                borderColor: 'rgba(0, 255, 255, 0.3)',
                borderWidth: 1,
                padding: 12,
                callbacks: {
                  label: function (context) {
                    const label = context.label || '';
                    const value = context.parsed || 0;
                    const percentage = topProtocols[context.dataIndex].trafficPercent.toFixed(1);
                    return `${label}: ${value.toLocaleString()} (${percentage}%)`;
                  },
                },
              },
            },
          },
        });
      }
    }

    return () => {
      if (timelineChartInstance.current) {
        timelineChartInstance.current.destroy();
      }
      if (protocolChartInstance.current) {
        protocolChartInstance.current.destroy();
      }
    };
  }, [timeline, protocols]);

  return (
    <div className="chart-grid">
      <div className="chart-card">
        <h3>📊 Packet Analysis Timeline</h3>
        <div style={{ height: '300px' }}>
          <canvas ref={timelineChartRef}></canvas>
        </div>
      </div>

      <div className="chart-card">
        <h3>🎯 Protocol Distribution</h3>
        <div className="chart-container-inner" style={{ height: '300px' }}>
          <canvas ref={protocolChartRef}></canvas>
        </div>
      </div>
    </div>
  );
};
