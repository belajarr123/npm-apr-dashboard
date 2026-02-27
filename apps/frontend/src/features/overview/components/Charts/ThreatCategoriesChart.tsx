import type { CategoryBucket } from '../../types';

interface Props {
  data: CategoryBucket[];
}

const COLORS = ['#ff3860', '#ffaa00', '#00d9ff', '#7b2ff7', '#00ff88', '#ff6b35', '#a855f7', '#06b6d4', '#f59e0b', '#10b981'];

export function ThreatCategoriesChart({ data: rawData }: Props) {
  const data = rawData ?? [];
  const maxCount = data.length > 0 ? Math.max(...data.map((d) => d.docCount)) : 1;

  return (
    <div className="card" style={{ padding: '1.25rem' }}>
      {/* Header */}
      <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginBottom: '1rem' }}>
        <span style={{ fontSize: '0.85rem' }}>🎯</span>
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
          Threat Categories
        </span>
      </div>

      {/* Horizontal bars */}
      <div style={{ display: 'flex', flexDirection: 'column', gap: '0.75rem' }}>
        {data.slice(0, 8).map((item, i) => {
          const pct = maxCount > 0 ? (item.docCount / maxCount) * 100 : 0;
          const color = COLORS[i % COLORS.length];
          return (
            <div key={i} style={{ display: 'flex', alignItems: 'center', gap: '0.6rem' }}>
              {/* Label */}
              <div
                style={{
                  width: '160px',
                  minWidth: '160px',
                  fontFamily: 'var(--font-mono)',
                  fontSize: '0.7rem',
                  color: 'var(--text-secondary)',
                  whiteSpace: 'nowrap',
                  overflow: 'hidden',
                  textOverflow: 'ellipsis',
                  textAlign: 'right',
                }}
              >
                {item.key}
              </div>
              {/* Bar */}
              <div
                style={{
                  flex: 1,
                  height: '18px',
                  background: 'var(--bg-secondary)',
                  borderRadius: '3px',
                  overflow: 'hidden',
                  position: 'relative',
                }}
              >
                <div
                  style={{
                    width: `${pct}%`,
                    height: '100%',
                    background: `linear-gradient(90deg, ${color}cc, ${color}99)`,
                    borderRadius: '3px',
                    boxShadow: `0 0 8px ${color}44`,
                    transition: 'width 0.6s ease',
                  }}
                />
              </div>
              {/* Count */}
              <span
                style={{
                  fontFamily: 'var(--font-mono)',
                  fontSize: '0.7rem',
                  color: color,
                  minWidth: '60px',
                  textAlign: 'right',
                  fontWeight: 700,
                }}
              >
                {item.docCount.toLocaleString()}
              </span>
            </div>
          );
        })}
      </div>

      {/* Fallback if no data */}
      {data.length === 0 && (
        <div style={{ color: 'var(--text-muted)', fontFamily: 'var(--font-mono)', fontSize: '0.75rem', textAlign: 'center', padding: '2rem 0' }}>
          No threat categories available
        </div>
      )}
    </div>
  );
}