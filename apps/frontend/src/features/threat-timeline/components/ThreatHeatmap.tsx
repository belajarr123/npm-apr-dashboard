import React, { useMemo } from 'react';
import type { HeatmapRow } from '../types';

interface Props {
  heatmap: HeatmapRow[];
}

const HOUR_LABELS = ['00', '02', '04', '06', '08', '10', '12', '14', '16', '18', '20', '22'];

// Derive thresholds dynamically so colours scale with actual data
function computeThresholds(rows: HeatmapRow[]) {
  let max = 0;
  rows.forEach(r => r.hourlyValues.forEach(v => { if (v > max) max = v; }));
  if (max === 0) max = 400;
  return {
    low: Math.floor(max * 0.13),      // ≤ ~50
    med: Math.floor(max * 0.26),      // ≤ ~100
    high: Math.floor(max * 0.65),     // ≤ ~250
    // > high  → critical
    max,
  };
}

type HeatLevel = 'low' | 'med' | 'high' | 'critical';

function classifyHeat(value: number, thresholds: ReturnType<typeof computeThresholds>): HeatLevel {
  if (value <= thresholds.low) return 'low';
  if (value <= thresholds.med) return 'med';
  if (value <= thresholds.high) return 'high';
  return 'critical';
}

const HEAT_STYLES: Record<HeatLevel, React.CSSProperties> = {
  low:      { background: 'rgba(0, 255, 136, 0.2)',  color: '#00ff88' },
  med:      { background: 'rgba(255, 170, 0, 0.2)',  color: '#ffaa00' },
  high:     { background: 'rgba(255, 102, 0, 0.2)',  color: '#ff6600' },
  critical: { background: 'rgba(255, 0, 102, 0.2)',  color: '#ff0066' },
};

const ThreatHeatmap: React.FC<Props> = ({ heatmap }) => {
  const thresholds = useMemo(() => computeThresholds(heatmap), [heatmap]);

  const cardStyle: React.CSSProperties = {
    background: 'rgba(20, 30, 60, 0.6)',
    border: '1px solid rgba(0, 255, 255, 0.2)',
    borderRadius: '12px',
    padding: '20px',
    marginBottom: '20px',
  };

  const thStyle: React.CSSProperties = {
    padding: '10px',
    fontSize: '0.85rem',
    color: '#8891a3',
    background: 'rgba(0, 240, 255, 0.05)',
    fontWeight: 600,
    textAlign: 'center' as const,
    borderBottom: '1px solid rgba(0, 255, 255, 0.1)',
  };

  const tdBase: React.CSSProperties = {
    padding: '12px 8px',
    textAlign: 'center' as const,
    fontWeight: 600,
    fontFamily: "'JetBrains Mono', monospace",
    fontSize: '0.85rem',
    border: '1px solid rgba(0, 255, 255, 0.1)',
  };

  return (
    <div style={cardStyle}>
      <h3 style={{ fontSize: '1.1rem', fontWeight: 600, marginBottom: '15px', color: '#e8edf4' }}>
        🔥 Threat Activity Heatmap (Last 7 Days)
      </h3>

      <div style={{ overflowX: 'auto' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', minWidth: '800px' }}>
          <thead>
            <tr>
              <th style={{ ...thStyle, textAlign: 'left' as const, width: '80px' }}>Day</th>
              {HOUR_LABELS.map(h => (
                <th key={h} style={thStyle}>{h}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {heatmap.map((row) => (
              <tr key={row.dayLabel}>
                <td style={{
                  ...tdBase,
                  textAlign: 'left' as const,
                  color: '#e8edf4',
                  fontFamily: "'Rajdhani', sans-serif",
                  fontSize: '0.9rem',
                  fontWeight: 700,
                  background: 'transparent',
                }}>
                  {row.dayLabel}
                </td>
                {row.hourlyValues.map((val, i) => {
                  const level = classifyHeat(val, thresholds);
                  return (
                    <td key={i} style={{ ...tdBase, ...HEAT_STYLES[level] }}>
                      {val}
                    </td>
                  );
                })}
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      {/* Legend */}
      <div style={{
        marginTop: '15px',
        display: 'flex',
        gap: '15px',
        alignItems: 'center',
        flexWrap: 'wrap',
        fontSize: '0.85rem',
      }}>
        <span style={{ color: '#8891a3' }}>Threat Intensity:</span>
        {(['low', 'med', 'high', 'critical'] as HeatLevel[]).map(level => (
          <span key={level} style={{
            ...HEAT_STYLES[level],
            padding: '4px 12px',
            borderRadius: '4px',
          }}>
            {level === 'low' && `Low (0–${thresholds.low})`}
            {level === 'med' && `Medium (${thresholds.low + 1}–${thresholds.med})`}
            {level === 'high' && `High (${thresholds.med + 1}–${thresholds.high})`}
            {level === 'critical' && `Critical (${thresholds.high + 1}+)`}
          </span>
        ))}
      </div>
    </div>
  );
};

export default ThreatHeatmap;
