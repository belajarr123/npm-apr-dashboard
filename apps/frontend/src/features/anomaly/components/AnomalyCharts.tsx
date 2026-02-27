import React, { useEffect, useRef } from 'react';
import Chart from 'chart.js/auto';
import type { AnomalyTimeline, AnomalyTypeCount } from '../types';

interface AnomalyChartsProps {
  timeline: AnomalyTimeline[];
  typeDistribution: AnomalyTypeCount[];
}

export const AnomalyCharts: React.FC<AnomalyChartsProps> = ({ timeline, typeDistribution }) => {
  const timelineRef = useRef<HTMLCanvasElement>(null);
  const typeRef = useRef<HTMLCanvasElement>(null);
  const timelineChart = useRef<Chart | null>(null);
  const typeChart = useRef<Chart | null>(null);

  useEffect(() => {
    if (timelineRef.current && timeline.length > 0) {
      const ctx = timelineRef.current.getContext('2d');
      if (ctx) {
        if (timelineChart.current) timelineChart.current.destroy();

        const labels = timeline.map((t) => {
          const date = new Date(t.timestamp);
          return date.toLocaleTimeString('en-US', { hour: '2-digit', minute: '2-digit', hour12: false });
        });

        timelineChart.current = new Chart(ctx, {
          type: 'line',
          data: {
            labels,
            datasets: [
              {
                label: 'Critical',
                data: timeline.map((t) => t.critical),
                borderColor: 'rgba(255, 0, 102, 1)',
                backgroundColor: 'rgba(255, 0, 102, 0.1)',
                borderWidth: 2,
                fill: true,
                tension: 0.4,
              },
              {
                label: 'High',
                data: timeline.map((t) => t.high),
                borderColor: 'rgba(255, 102, 0, 1)',
                backgroundColor: 'rgba(255, 102, 0, 0.1)',
                borderWidth: 2,
                fill: true,
                tension: 0.4,
              },
              {
                label: 'Medium',
                data: timeline.map((t) => t.medium),
                borderColor: 'rgba(255, 170, 0, 1)',
                backgroundColor: 'rgba(255, 170, 0, 0.1)',
                borderWidth: 2,
                fill: true,
                tension: 0.4,
              },
              {
                label: 'Low',
                data: timeline.map((t) => t.low),
                borderColor: 'rgba(0, 255, 136, 1)',
                backgroundColor: 'rgba(0, 255, 136, 0.1)',
                borderWidth: 2,
                fill: true,
                tension: 0.4,
              },
            ],
          },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            interaction: { mode: 'index', intersect: false },
            plugins: {
              legend: { position: 'top', labels: { color: '#8891a3', padding: 15, font: { size: 12 } } },
              tooltip: {
                backgroundColor: 'rgba(10, 14, 39, 0.95)',
                titleColor: '#ff6600',
                bodyColor: '#fff',
                borderColor: 'rgba(255, 102, 0, 0.3)',
                borderWidth: 1,
                padding: 12,
              },
            },
            scales: {
              x: { grid: { color: 'rgba(136, 145, 163, 0.1)' }, ticks: { color: '#8891a3', maxRotation: 45, minRotation: 45 } },
              y: { grid: { color: 'rgba(136, 145, 163, 0.1)' }, ticks: { color: '#8891a3' } },
            },
          },
        });
      }
    }

    if (typeRef.current && typeDistribution.length > 0) {
      const ctx = typeRef.current.getContext('2d');
      if (ctx) {
        if (typeChart.current) typeChart.current.destroy();

        const typeLabels: Record<string, string> = {
          traffic: 'Traffic Anomalies',
          behavior: 'Behavioral Anomalies',
          protocol: 'Protocol Anomalies',
          temporal: 'Temporal Anomalies',
          volume: 'Volume Anomalies',
        };

        const colors = [
          'rgba(255, 0, 102, 0.8)',
          'rgba(255, 102, 0, 0.8)',
          'rgba(255, 170, 0, 0.8)',
          'rgba(0, 255, 136, 0.8)',
          'rgba(0, 255, 255, 0.8)',
        ];

        typeChart.current = new Chart(ctx, {
          type: 'doughnut',
          data: {
            labels: typeDistribution.map((t) => typeLabels[t.type] || t.type),
            datasets: [{
              data: typeDistribution.map((t) => t.count),
              backgroundColor: colors,
              borderColor: 'rgba(10, 14, 39, 1)',
              borderWidth: 2,
            }],
          },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
              legend: { position: 'bottom', labels: { color: '#8891a3', padding: 15, font: { size: 12 } } },
              tooltip: {
                backgroundColor: 'rgba(10, 14, 39, 0.95)',
                titleColor: '#ff6600',
                bodyColor: '#fff',
                borderColor: 'rgba(255, 102, 0, 0.3)',
                borderWidth: 1,
                padding: 12,
                callbacks: {
                  label: function (context) {
                    const label = context.label || '';
                    const value = context.parsed || 0;
                    const percentage = typeDistribution[context.dataIndex].percentage.toFixed(1);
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
      if (timelineChart.current) timelineChart.current.destroy();
      if (typeChart.current) typeChart.current.destroy();
    };
  }, [timeline, typeDistribution]);

  return (
    <div className="chart-grid">
      <div className="chart-card">
        <h3>📊 Anomaly Detection Timeline</h3>
        <div style={{ height: '300px' }}><canvas ref={timelineRef}></canvas></div>
      </div>
      <div className="chart-card">
        <h3>🎯 Anomalies by Type</h3>
        <div className="chart-container-inner" style={{ height: '300px' }}><canvas ref={typeRef}></canvas></div>
      </div>
    </div>
  );
};
