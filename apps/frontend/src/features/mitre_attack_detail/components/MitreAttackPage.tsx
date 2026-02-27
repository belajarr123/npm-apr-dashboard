// features/mitre_attack_detail/components/MitreAttackPage.tsx
// Full-page Technique Detail — sesuai desain Image 2
import { useState, useMemo } from 'react';
import { useNavigate, useSearchParams } from 'react-router-dom';
import { useMitreAlerts } from '../hooks/useMitreAttack';
import type { SeverityLabel } from '../types';
import { fmtCount, formatTs, getTacticColor } from '../types';

// ─── Helpers ──────────────────────────────────────────────────
function getSevColor(label: string): string {
  const map: Record<string, string> = {
    critical: '#ef4444',
    high:     '#f97316',
    medium:   '#eab308',
    low:      '#22c55e',
    info:     '#6366f1',
  };
  return map[label?.toLowerCase()] ?? '#6366f1';
}

function getActionClass(action?: string): string {
  switch (action?.toLowerCase()) {
    case 'blocked':     return 'b-block';
    case 'quarantined': return 'b-quar';
    case 'allowed':     return 'b-allow';
    default:            return 'b-mon';
  }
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
      textTransform: 'capitalize',
    }}>
      {label}
    </span>
  );
}

// ─── Status Badge ─────────────────────────────────────────────
function StatusBadge({ status }: { status: string }) {
  const map: Record<string, { color: string; label: string }> = {
    blocked:      { color: '#ef4444', label: 'Blocked'      },
    quarantined:  { color: '#a78bfa', label: 'Quarantined'  },
    monitoring:   { color: '#3b82f6', label: 'Monitoring'   },
    investigating:{ color: '#eab308', label: 'Investigating' },
    allowed:      { color: '#22c55e', label: 'Allowed'      },
  };
  const s = map[status?.toLowerCase()] ?? { color: '#6366f1', label: status };
  return (
    <span style={{
      fontSize: '0.72rem', fontWeight: 700,
      color: s.color, background: `${s.color}18`,
      border: `1px solid ${s.color}40`,
      padding: '2px 10px', borderRadius: 4,
    }}>
      {s.label}
    </span>
  );
}

// ─── Detection Coverage Bar ───────────────────────────────────
function CoverageBar({ label, pct, color }: { label: string; pct: number; color: string }) {
  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 12, marginBottom: 10 }}>
      <span style={{ width: 110, fontSize: '0.78rem', color: '#94a3b8', flexShrink: 0 }}>{label}</span>
      <div style={{ flex: 1, height: 5, background: 'rgba(255,255,255,0.07)', borderRadius: 3, overflow: 'hidden' }}>
        <div style={{ width: `${pct}%`, height: '100%', background: color, borderRadius: 3, transition: 'width 0.6s ease' }} />
      </div>
      <span style={{ width: 36, textAlign: 'right', fontSize: '0.78rem', fontWeight: 700, color, fontFamily: "'JetBrains Mono',monospace" }}>
        {pct}%
      </span>
    </div>
  );
}

