import React, { useState, useMemo } from 'react';
import type { ThreatFeedEntry, ThreatSeverity, ThreatStatus } from '../types';

interface Props {
  entries: ThreatFeedEntry[];
}

// ─── Status badge colours ────────────────────────────────────────────────────
const STATUS_STYLES: Record<ThreatStatus, { color: string }> = {
  active:        { color: '#ff0066' },
  blocked:       { color: '#ff0066' },
  investigating: { color: '#ffaa00' },
  quarantined:   { color: '#aa00ff' },
  mitigating:    { color: '#00ffff' },
  monitoring:    { color: '#00ff88' },
  mitigated:     { color: '#00ff88' },
};

// ─── Severity badge colours ──────────────────────────────────────────────────
const SEVERITY_BG: Record<ThreatSeverity, string> = {
  critical: 'rgba(255, 0, 102, 0.2)',
  high:     'rgba(255, 153, 0, 0.2)',
  medium:   'rgba(0, 191, 255, 0.2)',
  low:      'rgba(34, 197, 94, 0.2)',
};

const SEVERITY_COLOR: Record<ThreatSeverity, string> = {
  critical: '#ff0066',
  high:     '#ffaa00',
  medium:   '#00bfff',
  low:      '#00ff88',
};

// ─── Action label by status ──────────────────────────────────────────────────
const ACTION_LABEL: Record<ThreatStatus, string> = {
  active:        'Investigate',
  blocked:       'Details',
  investigating: 'Investigate',
  quarantined:   'Details',
  mitigating:    'Monitor',
  monitoring:    'Monitor',
  mitigated:     'Details',
};

const formatTime = (iso: string): string => {
  const d = new Date(iso);
  return `${d.getHours().toString().padStart(2, '0')}:${d.getMinutes().toString().padStart(2, '0')}:${d.getSeconds().toString().padStart(2, '0')}`;
};

