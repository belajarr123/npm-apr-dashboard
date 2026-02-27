// components/GeoCharts.tsx

import React, { useEffect, useRef } from 'react';
import Chart from 'chart.js/auto';
import type { RegionDistribution, GeoTimelinePoint, ConnectionType } from '../types';

interface GeoChartsProps {
  regionDist: RegionDistribution[];
  timeline: GeoTimelinePoint[];
  connectionTypes: ConnectionType[];
}

export const GeoCharts: React.FC<GeoChartsProps> = ({
  regionDist,
  timeline,
  connectionTypes,
}) => {
  const regionChartRef = useRef<HTMLCanvasElement>(null);
  const timelineChartRef = useRef<HTMLCanvasElement>(null);
  const protocolChartRef = useRef<HTMLCanvasElement>(null);
  const regionChartInstance = useRef<Chart | null>(null);
  const timelineChartInstance = useRef<Chart | null>(null);
  const protocolChartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    // Region Distribution Pie Chart
    if (regionChartRef.current && regionDist.length > 0) {
      const ctx = regionChartRef.current.getContext('2d');
      if (ctx) {
        if (regionChartInstance.current) {
          regionChartInstance.current.destroy();
        }

        const colors = [
          'rgba(0, 255, 255, 0.8)',
          'rgba(255, 0, 170, 0.8)',
          'rgba(0, 255, 136, 0.8)',
          'rgba(255, 170, 0, 0.8)',
          'rgba(136, 0, 255, 0.8)',
          'rgba(255, 68, 68, 0.8)',
        ];

        regionChartInstance.current = new Chart(ctx, {
          type: 'doughnut',
          data: {
            labels: regionDist.map((r) => r.region),
            datasets: [
              {
                data: regionDist.map((r) => r.connections),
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
                    const total = context.dataset.data.reduce((a: number, b: number) => a + b, 0);
                    const percentage = ((value / total) * 100).toFixed(1);
                    return `${label}: ${value.toLocaleString()} (${percentage}%)`;
                  },
                },
              },
            },
          },
        });
      }
    }

    // Timeline Line Chart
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
                label: 'Connections',
                data: timeline.map((t) => t.connections),
                borderColor: 'rgba(0, 255, 255, 1)',
                backgroundColor: 'rgba(0, 255, 255, 0.1)',
                borderWidth: 2,
                fill: true,
                tension: 0.4,
                pointRadius: 3,
                pointBackgroundColor: 'rgba(0, 255, 255, 1)',
              },
              {
                label: 'Unique IPs',
                data: timeline.map((t) => t.uniqueIps),
                borderColor: 'rgba(255, 0, 170, 1)',
                backgroundColor: 'rgba(255, 0, 170, 0.1)',
                borderWidth: 2,
                fill: true,
                tension: 0.4,
                pointRadius: 3,
                pointBackgroundColor: 'rgba(255, 0, 170, 1)',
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
            },
          },
        });
      }
    }

    // Protocol Distribution Bar Chart
    if (protocolChartRef.current && connectionTypes.length > 0) {
      const ctx = protocolChartRef.current.getContext('2d');
      if (ctx) {
        if (protocolChartInstance.current) {
          protocolChartInstance.current.destroy();
        }

        const topProtocols = connectionTypes.slice(0, 10);

        protocolChartInstance.current = new Chart(ctx, {
          type: 'bar',
          data: {
            labels: topProtocols.map((p) => p.protocol.toUpperCase()),
            datasets: [
              {
                label: 'Connections',
                data: topProtocols.map((p) => p.count),
                backgroundColor: 'rgba(0, 255, 136, 0.6)',
                borderColor: 'rgba(0, 255, 136, 1)',
                borderWidth: 1,
              },
            ],
          },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
              legend: {
                display: false,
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
                    const value = context.parsed.y || 0;
                    const total = topProtocols.reduce((a, b) => a + b.count, 0);
                    const percentage = ((value / total) * 100).toFixed(1);
                    return `Connections: ${value.toLocaleString()} (${percentage}%)`;
                  },
                },
              },
            },
            scales: {
              x: {
                grid: {
                  display: false,
                },
                ticks: {
                  color: '#8891a3',
                },
              },
              y: {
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
            },
          },
        });
      }
    }

    return () => {
      if (regionChartInstance.current) {
        regionChartInstance.current.destroy();
      }
      if (timelineChartInstance.current) {
        timelineChartInstance.current.destroy();
      }
      if (protocolChartInstance.current) {
        protocolChartInstance.current.destroy();
      }
    };
  }, [regionDist, timeline, connectionTypes]);

  return (
    <div className="chart-grid">
      <div className="chart-card">
        <h3>📊 Traffic by Region</h3>
        <div className="chart-container-inner" style={{ height: '300px' }}>
          <canvas ref={regionChartRef}></canvas>
        </div>
      </div>

      <div className="chart-card">
        <h3>🌐 Connection Timeline</h3>
        <div style={{ height: '300px' }}>
          <canvas ref={timelineChartRef}></canvas>
        </div>
      </div>

      <div className="chart-card" style={{ gridColumn: 'span 2' }}>
        <h3>🔌 Protocol Distribution</h3>
        <div style={{ height: '300px' }}>
          <canvas ref={protocolChartRef}></canvas>
        </div>
      </div>
    </div>
  );
};