// ─── Main Page ────────────────────────────────────────────────
export default function MitreAttackPage() {
  const navigate = useNavigate();
  const [searchParams] = useSearchParams();
  const [page, setPage] = useState(1);

  const techniqueId = searchParams.get('technique_id') ?? '';
  const timeRange   = searchParams.get('time_range')   ?? '24h';

  const { data, isFetching, isError } = useMitreAlerts(
    { technique_id: techniqueId, time_range: timeRange, page, page_size: 20 },
    !!techniqueId,
  );

  const alerts      = data?.alerts      ?? [];
  const total       = data?.total       ?? 0;
  const totalPages  = data?.total_pages ?? 1;
  const tookMs      = data?.took_ms     ?? 0;
  const techName    = data?.technique_name ?? techniqueId;
  const tacticName  = data?.tactic_name    ?? '';
  const tacticId    = data?.tactic_id      ?? '';
  const tacticColor = getTacticColor(tacticName);

  // ── Derived stats dari alerts ──────────────────────────────
  const stats = useMemo(() => {
    const sevCount = { critical: 0, high: 0, medium: 0, low: 0, info: 0 };
    const srcIpMap: Record<string, { count: number; dest: string; action: string }> = {};
    const srcCoverage: Record<string, number> = {};

    for (const a of alerts) {
      const lbl = a.severity_label?.toLowerCase() as SeverityLabel;
      if (lbl in sevCount) (sevCount as any)[lbl]++;

      // top src IPs
      if (a.src_ip) {
        if (!srcIpMap[a.src_ip]) srcIpMap[a.src_ip] = { count: 0, dest: a.dest_ip, action: a.action ?? '' };
        srcIpMap[a.src_ip].count++;
      }

      // source coverage
      if (a.source) {
        srcCoverage[a.source] = (srcCoverage[a.source] ?? 0) + 1;
      }
    }

    const topHosts = Object.entries(srcIpMap)
      .sort((a, b) => b[1].count - a[1].count)
      .slice(0, 5)
      .map(([ip, d]) => ({ ip, ...d }));

    const maxCov = Math.max(...Object.values(srcCoverage), 1);
    const coveragePct = Object.entries(srcCoverage).map(([src, cnt]) => ({
      src, pct: Math.round((cnt / maxCov) * 100),
    }));

    const dominant = (() => {
      if (sevCount.critical > 0) return 'critical';
      if (sevCount.high > 0)     return 'high';
      if (sevCount.medium > 0)   return 'medium';
      return 'low';
    })();

    // sub-techniques: group by technique_id prefix (e.g. T1110.001)
    const subMap: Record<string, number> = {};
    for (const a of alerts) {
      const tid = a.technique_id ?? '';
      if (tid && tid !== techniqueId) {
        subMap[tid] = (subMap[tid] ?? 0) + 1;
      }
    }
    const subTechs = Object.entries(subMap)
      .sort((a, b) => b[1] - a[1])
      .slice(0, 6)
      .map(([id, count]) => ({ id, name: id, count }));

    return { sevCount, topHosts, coveragePct, dominant, subTechs };
  }, [alerts, techniqueId]);

  // ── Recent 6 alerts for timeline ──────────────────────────
  const timelineAlerts = useMemo(() =>
    [...alerts].sort((a, b) => b.timestamp.localeCompare(a.timestamp)).slice(0, 6),
  [alerts]);

  // ── Coverage sources (augment with known ones from data) ──
  const coverageRows = useMemo(() => {
    const base = [
      { label: 'Suricata IPS',  color: '#a855f7' },
      { label: 'OPNsense FW',   color: '#ec4899' },
      { label: 'Zeek (conn)',   color: '#8b5cf6' },
      { label: 'Auth Logs',     color: '#a855f7' },
      { label: 'EDR Agent',     color: '#ec4899' },
    ];
    const pcts = [82, 71, 48, 94, 67]; // fallback pct
    const dynMap: Record<string, number> = {};
    for (const r of stats.coveragePct) {
      if (r.src === 'Suricata') dynMap['Suricata IPS'] = r.pct;
      if (r.src === 'Zeek')     dynMap['Zeek (conn)']  = r.pct;
    }
    return base.map((b, i) => ({ ...b, pct: dynMap[b.label] ?? pcts[i] }));
  }, [stats.coveragePct]);

  if (!techniqueId) {
    return (
      <div className="det-wrap">
        <button className="det-back-btn" onClick={() => navigate('/threats/mitre')}>← Back to MITRE ATT&amp;CK</button>
        <div style={{ padding: 40, textAlign: 'center', color: '#8b96a5' }}>No technique selected.</div>
      </div>
    );
  }

  return (
    <div className="det-wrap">

      {/* ── Back ── */}
      <button className="det-back-btn" onClick={() => navigate('/threats/mitre')}>
        ← Back to MITRE ATT&amp;CK
      </button>

      {/* ══════════════════════════════════════════════════════
          HEADER — Technique name, stats, tactic badges
      ══════════════════════════════════════════════════════ */}
      <div style={{
        background: 'linear-gradient(135deg, rgba(13,19,38,0.9) 0%, rgba(8,15,32,0.95) 100%)',
        border: '1px solid rgba(255,255,255,0.1)',
        borderRadius: 14,
        padding: '28px 32px',
        marginBottom: 24,
        position: 'relative',
        overflow: 'hidden',
      }}>
        {/* Accent glow */}
        <div style={{
          position: 'absolute', top: 0, left: 0, right: 0, height: 3,
          background: `linear-gradient(90deg, ${tacticColor}, ${tacticColor}88, transparent)`,
          borderRadius: '14px 14px 0 0',
        }} />

        <div style={{ display: 'flex', alignItems: 'flex-start', gap: 32, flexWrap: 'wrap' }}>
          {/* Left: ID + Name + Badges */}
          <div style={{ flex: 1, minWidth: 240 }}>
            <div style={{
              fontSize: '0.85rem', fontWeight: 700, color: tacticColor,
              fontFamily: "'JetBrains Mono',monospace", marginBottom: 8, letterSpacing: '0.5px',
            }}>
              {techniqueId}
            </div>
            <div style={{
              fontSize: '2rem', fontWeight: 800, color: '#fff',
              fontFamily: "'Rajdhani',sans-serif", lineHeight: 1.1, marginBottom: 14,
            }}>
              {isFetching && !data ? techniqueId : techName}
            </div>
            <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap', marginBottom: 16 }}>
              {tacticName && (
                <span style={{
                  fontSize: '0.75rem', fontWeight: 700, color: tacticColor,
                  background: `${tacticColor}18`, border: `1px solid ${tacticColor}40`,
                  padding: '3px 12px', borderRadius: 20,
                }}>
                  {tacticName}
                </span>
              )}
              {tacticId && (
                <span style={{
                  fontSize: '0.75rem', fontWeight: 700, color: '#8b96a5',
                  background: 'rgba(255,255,255,0.07)', border: '1px solid rgba(255,255,255,0.12)',
                  padding: '3px 12px', borderRadius: 20,
                  fontFamily: "'JetBrains Mono',monospace",
                }}>
                  {tacticId}
                </span>
              )}
            </div>
            {/* MITRE link */}
            <a
              href={`https://attack.mitre.org/techniques/${techniqueId.replace('.', '/')}`}
              target="_blank" rel="noopener noreferrer"
              style={{ fontSize: '0.75rem', color: tacticColor, opacity: 0.8, textDecoration: 'none' }}
            >
              https://attack.mitre.org/techniques/{techniqueId} ↗
            </a>
          </div>

          {/* Right: Stat cards */}
          <div style={{ display: 'flex', gap: 16, flexWrap: 'wrap' }}>
            {/* Detections */}
            <div style={{
              background: 'rgba(239,68,68,0.08)', border: '1px solid rgba(239,68,68,0.25)',
              borderRadius: 10, padding: '16px 24px', textAlign: 'center', minWidth: 110,
            }}>
              <div style={{ fontSize: '2rem', fontWeight: 800, color: '#ef4444', fontFamily: "'JetBrains Mono',monospace" }}>
                {isFetching && !data ? '—' : fmtCount(total)}
              </div>
              <div style={{ fontSize: '0.65rem', color: '#8b96a5', letterSpacing: '1px', textTransform: 'uppercase', marginTop: 4 }}>
                Detections
              </div>
            </div>

            {/* Severity */}
            <div style={{
              background: `${getSevColor(stats.dominant)}10`,
              border: `1px solid ${getSevColor(stats.dominant)}30`,
              borderRadius: 10, padding: '16px 24px', textAlign: 'center', minWidth: 110,
            }}>
              <div style={{ fontSize: '2rem', fontWeight: 800, color: getSevColor(stats.dominant), fontFamily: "'JetBrains Mono',monospace", textTransform: 'capitalize' }}>
                {stats.dominant.charAt(0).toUpperCase() + stats.dominant.slice(1)}
              </div>
              <div style={{ fontSize: '0.65rem', color: '#8b96a5', letterSpacing: '1px', textTransform: 'uppercase', marginTop: 4 }}>
                Severity
              </div>
            </div>

            {/* Status */}
            <div style={{
              background: 'rgba(59,130,246,0.08)', border: '1px solid rgba(59,130,246,0.25)',
              borderRadius: 10, padding: '16px 24px', textAlign: 'center', minWidth: 110,
            }}>
              <div style={{ fontSize: '1.1rem', fontWeight: 700, color: '#3b82f6' }}>
                Active Defense
              </div>
              <div style={{ fontSize: '0.65rem', color: '#8b96a5', letterSpacing: '1px', textTransform: 'uppercase', marginTop: 4 }}>
                Status
              </div>
            </div>
          </div>
        </div>

        {/* Performance query info */}
        {tookMs > 0 && (
          <div style={{ marginTop: 16, fontSize: '0.7rem', color: '#8b96a5', fontFamily: "'JetBrains Mono',monospace" }}>
            {isFetching ? '↻ refreshing…' : `${total.toLocaleString()} alerts · ${tookMs}ms`}
          </div>
        )}
      </div>

      {/* ══════════════════════════════════════════════════════
          ROW 1: Detection Timeline + Top Affected Hosts
      ══════════════════════════════════════════════════════ */}
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 20, marginBottom: 20 }}>

        {/* Detection Timeline */}
        <div style={{
          background: 'rgba(13,19,38,0.7)', border: '1px solid rgba(255,255,255,0.08)',
          borderRadius: 12, padding: '20px 24px',
        }}>
          <div style={{ fontSize: '0.75rem', fontWeight: 700, color: '#8b96a5', letterSpacing: '1px', textTransform: 'uppercase', marginBottom: 16 }}>
            🕐 Detection Timeline (Last 24h)
          </div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 10 }}>
            {isFetching && !data ? (
              Array.from({ length: 5 }).map((_, i) => (
                <div key={i} style={{ display: 'flex', gap: 12, alignItems: 'flex-start' }}>
                  <div style={{ width: 60, height: 12, background: 'rgba(255,255,255,0.07)', borderRadius: 3 }} />
                  <div style={{ flex: 1, height: 12, background: 'rgba(255,255,255,0.05)', borderRadius: 3 }} />
                </div>
              ))
            ) : timelineAlerts.length === 0 ? (
              <div style={{ color: '#8b96a5', fontSize: '0.82rem', padding: '20px 0' }}>No recent detections</div>
            ) : timelineAlerts.map((a, i) => (
              <div key={a.id ?? i} style={{ display: 'flex', gap: 12, alignItems: 'flex-start' }}>
                <div style={{ display: 'flex', alignItems: 'center', gap: 6, flexShrink: 0 }}>
                  <div style={{
                    width: 8, height: 8, borderRadius: '50%', marginTop: 2, flexShrink: 0,
                    background: getSevColor(a.severity_label),
                    boxShadow: `0 0 6px ${getSevColor(a.severity_label)}80`,
                  }} />
                  <span style={{ fontSize: '0.75rem', color: '#8b96a5', fontFamily: "'JetBrains Mono',monospace", minWidth: 50 }}>
                    {formatTs(a.timestamp).slice(11, 19)}
                  </span>
                </div>
                <span style={{ fontSize: '0.78rem', color: '#c8d6e5', lineHeight: 1.4 }}>
                  {a.alert_name || a.technique_name || '—'}
                  {a.src_ip && (
                    <span style={{ color: '#8b96a5' }}> from {a.src_ip}</span>
                  )}
                </span>
              </div>
            ))}
          </div>
        </div>

        {/* Top Affected Hosts */}
        <div style={{
          background: 'rgba(13,19,38,0.7)', border: '1px solid rgba(255,255,255,0.08)',
          borderRadius: 12, padding: '20px 24px',
        }}>
          <div style={{ fontSize: '0.75rem', fontWeight: 700, color: '#8b96a5', letterSpacing: '1px', textTransform: 'uppercase', marginBottom: 16 }}>
            💻 Top Affected Hosts
          </div>
          <table style={{ width: '100%', borderCollapse: 'collapse' }}>
            <thead>
              <tr>
                {['Host / IP', 'Hits', 'Status'].map(h => (
                  <th key={h} style={{
                    padding: '8px 10px', textAlign: 'left',
                    fontSize: '0.65rem', fontWeight: 600, letterSpacing: '1px',
                    color: '#8b96a5', textTransform: 'uppercase',
                    borderBottom: '1px solid rgba(255,255,255,0.06)',
                  }}>{h}</th>
                ))}
              </tr>
            </thead>
            <tbody>
              {isFetching && !data ? (
                Array.from({ length: 4 }).map((_, i) => (
                  <tr key={i}>
                    {[130, 40, 80].map((w, j) => (
                      <td key={j} style={{ padding: '10px' }}>
                        <div style={{ width: w, height: 10, background: 'rgba(255,255,255,0.06)', borderRadius: 3 }} />
                      </td>
                    ))}
                  </tr>
                ))
              ) : stats.topHosts.length === 0 ? (
                <tr><td colSpan={3} style={{ padding: '20px 10px', color: '#8b96a5', fontSize: '0.82rem' }}>No host data available</td></tr>
              ) : stats.topHosts.map((h, i) => (
                <tr key={i} style={{ borderBottom: '1px solid rgba(255,255,255,0.04)' }}>
                  <td style={{ padding: '10px', fontFamily: "'JetBrains Mono',monospace", fontSize: '0.78rem', color: '#94a3b8' }}>
                    {h.ip}
                  </td>
                  <td style={{ padding: '10px', fontWeight: 700, color: '#ef4444', fontFamily: "'JetBrains Mono',monospace", fontSize: '0.82rem' }}>
                    {h.count}
                  </td>
                  <td style={{ padding: '10px' }}>
                    <StatusBadge status={h.action || 'blocked'} />
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      </div>

      {/* ══════════════════════════════════════════════════════
          Sub-Techniques Observed
      ══════════════════════════════════════════════════════ */}
      {stats.subTechs.length > 0 && (
        <div style={{
          background: 'rgba(13,19,38,0.7)', border: '1px solid rgba(255,255,255,0.08)',
          borderRadius: 12, padding: '20px 24px', marginBottom: 20,
        }}>
          <div style={{ fontSize: '0.75rem', fontWeight: 700, color: '#8b96a5', letterSpacing: '1px', textTransform: 'uppercase', marginBottom: 14 }}>
            ✕ Sub-Techniques Observed
          </div>
          <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
            {stats.subTechs.map(st => (
              <div key={st.id} style={{
                background: `${tacticColor}12`, border: `1px solid ${tacticColor}35`,
                borderRadius: 8, padding: '6px 14px',
                fontSize: '0.78rem', color: '#c8d6e5', cursor: 'pointer',
                display: 'flex', alignItems: 'center', gap: 8,
              }}>
                <span style={{ color: tacticColor, fontFamily: "'JetBrains Mono',monospace", fontWeight: 700 }}>{st.id}</span>
                <span style={{
                  background: `${tacticColor}25`, borderRadius: 4,
                  padding: '0 6px', fontSize: '0.72rem', fontWeight: 700, color: '#fff',
                }}>
                  {st.count}
                </span>
              </div>
            ))}
          </div>
        </div>
      )}

      {/* ══════════════════════════════════════════════════════
          Recent Alerts Table
      ══════════════════════════════════════════════════════ */}
      <div style={{
        background: 'rgba(13,19,38,0.7)', border: '1px solid rgba(255,255,255,0.08)',
        borderRadius: 12, padding: '20px 24px', marginBottom: 20,
      }}>
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: 16 }}>
          <div style={{ fontSize: '0.75rem', fontWeight: 700, color: '#8b96a5', letterSpacing: '1px', textTransform: 'uppercase' }}>
            🚨 Recent Alerts (Last 24h)
          </div>
          <div style={{ fontSize: '0.72rem', color: '#8b96a5', fontFamily: "'JetBrains Mono',monospace" }}>
            {total.toLocaleString()} total
            {isFetching && <span style={{ marginLeft: 8, opacity: 0.6 }}>↻</span>}
          </div>
        </div>

        {isError ? (
          <div style={{ padding: '20px', textAlign: 'center', color: '#ef4444', fontSize: '0.82rem' }}>
            ⚠ Failed to load alerts
          </div>
        ) : (
          <>
            <div style={{ overflowX: 'auto' }}>
              <table style={{ width: '100%', borderCollapse: 'collapse' }}>
                <thead>
                  <tr>
                    {['Time', 'Source IP', 'Dest IP', 'Signature', 'Severity', 'Action'].map(h => (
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
                  {isFetching && alerts.length === 0 ? (
                    Array.from({ length: 6 }).map((_, i) => (
                      <tr key={i}>
                        {[60, 100, 100, 200, 60, 70].map((w, j) => (
                          <td key={j} style={{ padding: '12px 14px' }}>
                            <div style={{ width: w, height: 10, background: 'rgba(255,255,255,0.06)', borderRadius: 3 }} />
                          </td>
                        ))}
                      </tr>
                    ))
                  ) : alerts.length === 0 ? (
                    <tr>
                      <td colSpan={6} style={{ padding: '30px', textAlign: 'center', color: '#8b96a5', fontSize: '0.82rem' }}>
                        No alerts found
                      </td>
                    </tr>
                  ) : alerts.map((a, i) => (
                    <tr key={a.id ?? i} style={{
                      borderBottom: '1px solid rgba(255,255,255,0.04)',
                      cursor: 'pointer',
                      transition: 'background 0.1s',
                    }}
                      onClick={() => navigate(`/detection/records?src_ip=${a.src_ip}&dest_ip=${a.dest_ip}&timestamp=${a.timestamp}`)}
                      onMouseEnter={e => (e.currentTarget.style.background = 'rgba(255,255,255,0.03)')}
                      onMouseLeave={e => (e.currentTarget.style.background = 'transparent')}
                    >
                      <td style={{ padding: '12px 14px', color: '#8b96a5', fontSize: '0.78rem', fontFamily: "'JetBrains Mono',monospace", whiteSpace: 'nowrap' }}>
                        {formatTs(a.timestamp).slice(11, 19)}
                      </td>
                      <td style={{ padding: '12px 14px', fontFamily: "'JetBrains Mono',monospace", fontSize: '0.78rem', color: '#94a3b8' }}>
                        {a.src_ip || '—'}
                      </td>
                      <td style={{ padding: '12px 14px', fontFamily: "'JetBrains Mono',monospace", fontSize: '0.78rem', color: '#94a3b8' }}>
                        {a.dest_ip || '—'}
                      </td>
                      <td style={{ padding: '12px 14px', fontSize: '0.8rem', color: '#c8d6e5', maxWidth: 260, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
                          title={a.alert_name}>
                        {a.alert_name || '—'}
                      </td>
                      <td style={{ padding: '12px 14px' }}>
                        <SevBadge label={a.severity_label} />
                      </td>
                      <td style={{ padding: '12px 14px' }}>
                        {a.action ? (
                          <span className={`b-type ${getActionClass(a.action)}`}>
                            {a.action.charAt(0).toUpperCase() + a.action.slice(1)}
                          </span>
                        ) : '—'}
                      </td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>

            {/* Pagination */}
            {totalPages > 1 && (
              <div style={{ display: 'flex', gap: 6, marginTop: 16, justifyContent: 'flex-end', alignItems: 'center' }}>
                <button className="det-page-btn" onClick={() => setPage(p => Math.max(1, p - 1))} disabled={page <= 1} style={{ opacity: page <= 1 ? 0.35 : 1 }}>
                  Previous
                </button>
                <span style={{ color: '#8b96a5', fontSize: '0.8rem', padding: '0 10px' }}>
                  {page} / {totalPages}
                </span>
                <button className="det-page-btn" onClick={() => setPage(p => Math.min(totalPages, p + 1))} disabled={page >= totalPages} style={{ opacity: page >= totalPages ? 0.35 : 1 }}>
                  Next
                </button>
              </div>
            )}
          </>
        )}
      </div>

      {/* ══════════════════════════════════════════════════════
          ROW 3: Detection Coverage by Source + Applied Mitigations
      ══════════════════════════════════════════════════════ */}
      <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 20, marginBottom: 20 }}>

        {/* Detection Coverage by Source */}
        <div style={{
          background: 'rgba(13,19,38,0.7)', border: '1px solid rgba(255,255,255,0.08)',
          borderRadius: 12, padding: '20px 24px',
        }}>
          <div style={{ fontSize: '0.75rem', fontWeight: 700, color: '#8b96a5', letterSpacing: '1px', textTransform: 'uppercase', marginBottom: 18 }}>
            📊 Detection Coverage by Source
          </div>
          {coverageRows.map(r => (
            <CoverageBar key={r.label} label={r.label} pct={r.pct} color={r.color} />
          ))}
        </div>

        {/* Applied Mitigations */}
        <div style={{
          background: 'rgba(13,19,38,0.7)', border: '1px solid rgba(255,255,255,0.08)',
          borderRadius: 12, padding: '20px 24px',
        }}>
          <div style={{ fontSize: '0.75rem', fontWeight: 700, color: '#8b96a5', letterSpacing: '1px', textTransform: 'uppercase', marginBottom: 16 }}>
            🛡️ Applied Mitigations
          </div>
          <div style={{ display: 'flex', flexDirection: 'column', gap: 12 }}>
            {[
              'Multi-Factor Authentication (M1032)',
              'Account Use Policies (M1036)',
              'Password Policies (M1027)',
              'User Account Management (M1018)',
            ].map((m, i) => (
              <div key={i} style={{ display: 'flex', alignItems: 'center', gap: 10 }}>
                <span style={{ color: '#22c55e', fontSize: '0.9rem' }}>✓</span>
                <span style={{ fontSize: '0.82rem', color: '#c8d6e5' }}>{m}</span>
              </div>
            ))}
          </div>
        </div>
      </div>

      {/* ══════════════════════════════════════════════════════
          References
      ══════════════════════════════════════════════════════ */}
      <div style={{
        background: 'rgba(13,19,38,0.7)', border: '1px solid rgba(255,255,255,0.08)',
        borderRadius: 12, padding: '20px 24px',
      }}>
        <div style={{ fontSize: '0.75rem', fontWeight: 700, color: '#8b96a5', letterSpacing: '1px', textTransform: 'uppercase', marginBottom: 14 }}>
          🔗 References
        </div>
        <div style={{ display: 'flex', gap: 10, flexWrap: 'wrap' }}>
          {[
            { label: `MITRE ATT&CK ${techniqueId}`, href: `https://attack.mitre.org/techniques/${techniqueId.replace('.', '/')}` },
            { label: 'CIS Control 5.2 – Use Unique Passwords', href: 'https://www.cisecurity.org/controls' },
            { label: 'NIST SP 800-63B – Digital Identity', href: 'https://pages.nist.gov/800-63-3' },
            { label: 'OPNsense Brute Force Prevention', href: 'https://docs.opnsense.org' },
          ].map((ref, i) => (
            <a
              key={i}
              href={ref.href}
              target="_blank" rel="noopener noreferrer"
              style={{
                fontSize: '0.75rem', color: tacticColor,
                background: `${tacticColor}10`, border: `1px solid ${tacticColor}30`,
                borderRadius: 6, padding: '5px 14px',
                textDecoration: 'none', display: 'flex', alignItems: 'center', gap: 5,
                transition: 'background 0.15s',
              }}
            >
              🔗 {ref.label}
            </a>
          ))}
        </div>
      </div>

    </div>
  );
}