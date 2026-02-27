// components/MitreAttackDashboard.tsx
import React, { useMemo } from 'react';
import { useNavigate } from 'react-router-dom';
import { useMitreAttack } from '../hooks/useMitreAttack';
import {
  getTacticColor,
  getHeatColor,
  getHeatBorder,
  fmtCount,
} from '../mitre-attack-types';
import type { TacticNode, TechniqueNode } from '../mitre-attack-types';

interface MitreAttackDashboardProps {
  timeRange: string;
  onTimeRangeChange: (range: string) => void;
}

// ─── Severity helpers ─────────────────────────────────────────
function getSevLabel(sb: TechniqueNode['severity_breakdown']): string {
  if (!sb) return 'low';
  if (sb.critical > 0) return 'critical';
  if (sb.high     > 0) return 'high';
  if (sb.medium   > 0) return 'medium';
  return 'low';
}

function getSevColor(label: string): string {
  const map: Record<string, string> = {
    critical: '#ef4444',
    high:     '#f97316',
    medium:   '#eab308',
    low:      '#22c55e',
  };
  return map[label] ?? '#22c55e';
}

// ─── Severity Badge ───────────────────────────────────────────
function SevBadge({ label }: { label: string }) {
  const color = getSevColor(label);
  return (
    <span style={{
      fontSize: '0.72rem', fontWeight: 700,
      color, background: `${color}18`,
      border: `1px solid ${color}40`,
      padding: '2px 10px', borderRadius: 4,
      textTransform: 'capitalize' as const,
    }}>
      {label}
    </span>
  );
}

// ─── Stat Card ────────────────────────────────────────────────
function StatCard({
  title, value, sub, icon, accentColor,
}: {
  title: string; value: string | number; sub: string; icon: string; accentColor: string;
}) {
  return (
    <div style={{
      background: 'rgba(13,19,38,0.7)',
      border: `1px solid rgba(255,255,255,0.08)`,
      borderTop: `3px solid ${accentColor}`,
      borderRadius: 12,
      padding: '20px 24px',
      position: 'relative',
      overflow: 'hidden',
    }}>
      <div style={{ position: 'absolute', top: 16, right: 20, fontSize: '1.4rem', opacity: 0.25 }}>
        {icon}
      </div>
      <div style={{ fontSize: '0.65rem', fontWeight: 600, color: '#8b96a5', letterSpacing: '1.2px', textTransform: 'uppercase', marginBottom: 10 }}>
        {title}
      </div>
      <div style={{ fontSize: '2rem', fontWeight: 800, color: '#fff', fontFamily: "'JetBrains Mono',monospace", marginBottom: 8, lineHeight: 1 }}>
        {value}
      </div>
      <div style={{ fontSize: '0.75rem', color: accentColor, display: 'flex', alignItems: 'center', gap: 4 }}>
        <span>↗</span>
        <span>{sub}</span>
      </div>
    </div>
  );
}

