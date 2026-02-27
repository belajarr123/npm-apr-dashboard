import { useMemo } from 'react';
import type { TimelinePoint } from '../../types';

interface Props {
  data: TimelinePoint[];
}

export function ThreatTimelineChart({ data: rawData }: Props) {
  const data = rawData ?? [];
  
  const width = 1200;
  const height = 280;
  const padding = { top: 30, right: 30, bottom: 60, left: 80 };
  const chartW = width - padding.left - padding.right;
  const chartH = height - padding.top - padding.bottom;

  // Calculate actual time range from data
  const { rangeHours, rangeLabel } = useMemo(() => {
    if (data.length < 2) return { rangeHours: 0, rangeLabel: 'No Data' };
    
    const timestamps = data.map(d => new Date(d.timestamp).getTime());
    const minTime = Math.min(...timestamps);
    const maxTime = Math.max(...timestamps);
    const hours = (maxTime - minTime) / (1000 * 60 * 60);
    const days = Math.ceil(hours / 24);
    
    return { 
      rangeHours: hours,
      rangeLabel: `Last ${days} Day${days > 1 ? 's' : ''}`
    };
  }, [data]);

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

  const maxCount = data.length > 0 ? Math.max(...data.map((d) => d.count), 1) : 100;
  const yLabels = [0, 0.25, 0.5, 0.75, 1].map((frac) => ({
    value: Math.round(frac * maxCount),
    y: chartH - frac * chartH,
  }));

  // X-axis labels - ADAPTIVE FORMAT based on actual range
  const xLabels = useMemo(() => {
    if (data.length < 2) return [];
    const step = Math.max(1, Math.floor(data.length / 7));
    const labels: { label: string; x: number }[] = [];
    
    for (let i = 0; i < data.length; i += step) {
      try {
        const d = new Date(data[i].timestamp);
        if (isNaN(d.getTime())) continue;
        
        let label = '';
        
        // FIX: Adaptive format based on ACTUAL range
        if (rangeHours <= 24) {
          // ≤24 hours: Show time only (HH:MM)
          label = `${d.getHours().toString().padStart(2, '0')}:${d.getMinutes().toString().padStart(2, '0')}`;
        } else if (rangeHours <= 72) {
          // 1-3 days: Show day + time
          const dayNames = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
          label = `${dayNames[d.getDay()]} ${d.getHours().toString().padStart(2, '0')}:00`;
        } else {
          // >3 days: Show date only (MM/DD)
          const month = (d.getMonth() + 1).toString().padStart(2, '0');
          const day = d.getDate().toString().padStart(2, '0');
          label = `${month}/${day}`;
        }
        
        const x = (i / (data.length - 1)) * chartW;
        labels.push({ label, x });
      } catch (err) {
        console.error('Error parsing timestamp:', data[i].timestamp, err);
      }
    }
    return labels;
  }, [data, chartW, rangeHours]);

  return (
    <div className="card" style={{ padding: '1.5rem', position: 'relative' }}>
      {/* Header */}
      <div style={{ display: 'flex', alignItems: 'center', gap: '0.75rem', marginBottom: '1rem' }}>
        <span style={{ fontSize: '1.2rem' }}>📈</span>
        <span
          style={{
            fontFamily: 'var(--font-mono)',
            fontSize: '0.95rem',
            fontWeight: 700,
            letterSpacing: '0.08em',
            textTransform: 'uppercase',
            color: 'var(--text-primary)',
          }}
        >
          Threat Timeline ({rangeLabel})
        </span>
      </div>

{/*       Warning if data is < 7 days
      {data.length > 0 && rangeHours < 168 && (
        <div style={{
          fontFamily: 'var(--font-mono)',
          fontSize: '0.75rem',
          color: '#ffa500',
          marginBottom: '0.75rem',
          padding: '0.5rem',
          background: 'rgba(255, 165, 0, 0.1)',
          borderRadius: '4px',
          border: '1px solid rgba(255, 165, 0, 0.3)'
        }}>
          ⚠️ Backend query range is {Math.ceil(rangeHours / 24)} day(s). Expected 7 days - check backend API configuration.
        </div>
      )} */}

      {/* SVG Chart */}
      {data.length === 0 ? (
        <div style={{ 
          display: 'flex', 
          alignItems: 'center', 
          justifyContent: 'center', 
          height: '280px',
          color: 'var(--text-muted)',
          fontFamily: 'var(--font-mono)',
          fontSize: '1rem'
        }}>
          No timeline data available. Check if events exist in the last 7 days.
        </div>
      ) : (
        <svg
          viewBox={`0 0 ${width} ${height}`}
          style={{ width: '100%', height: 'auto', display: 'block' }}
          preserveAspectRatio="xMidYMid meet"
        >
          <defs>
            <linearGradient id="areaGrad" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stopColor="#00d9ff" stopOpacity="0.5" />
              <stop offset="100%" stopColor="#00d9ff" stopOpacity="0.05" />
            </linearGradient>
            <linearGradient id="lineGrad" x1="0" y1="0" x2="1" y2="0">
              <stop offset="0%" stopColor="#f72585" />
              <stop offset="50%" stopColor="#00d9ff" />
              <stop offset="100%" stopColor="#06ffa5" />
            </linearGradient>
            <filter id="glow">
              <feGaussianBlur stdDeviation="2.5" result="coloredBlur"/>
              <feMerge>
                <feMergeNode in="coloredBlur"/>
                <feMergeNode in="SourceGraphic"/>
              </feMerge>
            </filter>
          </defs>

          <g transform={`translate(${padding.left}, ${padding.top})`}>
            {/* Grid lines */}
            {yLabels.map((l) => (
              <g key={l.value}>
                <line 
                  x1={0} y1={l.y} 
                  x2={chartW} y2={l.y} 
                  stroke="#3a4466" 
                  strokeWidth={1} 
                  strokeDasharray={l.value === 0 ? "0" : "5 5"}
                />
                <text 
                  x={-12} 
                  y={l.y + 5} 
                  textAnchor="end" 
                  fill="#d0d8f0" 
                  fontSize={14} 
                  fontFamily="'JetBrains Mono', monospace"
                  fontWeight={600}
                >
                  {l.value.toLocaleString()}
                </text>
              </g>
            ))}

            {/* X-axis labels */}
            {xLabels.map((l, i) => (
              <text 
                key={i} 
                x={l.x} 
                y={chartH + 28} 
                textAnchor="middle" 
                fill="#d0d8f0" 
                fontSize={14} 
                fontFamily="'JetBrains Mono', monospace"
                fontWeight={600}
              >
                {l.label}
              </text>
            ))}

            {/* Area fill */}
            {areaPath && <path d={areaPath} fill="url(#areaGrad)" />}

            {/* Glow background */}
            {linePath && (
              <path 
                d={linePath} 
                fill="none" 
                stroke="#00d9ff" 
                strokeWidth={7} 
                strokeLinecap="round" 
                opacity={0.35}
                filter="url(#glow)"
              />
            )}

            {/* Main line */}
            {linePath && (
              <path 
                d={linePath} 
                fill="none" 
                stroke="url(#lineGrad)" 
                strokeWidth={4} 
                strokeLinecap="round" 
                strokeLinejoin="round"
              />
            )}

            {/* Data points */}
            {points.map((p, i) => (
              <g key={i}>
                <circle cx={p.x} cy={p.y} r={7} fill="#00d9ff" opacity={0.25} />
                <circle cx={p.x} cy={p.y} r={5} fill="#00d9ff" opacity={0.6} />
                <circle cx={p.x} cy={p.y} r={3} fill="#ffffff" opacity={1} />
              </g>
            ))}
          </g>
        </svg>
      )}
    </div>
  );
}