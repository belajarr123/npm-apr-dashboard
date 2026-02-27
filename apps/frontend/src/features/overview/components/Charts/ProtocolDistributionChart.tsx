import { useMemo } from 'react';
import type { ProtocolBucket } from '../../types';

interface Props {
  data: ProtocolBucket[];
}

const COLORS = ['#00d9ff', '#7b2ff7', '#ffaa00', '#ff3860', '#00ff88'];

export function ProtocolDistributionChart({ data: rawData }: Props) {
  const data = rawData ?? [];
  const total = data.reduce((sum, d) => sum + d.docCount, 0);

  // Generate donut arc paths
  const arcs = useMemo(() => {
    const cx = 90, cy = 90, outerR = 75, innerR = 42;
    let startAngle = -Math.PI / 2; // start from top
    return data.map((item, i) => {
      const slice = total > 0 ? item.docCount / total : 0;
      const angle = slice * 2 * Math.PI;
      const endAngle = startAngle + angle;

      // Outer arc
      const x1o = cx + outerR * Math.cos(startAngle);
      const y1o = cy + outerR * Math.sin(startAngle);
      const x2o = cx + outerR * Math.cos(endAngle);
      const y2o = cy + outerR * Math.sin(endAngle);

      // Inner arc (reversed)
      const x1i = cx + innerR * Math.cos(endAngle);
      const y1i = cy + innerR * Math.sin(endAngle);
      const x2i = cx + innerR * Math.cos(startAngle);
      const y2i = cy + innerR * Math.sin(startAngle);

      const largeArc = angle > Math.PI ? 1 : 0;

      const d = [
        `M ${x1o} ${y1o}`,
        `A ${outerR} ${outerR} 0 ${largeArc} 1 ${x2o} ${y2o}`,
        `L ${x1i} ${y1i}`,
        `A ${innerR} ${innerR} 0 ${largeArc} 0 ${x2i} ${y2i}`,
        'Z',
      ].join(' ');

      // Label position (midpoint angle)
      const midAngle = startAngle + angle / 2;
      const labelR = outerR + 15;
      const lx = cx + labelR * Math.cos(midAngle);
      const ly = cy + labelR * Math.sin(midAngle);

      startAngle = endAngle;
      return { d, color: COLORS[i % COLORS.length], lx, ly, pct: (slice * 100).toFixed(1), key: item.key };
    });
  }, [data, total]);

  return (
    <div className="card" style={{ padding: '1.25rem' }}>
      {/* Header */}
      <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginBottom: '0.75rem' }}>
        <span style={{ fontSize: '0.85rem' }}>📡</span>
        <span
          style={{
            fontFamily: 'var(--font-mono)',
            fontSize: '0.72rem',
            fontWeight: 700,
            letterSpacing: '0.1em',
            textTransform: 'uppercase',
            color: 'var(--text-muted)',
          }}
        >
          Protocol Distribution
        </span>
      </div>

      <div style={{ display: 'flex', alignItems: 'center', gap: '1.5rem' }}>
        {/* Donut chart */}
        <svg viewBox="0 0 180 180" style={{ width: '180px', height: '180px', minWidth: '180px' }}>
          {arcs.map((arc, i) => (
            <path key={i} d={arc.d} fill={arc.color} stroke="var(--bg-card)" strokeWidth={2} style={{ filter: `drop-shadow(0 0 4px ${arc.color}55)` }} />
          ))}
          {/* Center text */}
          <text x={90} y={86} textAnchor="middle" fill="var(--text-primary)" fontSize={14} fontWeight={700} fontFamily="'Rajdhani', sans-serif">
            {total.toLocaleString()}
          </text>
          <text x={90} y={102} textAnchor="middle" fill="var(--text-muted)" fontSize={9} fontFamily="'JetBrains Mono', monospace">
            TOTAL
          </text>
        </svg>

        {/* Legend */}
        <div style={{ display: 'flex', flexDirection: 'column', gap: '0.6rem', flex: 1 }}>
          {data.map((item, i) => {
            const pct = total > 0 ? ((item.docCount / total) * 100).toFixed(1) : '0';
            const color = COLORS[i % COLORS.length];
            return (
              <div key={i} style={{ display: 'flex', alignItems: 'center', gap: '0.5rem' }}>
                <div style={{ width: '10px', height: '10px', borderRadius: '50%', background: color, boxShadow: `0 0 6px ${color}66` }} />
                <span style={{ fontFamily: 'var(--font-mono)', fontSize: '0.72rem', color: 'var(--text-secondary)', flex: 1, textTransform: 'uppercase' }}>
                  {item.key}
                </span>
                <span style={{ fontFamily: 'var(--font-mono)', fontSize: '0.7rem', color: color, fontWeight: 700 }}>
                  {pct}%
                </span>
                <span style={{ fontFamily: 'var(--font-mono)', fontSize: '0.68rem', color: 'var(--text-muted)', minWidth: '60px', textAlign: 'right' }}>
                  {item.docCount.toLocaleString()}
                </span>
              </div>
            );
          })}
        </div>
      </div>

      {data.length === 0 && (
        <div style={{ color: 'var(--text-muted)', fontFamily: 'var(--font-mono)', fontSize: '0.75rem', textAlign: 'center', padding: '2rem 0' }}>
          No protocol data available
        </div>
      )}
    </div>
  );
}
