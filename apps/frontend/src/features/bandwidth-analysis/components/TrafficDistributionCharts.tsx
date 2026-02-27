import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import type { ProtocolShare, AppShare } from '../bandwidth-analysis-types';

Chart.register(...registerables);

interface Props {
  protocolDist: ProtocolShare[];
  applicationDist: AppShare[];
}

function formatBytes(bytes: number): string {
  if (bytes >= 1_073_741_824) return `${(bytes / 1_073_741_824).toFixed(1)} GB`;
  if (bytes >= 1_048_576)     return `${(bytes / 1_048_576).toFixed(1)} MB`;
  return `${(bytes / 1024).toFixed(1)} KB`;
}

const PROTO_COLORS = ['#00ffff', '#ff6600', '#00ff88', '#ffaa00', '#aa00ff', '#ff0066', '#22c55e', '#3b82f6'];
const APP_COLORS  = ['#ff6600', '#00ffff', '#ff0066', '#22c55e', '#ffaa00', '#aa00ff', '#3b82f6', '#00ff88'];

const cardStyle: React.CSSProperties = {
  background: 'rgba(20, 30, 60, 0.6)',
  border: '1px solid rgba(0, 255, 255, 0.2)',
  borderRadius: '12px',
  padding: '20px',
};

const TrafficDistributionCharts: React.FC<Props> = ({ protocolDist, applicationDist }) => {
  const protoRef = useRef<HTMLCanvasElement>(null);
  const appRef = useRef<HTMLCanvasElement>(null);
  const protoInstance = useRef<Chart | null>(null);
  const appInstance = useRef<Chart | null>(null);

  useEffect(() => {
    // ── Protocol doughnut ──
    if (protoRef.current && protocolDist.length > 0) {
      protoInstance.current?.destroy();
      const ctx = protoRef.current.getContext('2d');
      if (ctx) {
        protoInstance.current = new Chart(ctx, {
          type: 'doughnut',
          data: {
            labels: protocolDist.map(p => p.protocol.toUpperCase()),
            datasets: [{
              data: protocolDist.map(p => p.bytes),
              backgroundColor: PROTO_COLORS.slice(0, protocolDist.length),
              borderColor: 'rgba(10, 14, 26, 0.8)',
              borderWidth: 3,
            }],
          },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            cutout: '65%',
            plugins: {
              legend: {
                position: 'bottom',
                labels: { color: '#e8edf4', padding: 14, font: { size: 11 }, usePointStyle: true },
              },
              tooltip: {
                backgroundColor: 'rgba(20, 30, 60, 0.9)',
                titleColor: '#00ffff',
                bodyColor: '#e8edf4',
                borderColor: '#00ffff',
                borderWidth: 1,
                callbacks: {
                  label: (ctx) => ` ${ctx.label}: ${formatBytes(ctx.parsed as number)}`,
                },
              },
            },
          },
        });
      }
    }

    // ── Application doughnut ──
    if (appRef.current && applicationDist.length > 0) {
      appInstance.current?.destroy();
      const ctx = appRef.current.getContext('2d');
      if (ctx) {
        appInstance.current = new Chart(ctx, {
          type: 'doughnut',
          data: {
            labels: applicationDist.map(a => a.application),
            datasets: [{
              data: applicationDist.map(a => a.bytes),
              backgroundColor: APP_COLORS.slice(0, applicationDist.length),
              borderColor: 'rgba(10, 14, 26, 0.8)',
              borderWidth: 3,
            }],
          },
          options: {
            responsive: true,
            maintainAspectRatio: false,
            cutout: '65%',
            plugins: {
              legend: {
                position: 'bottom',
                labels: { color: '#e8edf4', padding: 14, font: { size: 11 }, usePointStyle: true },
              },
              tooltip: {
                backgroundColor: 'rgba(20, 30, 60, 0.9)',
                titleColor: '#ff6600',
                bodyColor: '#e8edf4',
                borderColor: '#ff6600',
                borderWidth: 1,
                callbacks: {
                  label: (ctx) => ` ${ctx.label}: ${formatBytes(ctx.parsed as number)}`,
                },
              },
            },
          },
        });
      }
    }

    return () => {
      protoInstance.current?.destroy();
      appInstance.current?.destroy();
    };
  }, [protocolDist, applicationDist]);

  return (
    <div style={{
      display: 'grid',
      gridTemplateColumns: 'repeat(auto-fit, minmax(380px, 1fr))',
      gap: '20px',
      marginBottom: '20px',
    }}>
      <div style={cardStyle}>
        <h3 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '15px', color: '#e8edf4' }}>
          🎯 Traffic by Protocol
        </h3>
        <div style={{ height: '280px' }}>
          <canvas ref={protoRef} />
        </div>
      </div>

      <div style={cardStyle}>
        <h3 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '15px', color: '#e8edf4' }}>
          🌐 Traffic by Application
        </h3>
        <div style={{ height: '280px' }}>
          <canvas ref={appRef} />
        </div>
      </div>
    </div>
  );
};

export default TrafficDistributionCharts;