const ThreatFeedTable: React.FC<Props> = ({ entries }) => {
  const [filter, setFilter] = useState<ThreatSeverity | 'all'>('all');

  const filtered = useMemo(() => {
    if (filter === 'all') return entries;
    return entries.filter((e) => e.severity === filter);
  }, [entries, filter]);

  // Counts for filter badges
  const counts = useMemo(() => {
    const c = { all: entries.length, critical: 0, high: 0, medium: 0 };
    entries.forEach((e) => {
      if (e.severity === 'critical') c.critical++;
      else if (e.severity === 'high') c.high++;
      else if (e.severity === 'medium') c.medium++;
    });
    return c;
  }, [entries]);

  const filterBtnStyle = (active: boolean): React.CSSProperties => ({
    background: active ? '#00ffff' : 'rgba(0, 255, 255, 0.1)',
    border: `1px solid ${active ? '#00ffff' : 'rgba(0, 255, 255, 0.3)'}`,
    color: active ? '#0a0e1a' : '#00ffff',
    padding: '8px 16px',
    borderRadius: '6px',
    cursor: 'pointer',
    fontSize: '0.9rem',
    fontWeight: active ? 600 : 400,
    transition: 'all 0.3s ease',
    fontFamily: "'Rajdhani', sans-serif",
  });

  return (
    <div style={{
      background: 'rgba(20, 30, 60, 0.6)',
      border: '1px solid rgba(42, 49, 80, 0.8)',
      borderRadius: '12px',
      padding: '20px',
      marginBottom: '30px',
      overflowX: 'auto',
    }}>
      <h3 style={{
        fontFamily: "'Rajdhani', sans-serif",
        fontSize: '1.2rem',
        color: '#e4e7f2',
        marginBottom: '16px',
      }}>
        🚨 Real-time Active Threats Feed
      </h3>

      {/* Filter buttons */}
      <div style={{ display: 'flex', gap: '10px', flexWrap: 'wrap', marginBottom: '16px' }}>
        {(['all', 'critical', 'high', 'medium'] as const).map((sev) => (
          <button
            key={sev}
            onClick={() => setFilter(sev)}
            style={filterBtnStyle(filter === sev)}
          >
            {sev.charAt(0).toUpperCase() + sev.slice(1)} ({counts[sev]})
          </button>
        ))}
      </div>

      {/* Table */}
      <table style={{ width: '100%', borderCollapse: 'collapse', minWidth: '900px' }}>
        <thead>
          <tr style={{ borderBottom: '1px solid rgba(42, 49, 80, 0.8)' }}>
            {['Time', 'Threat Type', 'Description', 'Severity', 'Source IP', 'Target', 'Status', 'Action'].map((h) => (
              <th key={h} style={{
                textAlign: 'left',
                padding: '10px 12px',
                fontSize: '0.8rem',
                color: '#6b7397',
                textTransform: 'uppercase',
                letterSpacing: '0.5px',
                fontWeight: 600,
                whiteSpace: 'nowrap',
              }}>
                {h}
              </th>
            ))}
          </tr>
        </thead>
        <tbody>
          {filtered.map((entry) => (
            <tr key={entry.id} style={{
              borderBottom: '1px solid rgba(42, 49, 80, 0.4)',
              transition: 'background 0.2s ease',
            }}
              onMouseEnter={(e) => (e.currentTarget.style.background = 'rgba(0, 255, 255, 0.04)')}
              onMouseLeave={(e) => (e.currentTarget.style.background = 'transparent')}
            >
              <td style={{ padding: '10px 12px', color: '#a0a8c5', fontFamily: "'JetBrains Mono', monospace", fontSize: '0.82rem' }}>
                {formatTime(entry.timestamp)}
              </td>
              <td style={{ padding: '10px 12px', color: '#e4e7f2', fontWeight: 600, fontSize: '0.9rem' }}>
                {entry.threatType}
              </td>
              <td style={{ padding: '10px 12px', color: '#a0a8c5', fontSize: '0.85rem', maxWidth: '260px' }}>
                {entry.description}
              </td>
              <td style={{ padding: '10px 12px' }}>
                <span style={{
                  display: 'inline-block',
                  background: SEVERITY_BG[entry.severity],
                  color: SEVERITY_COLOR[entry.severity],
                  padding: '3px 10px',
                  borderRadius: '4px',
                  fontSize: '0.8rem',
                  fontWeight: 600,
                  textTransform: 'capitalize',
                }}>
                  {entry.severity}
                </span>
              </td>
              <td style={{ padding: '10px 12px', color: '#a0a8c5', fontFamily: "'JetBrains Mono', monospace", fontSize: '0.82rem' }}>
                {entry.sourceIp}
              </td>
              <td style={{ padding: '10px 12px', color: '#a0a8c5', fontFamily: "'JetBrains Mono', monospace", fontSize: '0.82rem' }}>
                {entry.target}
              </td>
              <td style={{ padding: '10px 12px' }}>
                <span style={{
                  color: STATUS_STYLES[entry.status].color,
                  fontWeight: 600,
                  fontSize: '0.85rem',
                  textTransform: 'capitalize',
                }}>
                  {entry.status}
                </span>
              </td>
              <td style={{ padding: '10px 12px' }}>
                <button style={{
                  background: 'linear-gradient(135deg, #00ffff, #aa00ff)',
                  border: 'none',
                  color: '#fff',
                  padding: '5px 12px',
                  borderRadius: '4px',
                  cursor: 'pointer',
                  fontSize: '0.82rem',
                  fontWeight: 500,
                  transition: 'all 0.3s ease',
                  fontFamily: "'Rajdhani', sans-serif",
                }}
                  onMouseEnter={(e) => {
                    (e.target as HTMLElement).style.transform = 'translateY(-2px)';
                    (e.target as HTMLElement).style.boxShadow = '0 4px 12px rgba(0, 255, 255, 0.4)';
                  }}
                  onMouseLeave={(e) => {
                    (e.target as HTMLElement).style.transform = 'translateY(0)';
                    (e.target as HTMLElement).style.boxShadow = 'none';
                  }}
                >
                  {ACTION_LABEL[entry.status]}
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>

      {filtered.length === 0 && (
        <div style={{ textAlign: 'center', padding: '40px', color: '#6b7397' }}>
          No threats matching this filter.
        </div>
      )}
    </div>
  );
};

export default ThreatFeedTable;