// ─── Heatmap Cell ─────────────────────────────────────────────
function HeatCell({
  tech, maxCount, tacticColor, onClick,
}: {
  tech: TechniqueNode; maxCount: number; tacticColor: string; onClick: () => void;
}) {
  const [hov, setHov] = React.useState(false);
  const sb    = tech.severity_breakdown;
  const total = tech.count;

  return (
    <div
      onClick={onClick}
      onMouseEnter={() => setHov(true)}
      onMouseLeave={() => setHov(false)}
      title={`${tech.technique_name} — ${tech.count} events\nClick to see alerts`}
      style={{
        background: hov ? getHeatColor(tech.count * 1.3, maxCount) : getHeatColor(tech.count, maxCount),
        border: `1px solid ${hov ? tacticColor + '60' : getHeatBorder(tech.count, maxCount)}`,
        borderRadius: 5,
        padding: '7px 8px',
        cursor: 'pointer',
        transition: 'all 0.15s ease',
        transform: hov ? 'translateY(-1px)' : 'none',
        boxShadow: hov ? `0 4px 12px ${tacticColor}20` : 'none',
      }}
    >
      <div style={{ fontSize: '0.75rem', fontWeight: 600, color: hov ? '#fff' : '#c8d6e5', lineHeight: 1.3, marginBottom: 3, wordBreak: 'break-word' }}>
        {tech.technique_name}
      </div>
      <div style={{ fontSize: '0.7rem', color: '#8b96a5', display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
        <span style={{ color: tacticColor, fontFamily: "'JetBrains Mono',monospace", fontWeight: 600, fontSize: '0.62rem' }}>
          {tech.technique_id}
        </span>
        <span style={{ fontWeight: 700, color: '#fff', fontFamily: "'JetBrains Mono',monospace" }}>
          {fmtCount(tech.count)}
        </span>
      </div>
      {/* Mini severity bar */}
      {sb && total > 0 && (
        <div style={{ display: 'flex', height: 3, borderRadius: 2, overflow: 'hidden', marginTop: 5, gap: 1 }}>
          {[
            { val: sb.critical, color: '#ef4444' },
            { val: sb.high,     color: '#f97316' },
            { val: sb.medium,   color: '#eab308' },
            { val: sb.low,      color: '#22c55e' },
          ].filter(s => s.val > 0).map((s, i) => (
            <div key={i} style={{ flex: s.val / total, background: s.color, borderRadius: 2, minWidth: 2 }} />
          ))}
        </div>
      )}
    </div>
  );
}

// ─── Mini Bar Chart ───────────────────────────────────────────
function BarChart({ data, onBarClick }: {
  data: { label: string; value: number; color: string }[];
  onBarClick: (label: string) => void;
}) {
  const max = Math.max(...data.map(d => d.value), 1);
  return (
    <div style={{ display: 'flex', gap: 8, alignItems: 'flex-end', height: 120, padding: '0 4px' }}>
      {data.map((d, i) => (
        <div
          key={i}
          onClick={() => onBarClick(d.label)}
          title={`${d.label}: ${d.value}`}
          style={{ flex: 1, display: 'flex', flexDirection: 'column', alignItems: 'center', gap: 5, cursor: 'pointer' }}
        >
          <span style={{ fontSize: '0.65rem', color: '#fff', fontWeight: 700, fontFamily: "'JetBrains Mono',monospace" }}>
            {fmtCount(d.value)}
          </span>
          <div style={{
            width: '100%',
            height: `${Math.max(6, (d.value / max) * 80)}px`,
            background: d.color,
            borderRadius: '4px 4px 0 0',
            opacity: 0.85,
            transition: 'opacity 0.15s',
          }} />
          <span style={{ fontSize: '0.6rem', color: '#8b96a5', textAlign: 'center', lineHeight: 1.2, wordBreak: 'break-all' }}>
            {d.label.split(' ')[0]}
          </span>
        </div>
      ))}
    </div>
  );
}

// ─── Donut Chart (SVG) ────────────────────────────────────────
function DonutChart({ detected, total }: { detected: number; total: number }) {
  const r      = 50;
  const circ   = 2 * Math.PI * r;
  const pct    = total > 0 ? detected / total : 0;
  const dash   = pct * circ;
  const cx = 70; const cy = 70;

  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 24 }}>
      <svg width={140} height={140} viewBox="0 0 140 140">
        {/* Background circle */}
        <circle cx={cx} cy={cy} r={r} fill="none" stroke="rgba(255,255,255,0.07)" strokeWidth={18} />
        {/* Detected arc */}
        <circle
          cx={cx} cy={cy} r={r}
          fill="none"
          stroke="#06b6d4"
          strokeWidth={18}
          strokeDasharray={`${dash} ${circ - dash}`}
          strokeDashoffset={circ / 4}
          strokeLinecap="round"
          style={{ transition: 'stroke-dasharray 0.6s ease' }}
        />
        {/* Not detected arc */}
        <circle
          cx={cx} cy={cy} r={r}
          fill="none"
          stroke="rgba(239,68,68,0.35)"
          strokeWidth={18}
          strokeDasharray={`${circ - dash} ${dash}`}
          strokeDashoffset={circ / 4 - dash}
          strokeLinecap="round"
        />
        <text x={cx} y={cy - 6} textAnchor="middle" fill="#fff" fontSize={18} fontWeight={800} fontFamily="'JetBrains Mono',monospace">
          {Math.round(pct * 100)}%
        </text>
        <text x={cx} y={cy + 12} textAnchor="middle" fill="#8b96a5" fontSize={9}>
          detected
        </text>
      </svg>
      <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <div style={{ width: 10, height: 10, borderRadius: 2, background: '#06b6d4' }} />
          <span style={{ fontSize: '0.78rem', color: '#c8d6e5' }}>Detected</span>
          <span style={{ marginLeft: 'auto', fontWeight: 700, color: '#06b6d4', fontFamily: "'JetBrains Mono',monospace", fontSize: '0.78rem' }}>
            {detected}
          </span>
        </div>
        <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
          <div style={{ width: 10, height: 10, borderRadius: 2, background: 'rgba(239,68,68,0.4)' }} />
          <span style={{ fontSize: '0.78rem', color: '#c8d6e5' }}>Not Detected</span>
          <span style={{ marginLeft: 'auto', fontWeight: 700, color: '#ef4444', fontFamily: "'JetBrains Mono',monospace", fontSize: '0.78rem', opacity: 0.7 }}>
            {total - detected}
          </span>
        </div>
      </div>
    </div>
  );
}

