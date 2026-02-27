import type { CountryBucket } from '../../types';

interface Props {
  data: CountryBucket[];
}

// Country code → flag emoji fallback map
const FLAG_MAP: Record<string, string> = {
  'Indonesia': '🇮🇩', 'United States': '🇺🇸', 'China': '🇨🇳', 'Russia': '🇷🇺',
  'Brazil': '🇧🇷', 'India': '🇮🇳', 'Germany': '🇩🇪', 'Japan': '🇯🇵',
  'United Kingdom': '🇬🇧', 'France': '🇫🇷', 'Canada': '🇨🇦', 'Australia': '🇦🇺',
  'South Korea': '🇰🇷', 'Netherlands': '🇳🇱', 'Singapore': '🇸🇬',
  'Vietnam': '🇻🇳', 'Thailand': '🇹🇭', 'Malaysia': '🇲🇾', 'Philippines': '🇵🇭',
  'Taiwan': '🇹🇼', 'Iran': '🇮🇷', 'Nigeria': '🇳🇬', 'South Africa': '🇿🇦',
};

const BAR_COLORS = ['#ff3860', '#ffaa00', '#00d9ff', '#7b2ff7', '#00ff88'];

export function TopCountriesChart({ data: rawData }: Props) {
  const data = rawData ?? [];
  const maxCount = data.length > 0 ? Math.max(...data.map((d) => d.docCount)) : 1;

  return (
    <div className="card" style={{ padding: '1.25rem' }}>
      {/* Header */}
      <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginBottom: '1rem' }}>
        <span style={{ fontSize: '0.85rem' }}>🌍</span>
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
          Top Threat Countries
        </span>
      </div>

      {/* Country list with bars */}
      <div style={{ display: 'flex', flexDirection: 'column', gap: '0.8rem' }}>
        {data.slice(0, 6).map((item, i) => {
          const pct = maxCount > 0 ? (item.docCount / maxCount) * 100 : 0;
          const color = BAR_COLORS[i % BAR_COLORS.length];
          const flag = FLAG_MAP[item.key] || '🌐';
          return (
            <div key={i}>
              {/* Country name row */}
              <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '0.3rem' }}>
                <span style={{ fontFamily: 'var(--font-mono)', fontSize: '0.75rem', color: 'var(--text-secondary)', display: 'flex', alignItems: 'center', gap: '0.4rem' }}>
                  <span>{flag}</span> {item.key}
                </span>
                <span style={{ fontFamily: 'var(--font-mono)', fontSize: '0.72rem', color: color, fontWeight: 700 }}>
                  {item.docCount.toLocaleString()}
                </span>
              </div>
              {/* Bar */}
              <div style={{ height: '6px', background: 'var(--bg-secondary)', borderRadius: '3px', overflow: 'hidden' }}>
                <div
                  style={{
                    width: `${pct}%`,
                    height: '100%',
                    background: color,
                    borderRadius: '3px',
                    boxShadow: `0 0 6px ${color}55`,
                    transition: 'width 0.6s ease',
                  }}
                />
              </div>
            </div>
          );
        })}
      </div>

      {data.length === 0 && (
        <div style={{ color: 'var(--text-muted)', fontFamily: 'var(--font-mono)', fontSize: '0.75rem', textAlign: 'center', padding: '2rem 0' }}>
          No country data available
        </div>
      )}
    </div>
  );
}
