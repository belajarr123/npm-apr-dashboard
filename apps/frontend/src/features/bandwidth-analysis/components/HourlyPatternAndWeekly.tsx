import React, { useEffect, useRef } from 'react';
import { Chart, registerables } from 'chart.js';
import type { HourlyBucket, DailyTotal } from '../bandwidth-analysis-types';

Chart.register(...registerables);

interface Props {
  hourlyPattern: HourlyBucket[];
  weeklyCompare: DailyTotal[];
}

function formatBytes(bytes: number): string {
  if (bytes >= 1_073_741_824) return `${(bytes / 1_073_741_824).toFixed(1)} GB`;
  if (bytes >= 1_048_576)     return `${(bytes / 1_048_576).toFixed(1)} MB`;
  return `${(bytes / 1024).toFixed(1)} KB`;
}

function getTrafficLevel(bytes: number, maxBytes: number): 'low' | 'medium' | 'high' {
  const ratio = maxBytes > 0 ? bytes / maxBytes : 0;
  if (ratio >= 0.7) return 'high';
  if (ratio >= 0.4) return 'medium';
  return 'low';
}

const LEVEL_GRADIENT: Record<string, string> = {
  low:    'linear-gradient(180deg, #00ffff, #00ff88)',
  medium: 'linear-gradient(180deg, #ffaa00, #00ffff)',
  high:   'linear-gradient(180deg, #ff0066, #ff6600)',
};

const cardStyle: React.CSSProperties = {
  background: 'rgba(20, 30, 60, 0.6)',
  border: '1px solid rgba(0, 255, 255, 0.2)',
  borderRadius: '12px',
  padding: '20px',
};

const HourlyPatternAndWeekly: React.FC<Props> = ({ hourlyPattern, weeklyCompare }) => {
  const weeklyRef = useRef<HTMLCanvasElement>(null);
  const weeklyInstance = useRef<Chart | null>(null);

  // Pre-compute max for hourly normalisation
  const maxBytes = hourlyPattern.reduce((m, h) => Math.max(m, h.bytes), 1);

  useEffect(() => {
    if (!weeklyRef.current || weeklyCompare.length === 0) return;
    weeklyInstance.current?.destroy();

    const ctx = weeklyRef.current.getContext('2d');
    if (!ctx) return;

    weeklyInstance.current = new Chart(ctx, {
      type: 'bar',
      data: {
        labels: weeklyCompare.map(d => d.dayLabel),
        datasets: [{
          label: 'Daily Traffic',
          data: weeklyCompare.map(d => d.bytes / 1_073_741_824), // convert to GB for display
          backgroundColor: weeklyCompare.map((d) => {
            const level = getTrafficLevel(d.bytes, weeklyCompare.reduce((m, x) => Math.max(m, x.bytes), 1));
            return level === 'high' ? 'rgba(255, 0, 102, 0.5)' :
                   level === 'medium' ? 'rgba(255, 170, 0, 0.5)' :
                   'rgba(0, 255, 255, 0.4)';
          }),
          borderColor: weeklyCompare.map((d) => {
            const level = getTrafficLevel(d.bytes, weeklyCompare.reduce((m, x) => Math.max(m, x.bytes), 1));
            return level === 'high' ? '#ff0066' : level === 'medium' ? '#ffaa00' : '#00ffff';
          }),
          borderWidth: 2,
          borderRadius: 4,
          borderSkipped: false,
        }],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: { display: false },
          tooltip: {
            backgroundColor: 'rgba(20, 30, 60, 0.9)',
            titleColor: '#00ffff',
            bodyColor: '#e8edf4',
            borderColor: '#00ffff',
            borderWidth: 1,
            callbacks: {
              label: (ctx) => ` ${(ctx.parsed.y as number).toFixed(2)} GB`,
            },
          },
        },
        scales: {
          x: {
            grid: { display: false },
            ticks: { color: '#8891a3' },
          },
          y: {
            beginAtZero: true,
            grid: { color: 'rgba(0, 255, 255, 0.08)' },
            ticks: {
              color: '#8891a3',
              callback: (val) => `${val} GB`,
            },
          },
        },
      },
    });

    return () => { weeklyInstance.current?.destroy(); };
  }, [weeklyCompare]);

  return (
    <div style={{
      display: 'grid',
      gridTemplateColumns: 'repeat(auto-fit, minmax(380px, 1fr))',
      gap: '20px',
      marginBottom: '20px',
    }}>
      {/* ── Hourly Pattern (custom bar columns) ── */}
      <div style={cardStyle}>
        <h3 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '18px', color: '#e8edf4' }}>
          🕐 Hourly Traffic Pattern
        </h3>
        <div style={{
          display: 'flex',
          justifyContent: 'space-between',
          gap: '6px',
          height: '200px',
          alignItems: 'flex-end',
        }}>
          {hourlyPattern.map((bucket) => {
            const level = getTrafficLevel(bucket.bytes, maxBytes);
            const heightPct = maxBytes > 0 ? (bucket.bytes / maxBytes) * 100 : 0;
            const label = `${String(bucket.hour).padStart(2, '0')}:00`;

            return (
              <div key={bucket.hour} style={{
                flex: 1,
                display: 'flex',
                flexDirection: 'column',
                alignItems: 'center',
                gap: '6px',
                height: '100%',
                justifyContent: 'flex-end',
              }}>
                {/* Value on top */}
                <div style={{ fontSize: '0.68rem', color: '#e8edf4', fontWeight: 600, textAlign: 'center', whiteSpace: 'nowrap' }}>
                  {formatBytes(bucket.bytes)}
                </div>
                {/* Bar */}
                <div style={{
                  width: '100%',
                  height: `${Math.max(heightPct, 4)}%`,
                  background: LEVEL_GRADIENT[level],
                  borderRadius: '3px 3px 0 0',
                  transition: 'height 0.5s ease',
                }} />
                {/* Hour label */}
                <div style={{
                  fontSize: '0.7rem',
                  color: '#8891a3',
                  fontFamily: "'JetBrains Mono', monospace",
                  textAlign: 'center',
                }}>
                  {label}
                </div>
              </div>
            );
          })}
        </div>
      </div>

      {/* ── Weekly Comparison (Chart.js bar) ── */}
      <div style={cardStyle}>
        <h3 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '15px', color: '#e8edf4' }}>
          📅 Weekly Comparison
        </h3>
        <div style={{ height: '260px' }}>
          <canvas ref={weeklyRef} />
        </div>
      </div>
    </div>
  );
};

export default HourlyPatternAndWeekly;
