import React from 'react';
import type { ThreatActor, AttackVector, ThreatStatus, ThreatSeverity } from '../types';

interface Props {
  actors: ThreatActor[];
  vectors: AttackVector[];
}

// ─── Shared helpers ──────────────────────────────────────────────────────────

const STATUS_COLOR: Record<ThreatStatus, string> = {
  active:        '#ff0066',
  blocked:       '#ff0066',
  investigating: '#ffaa00',
  quarantined:   '#aa00ff',
  mitigating:    '#00ffff',
  monitoring:    '#00ff88',
  mitigated:     '#00ff88',
};

const scoreToSeverity = (score: number): ThreatSeverity => {
  if (score >= 90) return 'critical';
  if (score >= 70) return 'high';
  return 'medium';
};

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

// Country-code → flag emoji mapping (covers prototype data)
const FLAG_MAP: Record<string, string> = {
  RU: '🇷🇺', CN: '🇨🇳', KP: '🇰🇵', VN: '🇻🇳', US: '🇺🇸',
  BR: '🇧🇷', IN: '🇮🇳', IR: '🇮🇷', NG: '🇳🇬', RO: '🇷🇴',
};

const getFlag = (code: string): string => FLAG_MAP[code.toUpperCase()] || '🌐';

// ─── Shared card / table style ───────────────────────────────────────────────
const cardStyle: React.CSSProperties = {
  background: 'rgba(20, 30, 60, 0.6)',
  border: '1px solid rgba(42, 49, 80, 0.8)',
  borderRadius: '12px',
  padding: '20px',
  overflowX: 'auto',
};

const titleStyle: React.CSSProperties = {
  fontFamily: "'Rajdhani', sans-serif",
  fontSize: '1.2rem',
  color: '#e4e7f2',
  marginBottom: '16px',
};

const thStyle: React.CSSProperties = {
  textAlign: 'left' as const,
  padding: '10px 12px',
  fontSize: '0.8rem',
  color: '#6b7397',
  textTransform: 'uppercase' as const,
  letterSpacing: '0.5px',
  fontWeight: 600,
  whiteSpace: 'nowrap' as const,
  borderBottom: '1px solid rgba(42, 49, 80, 0.8)',
};

const tdBase: React.CSSProperties = {
  padding: '10px 12px',
  color: '#a0a8c5',
  fontSize: '0.88rem',
  borderBottom: '1px solid rgba(42, 49, 80, 0.4)',
};

// ─── Component ───────────────────────────────────────────────────────────────

const ThreatActorsTables: React.FC<Props> = ({ actors, vectors }) => {
  return (
    <div style={{
      display: 'grid',
      gridTemplateColumns: 'repeat(auto-fit, minmax(420px, 1fr))',
      gap: '20px',
      marginBottom: '30px',
    }}>
      {/* ── Top Threat Actors ─────────────────────────────────────────── */}
      <div style={cardStyle}>
        <h3 style={titleStyle}>👤 Top Threat Actors (Last 24h)</h3>
        <table style={{ width: '100%', borderCollapse: 'collapse' }}>
          <thead>
            <tr>
              {['Rank', 'IP Address', 'Country', 'Attacks', 'Threat Score', 'Status'].map((h) => (
                <th key={h} style={thStyle}>{h}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {actors.map((actor) => {
              const sev = scoreToSeverity(actor.threatScore);
              return (
                <tr key={actor.ipAddress}
                  onMouseEnter={(e) => (e.currentTarget.style.background = 'rgba(0, 255, 255, 0.04)')}
                  onMouseLeave={(e) => (e.currentTarget.style.background = 'transparent')}
                >
                  <td style={{ ...tdBase, color: '#00ffff', fontWeight: 700, fontFamily: "'JetBrains Mono', monospace" }}>
                    {actor.rank}
                  </td>
                  <td style={{ ...tdBase, fontFamily: "'JetBrains Mono', monospace", fontSize: '0.82rem' }}>
                    {actor.ipAddress}
                  </td>
                  <td style={tdBase}>
                    {getFlag(actor.countryCode)} {actor.country}
                  </td>
                  <td style={{ ...tdBase, color: '#e4e7f2', fontWeight: 600 }}>
                    {actor.attacks.toLocaleString()}
                  </td>
                  <td style={{ padding: '10px 12px', borderBottom: '1px solid rgba(42, 49, 80, 0.4)' }}>
                    <span style={{
                      display: 'inline-block',
                      background: SEVERITY_BG[sev],
                      color: SEVERITY_COLOR[sev],
                      padding: '3px 10px',
                      borderRadius: '4px',
                      fontSize: '0.8rem',
                      fontWeight: 600,
                      fontFamily: "'JetBrains Mono', monospace",
                    }}>
                      {actor.threatScore}/100
                    </span>
                  </td>
                  <td style={{ ...tdBase }}>
                    <span style={{
                      color: STATUS_COLOR[actor.status],
                      fontWeight: 600,
                      textTransform: 'capitalize',
                    }}>
                      {actor.status}
                    </span>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
        {actors.length === 0 && (
          <div style={{ textAlign: 'center', padding: '30px', color: '#6b7397' }}>No threat actors detected.</div>
        )}
      </div>

      {/* ── Attack Vectors ────────────────────────────────────────────── */}
      <div style={cardStyle}>
        <h3 style={titleStyle}>🎯 Attack Vectors</h3>
        <table style={{ width: '100%', borderCollapse: 'collapse' }}>
          <thead>
            <tr>
              {['Attack Type', 'Count', 'Percentage', 'Trend'].map((h) => (
                <th key={h} style={thStyle}>{h}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {vectors.map((vec) => {
              const isUp = vec.trendDelta > 0;
              return (
                <tr key={vec.attackType}
                  onMouseEnter={(e) => (e.currentTarget.style.background = 'rgba(0, 255, 255, 0.04)')}
                  onMouseLeave={(e) => (e.currentTarget.style.background = 'transparent')}
                >
                  <td style={{ ...tdBase, color: '#e4e7f2', fontWeight: 600 }}>
                    {vec.attackType}
                  </td>
                  <td style={{ ...tdBase, fontFamily: "'JetBrains Mono', monospace" }}>
                    {vec.count.toLocaleString()}
                  </td>
                  <td style={{ ...tdBase }}>
                    {vec.percentage.toFixed(1)}%
                  </td>
                  <td style={{ ...tdBase }}>
                    <span style={{
                      display: 'flex',
                      alignItems: 'center',
                      gap: '4px',
                      color: isUp ? '#f87171' : '#4ade80',
                      fontWeight: 600,
                      fontSize: '0.85rem',
                    }}>
                      <span>{isUp ? '↗️' : '↘️'}</span>
                      <span>{isUp ? '+' : ''}{vec.trendDelta}%</span>
                    </span>
                  </td>
                </tr>
              );
            })}
          </tbody>
        </table>
        {vectors.length === 0 && (
          <div style={{ textAlign: 'center', padding: '30px', color: '#6b7397' }}>No attack vectors detected.</div>
        )}
      </div>
    </div>
  );
};

export default ThreatActorsTables;
