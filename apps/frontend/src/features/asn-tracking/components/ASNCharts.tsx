import React, { useEffect, useRef } from 'react';
import Chart from 'chart.js/auto';
import type { ASNTraffic, ASNDistribution } from '../types';

interface ASNChartsProps {
  trafficByASN: ASNTraffic[];
  asnDistribution: ASNDistribution[];
}

export const ASNCharts: React.FC<ASNChartsProps> = ({ trafficByASN, asnDistribution }) => {
  const trafficChartRef = useRef<HTMLCanvasElement>(null);
  const distChartRef = useRef<HTMLCanvasElement>(null);
  const trafficChartInstance = useRef<Chart | null>(null);
  const distChartInstance = useRef<Chart | null>(null);

  useEffect(() => {
    if (trafficChartRef.current && trafficByASN.length > 0) {
      if (trafficChartInstance.current) trafficChartInstance.current.destroy();

      const asnGroups = trafficByASN.reduce((acc, item) => {
        if (!acc[item.asn]) acc[item.asn] = [];
        acc[item.asn].push(item);
        return acc;
      }, {} as Record<string, typeof trafficByASN>);

      // Collect all unique timestamps as formatted string labels
      const allTimestamps = Array.from(
        new Set(trafficByASN.map(d => new Date(d.timestamp).getTime()))
      ).sort((a, b) => a - b);

      const labels = allTimestamps.map(ts =>
        new Date(ts).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit', hour12: false })
      );

      const colors = ['#00ffff', '#00ff88', '#aa00ff', '#ff00aa', '#ffaa00'];
      const datasets = Object.entries(asnGroups).slice(0, 5).map(([asn, data], i) => {
        // Map traffic values to align with allTimestamps labels
        const tsMap = new Map(data.map(d => [new Date(d.timestamp).getTime(), d.traffic]));
        return {
          label: data[0].organization || asn,
          data: allTimestamps.map(ts => tsMap.get(ts) ?? null),
          borderColor: colors[i % colors.length],
          backgroundColor: (colors[i % colors.length]) + '22',
          borderWidth: 2,
          fill: false,
          tension: 0.4,
          pointRadius: 3,
          spanGaps: true,
        };
      });

      const ctx = trafficChartRef.current.getContext('2d');
      if (ctx) {
        trafficChartInstance.current = new Chart(ctx, {
          type: 'line',
          data: { labels, datasets },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            interaction: { mode: 'index', intersect: false },
            scales: {
              x: {
                type: 'category',
                ticks: { color: '#8891a3', maxRotation: 45, maxTicksLimit: 8 },
                grid: { color: 'rgba(255,255,255,0.05)' },
              },
              y: {
                ticks: {
                  color: '#8891a3',
                  callback: (v) => {
                    const n = Number(v);
                    if (n >= 1_000_000_000) return `${(n / 1_000_000_000).toFixed(1)}G`;
                    if (n >= 1_000_000) return `${(n / 1_000_000).toFixed(1)}M`;
                    if (n >= 1_000) return `${(n / 1_000).toFixed(1)}K`;
                    return n;
                  },
                },
                grid: { color: 'rgba(255,255,255,0.05)' },
              },
            },
            plugins: {
              legend: { labels: { color: 'var(--text-primary)' } },
              tooltip: {
                backgroundColor: 'rgba(10,14,39,0.95)',
                titleColor: '#00ffff',
                bodyColor: '#fff',
                borderColor: 'rgba(0,255,255,0.3)',
                borderWidth: 1,
              },
            },
          },
        });
      }
    }
    return () => { if (trafficChartInstance.current) trafficChartInstance.current.destroy(); };
  }, [trafficByASN]);

  useEffect(() => {
    if (distChartRef.current && asnDistribution.length > 0) {
      if (distChartInstance.current) distChartInstance.current.destroy();

      const ctx = distChartRef.current.getContext('2d');
      if (ctx) {
        distChartInstance.current = new Chart(ctx, {
          type: 'doughnut',
          data: {
            labels: asnDistribution.map(d => d.category),
            datasets: [{
              data: asnDistribution.map(d => d.count),
              backgroundColor: ['#00ffff', '#00ff88', '#aa00ff', '#ff00aa', '#ffaa00', '#ff6600'],
              borderColor: 'rgba(10,14,39,1)',
              borderWidth: 2,
            }],
          },
          options: {
            responsive: true,
            maintainAspectRatio: true,
            plugins: {
              legend: {
                position: 'bottom',
                labels: { color: 'var(--text-primary)' },
              },
              tooltip: {
                backgroundColor: 'rgba(10,14,39,0.95)',
                titleColor: '#00ffff',
                bodyColor: '#fff',
                borderColor: 'rgba(0,255,255,0.3)',
                borderWidth: 1,
              },
            },
          },
        });
      }
    }
    return () => { if (distChartInstance.current) distChartInstance.current.destroy(); };
  }, [asnDistribution]);

  return (
    <div className="chart-grid">
      <div className="chart-card">
        <h3>📊 Traffic by ASN</h3>
        <div style={{ height: '300px' }}><canvas ref={trafficChartRef}></canvas></div>
      </div>
      <div className="chart-card">
        <h3>🌐 ASN Distribution by Country</h3>
        <div className="chart-container-inner"><canvas ref={distChartRef}></canvas></div>
      </div>
    </div>
  );
};