// ─── Active Mitigation Card ───────────────────────────────────
function MitigationCard({
  icon, title, desc, status, coverage, techniqueIds,
}: {
  icon: string; title: string; desc: string;
  status: 'ACTIVE' | 'PENDING';
  coverage: number;
  techniqueIds: string[];
}) {
  const statusColor = status === 'ACTIVE' ? '#22c55e' : '#eab308';
  return (
    <div style={{
      background: 'rgba(13,19,38,0.7)',
      border: '1px solid rgba(255,255,255,0.08)',
      borderRadius: 12,
      padding: '18px 20px',
    }}>
      <div style={{ display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between', marginBottom: 10 }}>
        <span style={{ fontSize: '1.4rem' }}>{icon}</span>
        <span style={{
          fontSize: '0.65rem', fontWeight: 700, color: statusColor,
          background: `${statusColor}18`, border: `1px solid ${statusColor}40`,
          padding: '2px 8px', borderRadius: 4, letterSpacing: '0.5px',
        }}>
          {status}
        </span>
      </div>
      <div style={{ fontSize: '0.88rem', fontWeight: 700, color: '#c8d6e5', marginBottom: 6 }}>{title}</div>
      <div style={{ fontSize: '0.76rem', color: '#8b96a5', lineHeight: 1.5, marginBottom: 14 }}>{desc}</div>
      {/* Coverage bar */}
      <div style={{ marginBottom: 10 }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 4 }}>
          <span style={{ fontSize: '0.65rem', color: '#8b96a5', letterSpacing: '0.5px' }}>Coverage</span>
          <span style={{ fontSize: '0.72rem', fontWeight: 700, color: statusColor, fontFamily: "'JetBrains Mono',monospace" }}>{coverage}%</span>
        </div>
        <div style={{ height: 4, background: 'rgba(255,255,255,0.07)', borderRadius: 2, overflow: 'hidden' }}>
          <div style={{ width: `${coverage}%`, height: '100%', background: statusColor, borderRadius: 2, transition: 'width 0.6s ease' }} />
        </div>
      </div>
      {/* Technique IDs */}
      <div style={{ display: 'flex', gap: 5, flexWrap: 'wrap' }}>
        {techniqueIds.map(id => (
          <span key={id} style={{
            fontSize: '0.62rem', fontWeight: 700, color: '#8b96a5',
            background: 'rgba(255,255,255,0.06)', border: '1px solid rgba(255,255,255,0.1)',
            padding: '1px 7px', borderRadius: 4, fontFamily: "'JetBrains Mono',monospace",
          }}>
            {id}
          </span>
        ))}
      </div>
    </div>
  );
}

// ─── Skeleton loader ──────────────────────────────────────────
function Skeleton({ w = '100%', h = 14, mb = 0 }: { w?: string | number; h?: number; mb?: number }) {
  return (
    <div style={{
      width: w, height: h, borderRadius: 4, marginBottom: mb,
      background: 'rgba(255,255,255,0.06)',
      animation: 'ma-shimmer 1.5s infinite',
      backgroundImage: 'linear-gradient(90deg,rgba(255,255,255,0.04) 25%,rgba(255,255,255,0.1) 50%,rgba(255,255,255,0.04) 75%)',
      backgroundSize: '400px 100%',
    }} />
  );
}

// ─── Derive stats ─────────────────────────────────────────────
function deriveStats(tactics: TacticNode[], totalHits: number) {
  let detectedTechniques = 0;
  let mitigationsApplied = 0;
  for (const tactic of tactics) {
    detectedTechniques += tactic.techniques.length;
    for (const tech of tactic.techniques) {
      mitigationsApplied += tech.severity_breakdown?.critical ?? 0;
    }
  }
  const activeTactics        = tactics.length;
  const coveragePercent      = activeTactics > 0 ? Math.round((activeTactics / 14) * 100) : 0;
  const effectivenessPercent = totalHits > 0 && mitigationsApplied > 0
    ? Math.min(100, Math.round((mitigationsApplied / totalHits) * 100)) : 0;
  return { detectedTechniques, activeTactics, mappedAlerts: totalHits, mitigationsApplied, coveragePercent, effectivenessPercent };
}

function flattenTechniques(tactics: TacticNode[]) {
  return tactics.flatMap(tactic =>
    tactic.techniques.map(tech => ({
      techniqueId:   tech.technique_id,
      techniqueName: tech.technique_name,
      tactic:        tactic.tactic_name,
      tacticId:      tactic.tactic_id,
      detections:    tech.count,
      sevLabel:      getSevLabel(tech.severity_breakdown),
      critical:      tech.severity_breakdown?.critical ?? 0,
      high:          tech.severity_breakdown?.high     ?? 0,
      medium:        tech.severity_breakdown?.medium   ?? 0,
      low:           tech.severity_breakdown?.low      ?? 0,
      sources:       tech.sources ?? [],
    }))
  ).sort((a, b) => b.detections - a.detections);
}

// ─── Main component ───────────────────────────────────────────
export const MitreAttackDashboard: React.FC<MitreAttackDashboardProps> = ({
  timeRange,
  onTimeRangeChange,
}) => {
  const { data, loading, error } = useMitreAttack(timeRange);
  const navigate = useNavigate();

  const tactics   = data?.tactics    ?? [];
  const totalHits = data?.total_hits ?? 0;
  const timeline  = data?.timeline   ?? [];

  const stats     = useMemo(() => deriveStats(tactics, totalHits), [tactics, totalHits]);
  const flatTechs = useMemo(() => flattenTechniques(tactics),      [tactics]);

  const maxCount = useMemo(() => {
    let m = 0;
    for (const t of tactics) for (const tech of t.techniques) if (tech.count > m) m = tech.count;
    return m;
  }, [tactics]);

  // Top 10 for bar chart
  const top10 = useMemo(() => flatTechs.slice(0, 8).map(t => ({
    label: t.techniqueName,
    value: t.detections,
    color: getTacticColor(t.tactic),
  })), [flatTechs]);

  const handleTechClick = (techniqueId: string) => {
    navigate(`/threats/mitre-attack?technique_id=${techniqueId}&time_range=${timeRange}`);
  };

  const TOTAL_ATT_CK_TECHNIQUES = 200; // approximate
  const detectedCount = flatTechs.length;

  return (
    <>
      <style>{`
        @keyframes ma-shimmer {
          0%   { background-position: -400px 0 }
          100% { background-position:  400px 0 }
        }
      `}</style>

      <div className="det-wrap">

        {/* ══════════════════════════════════════════════════════
            HEADER
        ══════════════════════════════════════════════════════ */}
        <div style={{ marginBottom: 24 }}>
          <h2 style={{
            fontSize: '1.6rem', fontWeight: 800, color: '#ef4444',
            fontFamily: "'Rajdhani',sans-serif", margin: 0, marginBottom: 4,
          }}>
            MITRE ATT&amp;CK Framework
          </h2>
          <p style={{ color: '#8b96a5', fontSize: '0.85rem', margin: 0, marginBottom: 10 }}>
            Adversarial tactics and techniques mapping based on real-world observations
          </p>
          {data && (
            <span style={{
              fontSize: '0.72rem', color: '#22c55e',
              background: 'rgba(34,197,94,0.1)', border: '1px solid rgba(34,197,94,0.25)',
              padding: '3px 12px', borderRadius: 20,
              display: 'inline-flex', alignItems: 'center', gap: 5,
            }}>
              ⏱ Last Update: {new Date().toLocaleString('id-ID', { day:'2-digit', month:'short', year:'numeric', hour:'2-digit', minute:'2-digit', second:'2-digit' })}
            </span>
          )}
        </div>

        {/* ── Time range buttons ── */}
        <div style={{ display: 'flex', gap: 6, marginBottom: 24 }}>
          {['1h', '6h', '24h', '7d', '30d'].map(r => (
            <button
              key={r}
              onClick={() => onTimeRangeChange(r)}
              style={{
                padding: '6px 16px', borderRadius: 6, cursor: 'pointer', fontSize: '0.8rem', fontWeight: 600,
                background: timeRange === r ? '#ef4444' : 'rgba(255,255,255,0.06)',
                border: timeRange === r ? '1px solid #ef4444' : '1px solid rgba(255,255,255,0.1)',
                color: timeRange === r ? '#fff' : '#8b96a5',
                transition: 'all 0.15s',
              }}
            >
              {r}
            </button>
          ))}
        </div>

        {/* ── Error ── */}
        {error && (
          <div style={{
            padding: '14px 20px', marginBottom: 20, borderRadius: 8,
            background: 'rgba(239,68,68,0.1)', border: '1px solid rgba(239,68,68,0.3)',
            color: '#ef4444', fontSize: '0.85rem',
          }}>
            ⚠ Failed to load MITRE ATT&amp;CK data: {error}
          </div>
        )}

        {/* ══════════════════════════════════════════════════════
            STAT CARDS
        ══════════════════════════════════════════════════════ */}
        <div style={{ display: 'grid', gridTemplateColumns: 'repeat(4, 1fr)', gap: 16, marginBottom: 24 }}>
          {loading ? Array.from({ length: 4 }).map((_, i) => (
            <div key={i} style={{ background: 'rgba(13,19,38,0.7)', border: '1px solid rgba(255,255,255,0.08)', borderRadius: 12, padding: '20px 24px' }}>
              <Skeleton w="60%" h={10} mb={12} />
              <Skeleton w="40%" h={32} mb={10} />
              <Skeleton w="70%" h={10} />
            </div>
          )) : (
            <>
              <StatCard title="Detected Techniques" value={stats.detectedTechniques} sub={`Across ${stats.activeTactics} tactics`}    icon="🎯" accentColor="#ef4444" />
              <StatCard title="Active Tactics"       value={stats.activeTactics}       sub="Out of 14 total"                           icon="⚔️" accentColor="#f97316" />
              <StatCard title="Mapped Alerts"        value={fmtCount(stats.mappedAlerts)} sub={`${stats.coveragePercent}% coverage`}   icon="🔗" accentColor="#06b6d4" />
              <StatCard title="Mitigations Applied"  value={fmtCount(stats.mitigationsApplied)} sub={`${stats.effectivenessPercent}% effectiveness`} icon="🛡️" accentColor="#22c55e" />
            </>
          )}
        </div>

        {/* ══════════════════════════════════════════════════════
            ATT&CK TACTICS HEATMAP
        ══════════════════════════════════════════════════════ */}
        <div style={{
          background: 'rgba(13,19,38,0.7)', border: '1px solid rgba(255,255,255,0.08)',
          borderRadius: 12, padding: '20px 24px', marginBottom: 20,
        }}>
          <div style={{ fontSize: '0.75rem', fontWeight: 700, color: '#8b96a5', letterSpacing: '1px', textTransform: 'uppercase', marginBottom: 4 }}>
            🔥 ATT&amp;CK Tactics Heatmap ({timeRange === '7d' ? 'Last 7 Days' : timeRange === '24h' ? 'Last 24h' : `Last ${timeRange}`})
          </div>
          <div style={{ fontSize: '0.78rem', color: '#8b96a5', marginBottom: 18 }}>
            Showing observed adversarial tactics and techniques in your environment
          </div>

          {loading ? (
            <div style={{ display: 'flex', gap: 10, overflowX: 'auto' }}>
              {Array.from({ length: 6 }).map((_, i) => (
                <div key={i} style={{ minWidth: 160, flexShrink: 0 }}>
                  <Skeleton h={56} mb={8} />
                  {Array.from({ length: 3 }).map((_, j) => <Skeleton key={j} h={60} mb={4} />)}
                </div>
              ))}
            </div>
          ) : tactics.length === 0 ? (
            <div style={{ padding: '40px', textAlign: 'center', color: '#8b96a5', fontSize: '0.85rem' }}>
              No MITRE ATT&amp;CK data found in the selected time range
            </div>
          ) : (
            <>
              <div style={{ overflowX: 'auto', paddingBottom: 8 }}>
                <table style={{ borderCollapse: 'separate', borderSpacing: '4px 0', minWidth: 'max-content' }}>
                  <thead>
                    <tr>
                      {tactics.map(tactic => {
                        const color = getTacticColor(tactic.tactic_name);
                        return (
                          <th key={tactic.tactic_id} style={{
                            padding: '10px 12px',
                            borderTop: `3px solid ${color}`,
                            background: `${color}12`,
                            border: `1px solid ${color}30`,
                            borderRadius: '6px 6px 0 0',
                            minWidth: 150,
                            textAlign: 'left',
                          }}>
                            <div style={{ fontSize: '0.72rem', fontWeight: 700, color, textTransform: 'uppercase', letterSpacing: '0.3px', marginBottom: 2 }}>
                              {tactic.tactic_name}
                            </div>
                            <div style={{ fontSize: '0.6rem', color: `${color}80`, fontFamily: "'JetBrains Mono',monospace", marginBottom: 2 }}>
                              {tactic.tactic_id}
                            </div>
                            <div style={{ fontSize: '0.68rem', color: '#fff', fontWeight: 700, fontFamily: "'JetBrains Mono',monospace" }}>
                              {fmtCount(tactic.total_count)} events
                            </div>
                          </th>
                        );
                      })}
                    </tr>
                  </thead>
                  <tbody>
                    {Array.from({ length: Math.max(...tactics.map(t => Math.min(t.techniques.length, 5))) }).map((_, rowIdx) => (
                      <tr key={rowIdx}>
                        {tactics.map(tactic => {
                          const tech = tactic.techniques[rowIdx];
                          const color = getTacticColor(tactic.tactic_name);
                          return (
                            <td key={tactic.tactic_id} style={{ verticalAlign: 'top', padding: '3px 0' }}>
                              {tech ? (
                                <HeatCell
                                  tech={tech}
                                  maxCount={maxCount}
                                  tacticColor={color}
                                  onClick={() => handleTechClick(tech.technique_id)}
                                />
                              ) : null}
                            </td>
                          );
                        })}
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>

              {/* Legend */}
              <div style={{ marginTop: 14, display: 'flex', gap: 14, alignItems: 'center', fontSize: '0.68rem', color: '#8b96a5' }}>
                <span>Detection Intensity:</span>
                {[
                  { label: 'Low (1-25)',      bg: 'rgba(239,68,68,0.08)', b: 'rgba(239,68,68,0.20)' },
                  { label: 'Medium (26-50)',  bg: 'rgba(239,68,68,0.16)', b: 'rgba(239,68,68,0.35)' },
                  { label: 'High (51-75)',    bg: 'rgba(239,68,68,0.28)', b: 'rgba(239,68,68,0.50)' },
                  { label: 'Critical (76+)', bg: 'rgba(239,68,68,0.45)', b: 'rgba(239,68,68,0.75)' },
                ].map(s => (
                  <div key={s.label} style={{ display: 'flex', alignItems: 'center', gap: 5 }}>
                    <div style={{ width: 12, height: 12, borderRadius: 2, background: s.bg, border: `1px solid ${s.b}` }} />
                    <span>{s.label}</span>
                  </div>
                ))}
              </div>
            </>
          )}
        </div>

        {/* ══════════════════════════════════════════════════════
            ROW: Bar Chart + Donut Chart
        ══════════════════════════════════════════════════════ */}
        <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 20, marginBottom: 20 }}>

          {/* Top Detected Techniques (bar chart) */}
          <div style={{
            background: 'rgba(13,19,38,0.7)', border: '1px solid rgba(255,255,255,0.08)',
            borderRadius: 12, padding: '20px 24px',
          }}>
            <div style={{ fontSize: '0.75rem', fontWeight: 700, color: '#8b96a5', letterSpacing: '1px', textTransform: 'uppercase', marginBottom: 16 }}>
              📊 Top 10 Detected Techniques
            </div>
            {loading ? (
              <div style={{ display: 'flex', gap: 6, alignItems: 'flex-end', height: 120 }}>
                {Array.from({ length: 8 }).map((_, i) => (
                  <div key={i} style={{ flex: 1, height: `${40 + i * 10}px`, background: 'rgba(255,255,255,0.06)', borderRadius: '4px 4px 0 0' }} />
                ))}
              </div>
            ) : top10.length === 0 ? (
              <div style={{ color: '#8b96a5', fontSize: '0.82rem', padding: '20px 0' }}>No data</div>
            ) : (
              <BarChart
                data={top10}
                onBarClick={label => {
                  const t = flatTechs.find(f => f.techniqueName === label);
                  if (t) handleTechClick(t.techniqueId);
                }}
              />
            )}
          </div>

          {/* Technique Trend donut */}
          <div style={{
            background: 'rgba(13,19,38,0.7)', border: '1px solid rgba(255,255,255,0.08)',
            borderRadius: 12, padding: '20px 24px',
          }}>
            <div style={{ fontSize: '0.75rem', fontWeight: 700, color: '#8b96a5', letterSpacing: '1px', textTransform: 'uppercase', marginBottom: 16 }}>
              🍩 Technique Trend ({timeRange === '7d' ? '7 Days' : timeRange})
            </div>
            {loading ? (
              <div style={{ display: 'flex', alignItems: 'center', gap: 20 }}>
                <div style={{ width: 140, height: 140, borderRadius: '50%', background: 'rgba(255,255,255,0.06)' }} />
                <div style={{ flex: 1 }}>
                  <Skeleton w="80%" h={12} mb={12} />
                  <Skeleton w="60%" h={12} />
                </div>
              </div>
            ) : (
              <DonutChart detected={detectedCount} total={TOTAL_ATT_CK_TECHNIQUES} />
            )}
          </div>
        </div>

        {/* ══════════════════════════════════════════════════════
            DETECTED TECHNIQUES — DETAILED VIEW
        ══════════════════════════════════════════════════════ */}
        <div style={{
          background: 'rgba(13,19,38,0.7)', border: '1px solid rgba(255,255,255,0.08)',
          borderRadius: 12, padding: '20px 24px', marginBottom: 20,
        }}>
          <div style={{ fontSize: '0.75rem', fontWeight: 700, color: '#8b96a5', letterSpacing: '1px', textTransform: 'uppercase', marginBottom: 16 }}>
            🎯 Detected Techniques — Detailed View
          </div>

          {loading ? (
            <div>
              {Array.from({ length: 5 }).map((_, i) => <Skeleton key={i} h={40} mb={4} />)}
            </div>
          ) : flatTechs.length === 0 ? (
            <div style={{ textAlign: 'center', color: '#8b96a5', padding: '30px', fontSize: '0.85rem' }}>No technique data</div>
          ) : (
            <div style={{ overflowX: 'auto' }}>
              <table style={{ width: '100%', borderCollapse: 'collapse' }}>
                <thead>
                  <tr>
                    {['Technique ID', 'Technique Name', 'Tactic', 'Detections', 'Severity', 'Mitigation Status', 'Action'].map(h => (
                      <th key={h} style={{
                        padding: '10px 14px', textAlign: 'left',
                        fontSize: '0.65rem', fontWeight: 600, letterSpacing: '1.2px',
                        color: '#8b96a5', textTransform: 'uppercase',
                        borderBottom: '1px solid rgba(255,255,255,0.06)',
                        whiteSpace: 'nowrap',
                      }}>{h}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {flatTechs.map((tech, idx) => {
                    const mitStatus = tech.critical > 0 ? { label: 'Active Defense', color: '#22c55e' }
                      : tech.high > 0 ? { label: 'Investigating', color: '#eab308' }
                      : { label: 'Monitoring', color: '#3b82f6' };
                    return (
                      <tr
                        key={idx}
                        style={{ borderBottom: '1px solid rgba(255,255,255,0.04)', cursor: 'pointer', transition: 'background 0.1s' }}
                        onMouseEnter={e => (e.currentTarget.style.background = 'rgba(255,255,255,0.03)')}
                        onMouseLeave={e => (e.currentTarget.style.background = 'transparent')}
                      >
                        <td style={{ padding: '12px 14px', fontFamily: "'JetBrains Mono',monospace", fontSize: '0.78rem', color: '#6366f1', fontWeight: 600 }}>
                          {tech.techniqueId}
                        </td>
                        <td style={{ padding: '12px 14px', fontSize: '0.82rem', color: '#c8d6e5' }}>
                          {tech.techniqueName}
                        </td>
                        <td style={{ padding: '12px 14px', fontSize: '0.8rem', color: getTacticColor(tech.tactic), fontWeight: 600 }}>
                          {tech.tactic}
                        </td>
                        <td style={{ padding: '12px 14px', fontWeight: 700, color: '#fff', fontFamily: "'JetBrains Mono',monospace", fontSize: '0.85rem' }}>
                          {fmtCount(tech.detections)}
                        </td>
                        <td style={{ padding: '12px 14px' }}>
                          <SevBadge label={tech.sevLabel} />
                        </td>
                        <td style={{ padding: '12px 14px' }}>
                          <span style={{
                            fontSize: '0.72rem', fontWeight: 700,
                            color: mitStatus.color, background: `${mitStatus.color}18`,
                            border: `1px solid ${mitStatus.color}40`,
                            padding: '2px 10px', borderRadius: 4,
                          }}>
                            {mitStatus.label}
                          </span>
                        </td>
                        <td style={{ padding: '12px 14px' }}>
                          <button
                            onClick={() => handleTechClick(tech.techniqueId)}
                            style={{
                              fontSize: '0.73rem', padding: '4px 12px', borderRadius: 5, cursor: 'pointer',
                              background: 'rgba(99,102,241,0.15)', border: '1px solid rgba(99,102,241,0.35)',
                              color: '#818cf8', fontWeight: 600, transition: 'all 0.15s',
                            }}
                          >
                            Details →
                          </button>
                        </td>
                      </tr>
                    );
                  })}
                </tbody>
              </table>
            </div>
          )}
        </div>

        {/* ══════════════════════════════════════════════════════
            ACTIVE MITIGATIONS
        ══════════════════════════════════════════════════════ */}
        <div style={{
          background: 'rgba(13,19,38,0.7)', border: '1px solid rgba(255,255,255,0.08)',
          borderRadius: 12, padding: '20px 24px', marginBottom: 20,
        }}>
          <div style={{ fontSize: '0.75rem', fontWeight: 700, color: '#8b96a5', letterSpacing: '1px', textTransform: 'uppercase', marginBottom: 16 }}>
            🛡️ Active Mitigations
          </div>
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill, minmax(260px, 1fr))', gap: 16 }}>
            <MitigationCard
              icon="🔒"
              title="Multi-Factor Authentication"
              desc="Implemented MFA across all critical systems to prevent credential-based attacks."
              status="ACTIVE"
              coverage={94}
              techniqueIds={['T1110', 'T1078', 'T1003']}
            />
            <MitigationCard
              icon="📧"
              title="Email Security Gateway"
              desc="Advanced email filtering and sandboxing to detect and block phishing attempts."
              status="ACTIVE"
              coverage={98}
              techniqueIds={['T1566', 'T1204']}
            />
            <MitigationCard
              icon="🔍"
              title="EDR Solution"
              desc="Endpoint Detection and Response deployed to detect and prevent malicious activities."
              status="ACTIVE"
              coverage={87}
              techniqueIds={['T1078', 'T1027', 'T1055']}
            />
            <MitigationCard
              icon="📋"
              title="Application Whitelisting"
              desc="Restricting execution to approved applications only. Currently in pilot phase."
              status="PENDING"
              coverage={45}
              techniqueIds={['T1059', 'T1106']}
            />
          </div>
        </div>

        {/* ══════════════════════════════════════════════════════
            DETECTION TIMELINE (sparkline)
        ══════════════════════════════════════════════════════ */}
        {timeline.length > 0 && (
          <div style={{
            background: 'rgba(13,19,38,0.7)', border: '1px solid rgba(255,255,255,0.08)',
            borderRadius: 12, padding: '20px 24px',
          }}>
            <div style={{ fontSize: '0.75rem', fontWeight: 700, color: '#8b96a5', letterSpacing: '1px', textTransform: 'uppercase', marginBottom: 16 }}>
              📈 Detection Timeline
            </div>
            <div style={{ display: 'flex', gap: 3, alignItems: 'flex-end', height: 70 }}>
              {(() => {
                const maxVal = Math.max(...timeline.map(p => p.count), 1);
                return timeline.map((point, i) => (
                  <div
                    key={i}
                    title={`${point.timestamp}: ${fmtCount(point.count)} events`}
                    style={{
                      flex: 1, minWidth: 4,
                      height: `${Math.max(6, (point.count / maxVal) * 100)}%`,
                      background: 'linear-gradient(180deg, #6366f1, #4f46e580)',
                      borderRadius: '3px 3px 0 0',
                      cursor: 'default',
                    }}
                  />
                ));
              })()}
            </div>
          </div>
        )}

      </div>
    </>
  );
};