import { useNavigate } from 'react-router-dom';

interface Props {
  title: string;
  value: string | number;
  icon: string;
  delta?: string;          // e.g. "+12.4% dari kemarin"
  deltaPositive?: boolean; // true = hijau, false = merah, undefined = biru (netral)
  accentColor?: string;
  href?: string;
}

export function StatsCard({
  title,
  value,
  icon,
  delta,
  deltaPositive,
  accentColor = '#00d9ff',
  href,
}: Props) {
  const navigate = useNavigate();
  const isClickable = Boolean(href);

  const handleClick = () => {
    if (href) navigate(href);
  };

  // Warna delta: positif=hijau, negatif=merah, netral=biru
  const deltaColor =
    deltaPositive === true
      ? '#00ff88'
      : deltaPositive === false
      ? '#ff3860'
      : '#00d9ff';

  return (
    <div
      className="card"
      onClick={handleClick}
      title={isClickable ? 'View details' : undefined}
      style={{
        display: 'flex',
        flexDirection: 'column',
        gap: '0.4rem',
        minHeight: '120px',
        justifyContent: 'space-between',
        cursor: isClickable ? 'pointer' : 'default',
        transition: 'transform 0.15s ease, box-shadow 0.15s ease, border-color 0.15s ease',
        position: 'relative',
        padding: '1rem 1.1rem 0.75rem',
      }}
      onMouseEnter={(e) => {
        if (!isClickable) return;
        const el = e.currentTarget;
        el.style.transform = 'translateY(-2px)';
        el.style.boxShadow = `0 6px 24px ${accentColor}33`;
        el.style.borderColor = `${accentColor}66`;
      }}
      onMouseLeave={(e) => {
        if (!isClickable) return;
        const el = e.currentTarget;
        el.style.transform = 'translateY(0)';
        el.style.boxShadow = '';
        el.style.borderColor = '';
      }}
    >
      {/* ── Top: Title + Icon ── */}
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'flex-start' }}>
        <span
          style={{
            fontFamily: 'var(--font-mono)',
            fontSize: '0.68rem',
            fontWeight: 700,
            letterSpacing: '0.1em',
            textTransform: 'uppercase',
            color: 'var(--text-muted)',
          }}
        >
          {title}
        </span>
        <span style={{ fontSize: '1.2rem', filter: `drop-shadow(0 0 6px ${accentColor})` }}>
          {icon}
        </span>
      </div>

      {/* ── Middle: Value ── */}
      <div
        style={{
          fontFamily: 'var(--font-display)',
          fontSize: '2rem',
          fontWeight: 700,
          color: accentColor,
          textShadow: `0 0 12px ${accentColor}33`,
          lineHeight: 1.1,
        }}
      >
        {typeof value === 'number' ? value.toLocaleString() : value}
      </div>

      {/* ── Bottom: Delta + "Klik untuk detail" ── */}
      <div
        style={{
          display: 'flex',
          justifyContent: 'space-between',
          alignItems: 'center',
          marginTop: '0.15rem',
        }}
      >
        {/* Delta badge dengan colored indicator box sesuai screenshot */}
        {delta ? (
          <span
            style={{
              display: 'inline-flex',
              alignItems: 'center',
              gap: '0.3rem',
              fontFamily: 'var(--font-mono)',
              fontSize: '0.7rem',
              color: deltaColor,
            }}
          >
            <span
              style={{
                display: 'inline-block',
                width: '11px',
                height: '11px',
                background: deltaColor,
                borderRadius: '2px',
                flexShrink: 0,
              }}
            />
            {delta}
          </span>
        ) : (
          <span />
        )}

        {/* "Klik untuk detail →" — hanya muncul jika card clickable */}
        {isClickable && (
          <span
            style={{
              fontFamily: 'var(--font-mono)',
              fontSize: '0.65rem',
              color: accentColor,
              opacity: 0.65,
              letterSpacing: '0.03em',
              whiteSpace: 'nowrap',
            }}
          >
            Klik untuk detail →
          </span>
        )}
      </div>
    </div>
  );
}
