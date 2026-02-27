import type { RecentThreat } from '../../types';

interface Props {
  data: RecentThreat[];
}

function SeverityBadge({ severity }: { severity: string }) {
  const level = severity.toLowerCase();
  let color = '#ffaa00';
  let label = 'MEDIUM';

  if (level === '1' || level === 'critical') {
    color = '#ff3860'; label = 'HIGH';
  } else if (level === '2' || level === 'medium') {
    color = '#ffaa00'; label = 'MEDIUM';
  } else if (level === '3' || level === 'low') {
    color = '#00ff88'; label = 'LOW';
  } else if (level === 'high') {
    color = '#ff3860'; label = 'HIGH';
  }

  return (
    <span style={{
      fontFamily: 'var(--font-mono)', fontSize: '0.65rem', fontWeight: 700,
      color, background: `${color}1a`, border: `1px solid ${color}55`,
      borderRadius: '4px', padding: '0.2rem 0.5rem', textTransform: 'uppercase',
      letterSpacing: '0.05em', boxShadow: `0 0 6px ${color}33`,
    }}>
      {label}
    </span>
  );
}

function formatTimestamp(ts: string): string {
  try {
    const d = new Date(ts);
    return d.toISOString().replace('T', ' ').slice(0, 19);
  } catch { return ts; }
}

const COLUMNS = ['TIMESTAMP', 'SIGNATURE', 'SEVERITY', 'SOURCE IP', 'DEST IP', 'CATEGORY'];

export function RecentCriticalThreats({ data: rawData }: Props) {
  const data = (rawData ?? []).slice(0, 5);
  return (
    <div className="card" style={{ padding: '1.25rem', overflowX: 'auto' }}>
      <div style={{ display: 'flex', alignItems: 'center', gap: '0.5rem', marginBottom: '1rem' }}>
        <span style={{ fontSize: '0.85rem' }}>🚨</span>
        <span style={{
          fontFamily: 'var(--font-mono)', fontSize: '0.72rem', fontWeight: 700,
          letterSpacing: '0.1em', textTransform: 'uppercase', color: 'var(--accent-danger)',
        }}>
          Recent Critical Threats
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
          {data.map((threat, i) => {
            const parts = threat.alert.split('|').map((s) => s.trim());
            const source = parts[0] || '';
            const category = parts[1] || threat.alert;
            return (
              <tr key={i} style={{ borderBottom: '1px solid var(--border-color)33', transition: 'background 0.2s ease' }}
                onMouseEnter={(e) => (e.currentTarget.style.background = 'var(--bg-card-hover)')}
                onMouseLeave={(e) => (e.currentTarget.style.background = 'transparent')}
              >
                <td style={{ padding: '0.65rem 0.75rem', fontFamily: 'var(--font-mono)', fontSize: '0.72rem', color: 'var(--text-secondary)', whiteSpace: 'nowrap' }}>
                  {formatTimestamp(threat.timestamp)}
                </td>
                <td style={{ padding: '0.65rem 0.75rem', fontFamily: 'var(--font-mono)', fontSize: '0.72rem' }}>
                  <span style={{ color: 'var(--text-muted)' }}>{source}</span>
                  {source && ' | '}
                  <span style={{ color: 'var(--text-primary)' }}>{category}</span>
                </td>
                <td style={{ padding: '0.65rem 0.75rem' }}>
                  <SeverityBadge severity={threat.severity} />
                </td>
                <td style={{ padding: '0.65rem 0.75rem', fontFamily: 'var(--font-mono)', fontSize: '0.72rem', color: 'var(--accent-primary)', whiteSpace: 'nowrap' }}>
                  {threat.sourceIp}
                </td>
                <td style={{ padding: '0.65rem 0.75rem', fontFamily: 'var(--font-mono)', fontSize: '0.72rem', color: 'var(--text-secondary)', whiteSpace: 'nowrap' }}>
                  {threat.destIp}
                </td>
                <td style={{ padding: '0.65rem 0.75rem', fontFamily: 'var(--font-mono)', fontSize: '0.72rem', color: 'var(--text-secondary)' }}>
                  {category}
                </td>
              </tr>
            );
          })}
        </tbody>
      </table>

      {data.length === 0 && (
        <div style={{ color: 'var(--text-muted)', fontFamily: 'var(--font-mono)', fontSize: '0.75rem', textAlign: 'center', padding: '2rem 0' }}>
          No recent threats
        </div>
      )}
    </div>
  );
}
