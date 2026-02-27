import type { TopTalker } from '../../types';

interface Props {
  data: TopTalker[];
}

const COLUMNS = ['RANK', 'IP ADDRESS', 'CONNECTIONS', 'BYTES SENT'];

export function TopNetworkTalkers({ data: rawData }: Props) {
  const data = (rawData ?? []).slice(0, 5);
  return (
    <div className="card" style={{ padding: '1.25rem', overflowX: 'auto' }}>
      <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginBottom: '1rem' }}>
        <span style={{ fontSize: '0.85rem' }}>📊</span>
        <span style={{
          fontFamily: 'var(--font-mono)', fontSize: '0.72rem', fontWeight: 700,
          letterSpacing: '0.1em', textTransform: 'uppercase', color: 'var(--accent-primary)',
        }}>
          Top Network Talkers
        </span>
      </div>

      <table style={{ width: '100%', borderCollapse: 'collapse' }}>
        <thead>
          <tr>
            {COLUMNS.map((col) => (
              <th key={col} style={{
                textAlign: 'left', padding: '0.6rem 0.75rem',
                fontFamily: 'var(--font-mono)', fontSize: '0.65rem', fontWeight: 700,
                letterSpacing: '0.08em', color: 'var(--text-muted)',
                borderBottom: '1px solid var(--border-color)', textTransform: 'uppercase', whiteSpace: 'nowrap',
              }}>
                {col}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {data.map((talker, i) => (
            <tr key={i} style={{ borderBottom: '1px solid var(--border-color)33', transition: 'background 0.2s ease' }}
              onMouseEnter={(e) => (e.currentTarget.style.background = 'var(--bg-card-hover)')}
              onMouseLeave={(e) => (e.currentTarget.style.background = 'transparent')}
            >
              <td style={{ padding: '0.65rem 0.75rem', fontFamily: 'var(--font-mono)', fontSize: '0.72rem' }}>
                <span style={{
                  color: i === 0 ? '#ffaa00' : i === 1 ? '#a0a8c5' : i === 2 ? '#cd7f32' : 'var(--text-muted)',
                  fontWeight: 700,
                }}>
                  #{talker.rank}
                </span>
              </td>
              <td style={{ padding: '0.65rem 0.75rem', fontFamily: 'var(--font-mono)', fontSize: '0.72rem', color: 'var(--accent-primary)' }}>
                {talker.ip}
              </td>
              <td style={{ padding: '0.65rem 0.75rem', fontFamily: 'var(--font-mono)', fontSize: '0.72rem', color: 'var(--text-secondary)' }}>
                {talker.connections.toLocaleString()}
              </td>
              <td style={{ padding: '0.65rem 0.75rem', fontFamily: 'var(--font-mono)', fontSize: '0.72rem', color: 'var(--text-secondary)' }}>
                {talker.dataSent}
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      {data.length === 0 && (
        <div style={{ color: 'var(--text-muted)', fontFamily: 'var(--font-mono)', fontSize: '0.75rem', textAlign: 'center', padding: '1.5rem 0' }}>
          Loading...
        </div>
      )}
    </div>
  );
}
