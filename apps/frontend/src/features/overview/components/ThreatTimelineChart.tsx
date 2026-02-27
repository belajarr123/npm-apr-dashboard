import { useMemo } from 'react';
import type { TimelinePoint } from '../types';

interface Props {
  data: TimelinePoint[];
}

export function ThreatTimelineChart({ data: rawData }: Props) {
  // Guard: normalize undefined/null → empty array before any .length / .map
  const data = rawData ?? [];
  
  // Debug logging
  console.log('ThreatTimelineChart - Raw data:', rawData);
  console.log('ThreatTimelineChart - Data length:', data.length);
  if (data.length > 0) {
    console.log('ThreatTimelineChart - First item:', data[0]);
  }

  const width = 1200;
  const height = 200;
  const padding = { top: 20, right: 20, bottom: 40, left: 50 };
  const chartW = width - padding.left - padding.right;
  const chartH = height - padding.top - padding.bottom;

  const points = useMemo(() => {
    if (data.length === 0) return [];
    const maxCount = Math.max(...data.map((d) => d.count), 1);
    return data.map((d, i) => {
      const x = data.length === 1 ? chartW / 2 : (i / (data.length - 1)) * chartW;
      const y = chartH - (d.count / maxCount) * chartH;
      return { x, y, count: d.count, timestamp: d.timestamp };
    });
  }, [data, chartW, chartH]);

  const linePath = useMemo(() => {
    if (points.length === 0) return '';
    let d = `M ${points[0].x} ${points[0].y}`;
    for (let i = 1; i < points.length; i++) {
      const prev = points[i - 1];
      const curr = points[i];
      const cpx = (prev.x + curr.x) / 2;
      d += ` Q ${cpx} ${prev.y} ${curr.x} ${curr.y}`;
    }
    return d;
  }, [points]);

  const areaPath = useMemo(() => {
    if (points.length === 0) return '';
    return linePath + ` L ${points[points.length - 1].x} ${chartH} L ${points[0].x} ${chartH} Z`;
  }, [linePath, points, chartH]);

  // Generate Y-axis labels — data sudah guaranteed array di sini
  const maxCount = data.length > 0 ? Math.max(...data.map((d) => d.count), 1) : 100;
  const yLabels = [0, 0.25, 0.5, 0.75, 1].map((frac) => ({
    value: Math.round(frac * maxCount),
    y: chartH - frac * chartH,
  }));

  // Generate X-axis time labels (show ~6 labels)
  const xLabels = useMemo(() => {
    if (data.length < 2) return [];
    const step = Math.max(1, Math.floor(data.length / 6));
    const labels: { label: string; x: number }[] = [];
    for (let i = 0; i < data.length; i += step) {
      try {
        const d = new Date(data[i].timestamp);
        // Validate date
        if (isNaN(d.getTime())) {
          console.warn('Invalid timestamp:', data[i].timestamp);
          continue;
        }
        const label = `${d.getHours().toString().padStart(2, '0')}:${d.getMinutes().toString().padStart(2, '0')}`;
        const x = (i / (data.length - 1)) * chartW;
        labels.push({ label, x });
      } catch (err) {
        console.error('Error parsing timestamp:', data[i].timestamp, err);
      }
    }
    return labels;
  }, [data, chartW]);

  return (
    <div
      className="card"
      style={{ padding: '1.25rem', position: 'relative' }}
    >
      {/* Header */}
      <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginBottom: '0.75rem' }}>
        <span style={{ fontSize: '0.85rem' }}>📈</span>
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
          Threat Timeline (7 Days)
        </span>
      </div>

      {/* Keyboard shortcut hint */}
      <div
        style={{
          fontFamily: 'var(--font-mono)',
          fontSize: '0.68rem',
          color: 'var(--text-muted)',
          marginBottom: '0.5rem',
          opacity: 0.6,
        }}
      >
        💡 Press <kbd style={{ background: 'var(--bg-card)', border: '1px solid var(--border-color)', borderRadius: '3px', padding: '1px 4px', color: 'var(--accent-primary)' }}>?</kbd> for keyboard shortcuts
      </div>

      {/* SVG Chart */}
      {data.length === 0 ? (
        <div style={{ 
          display: 'flex', 
          alignItems: 'center', 
          justifyContent: 'center', 
          height: '200px',
          color: 'var(--text-muted)',
          fontFamily: 'var(--font-mono)',
          fontSize: '0.85rem'
        }}>
          No timeline data available. Check if events exist in the last 24h.
        </div>
      ) : (
        <svg
          viewBox={`0 0 ${width} ${height}`}
          style={{ width: '100%', height: 'auto', display: 'block' }}
          preserveAspectRatio="xMidYMid meet"
        >
          <defs>
            <linearGradient id="areaGrad" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="#00d9ff" stopOpacity="0.3" />
              <stop offset="100%" stopColor="#00d9ff" stopOpacity="0.02" />
            </linearGradient>
            <linearGradient id="lineGrad" x1="0" y1="0" x2="1" y2="0">
              <stop offset="0%" stopColor="#7b2ff7" />
              <stop offset="50%" stopColor="#00d9ff" />
              <stop offset="100%" stopColor="#00ff88" />
            </linearGradient>
          </defs>

          <g transform={`translate(${padding.left}, ${padding.top})`}>
            {/* Grid lines */}
            {yLabels.map((l) => (
              <g key={l.value}>
                <line x1={0} y1={l.y} x2={chartW} y2={l.y} stroke="#2a3150" strokeWidth={0.5} />
                <text x={-8} y={l.y + 3} textAnchor="end" fill="#a0a8c5" fontSize={9} fontFamily="'JetBrains Mono', monospace">
                  {l.value.toLocaleString()}
                </text>
              </g>
            ))}

            {/* X-axis labels */}
            {xLabels.map((l, i) => (
              <text key={i} x={l.x} y={chartH + 18} textAnchor="middle" fill="#a0a8c5" fontSize={9} fontFamily="'JetBrains Mono', monospace">
                {l.label}
              </text>
            ))}

            {/* Area fill */}
            {areaPath && <path d={areaPath} fill="url(#areaGrad)" />}

            {/* Line */}
            {linePath && <path d={linePath} fill="none" stroke="url(#lineGrad)" strokeWidth={2} strokeLinecap="round" />}

            {/* Data points */}
            {points.map((p, i) => (
              <circle key={i} cx={p.x} cy={p.y} r={2} fill="#00d9ff" opacity={0.7} />
            ))}
          </g>
        </svg>
      )}
    </div>
  );
}