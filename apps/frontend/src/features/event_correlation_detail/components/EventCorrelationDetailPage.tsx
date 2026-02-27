// components/EventCorrelationDetailPage.tsx
import { useState } from 'react';
import { useNavigate, useParams } from 'react-router-dom';
import { useEventCorrelationDetail } from '../hooks/useEventCorrelationDetail';
import type {
  CorrelationEvent,
  AttackStep,
  TimelineEvent,
  AffectedHost,
  CorrelatedEvent,
  MitreTechnique,
  ScoreComponent,
  NetworkContext,
  RecommendedAction,
} from '../types';
import {
  getSeverityClass,
  getStatusClass,
  getActionClass,
  getHostStatusClass,
  getStepColor,
  DOT_COLOR_MAP,
  getActionIcon,
  getConfidenceColor,
} from '../types';

// ─────────────────────────────────────────────────────────────
// Shared style helpers
// ─────────────────────────────────────────────────────────────

const card: React.CSSProperties = {
  background: 'rgba(13,19,38,0.6)',
  border: '1px solid rgba(255,255,255,0.07)',
  borderRadius: 12,
  padding: 18,
};

const sectionTitle: React.CSSProperties = {
  fontFamily: "'Rajdhani',sans-serif",
  fontSize: '1.05rem',
  fontWeight: 700,
  color: '#c8d6e5',
  marginBottom: 14,
  display: 'flex',
  alignItems: 'center',
  gap: 8,
};

const tableTh: React.CSSProperties = {
  padding: '9px 12px',
  textAlign: 'left',
  fontSize: '0.68rem',
  fontWeight: 600,
  letterSpacing: '1.5px',
  color: '#8b96a5',
  textTransform: 'uppercase',
  borderBottom: '1px solid rgba(255,255,255,0.06)',
};

const tableTd: React.CSSProperties = {
  padding: '11px 12px',
  fontSize: '0.8rem',
  borderBottom: '1px solid rgba(255,255,255,0.04)',
};

// ─────────────────────────────────────────────────────────────
// Skeleton
// ─────────────────────────────────────────────────────────────
function Skeleton() {
  const sh = (w: number, h = 14): React.CSSProperties => ({
    display: 'inline-block',
    width: w,
    height: h,
    borderRadius: 4,
    background: 'linear-gradient(90deg,rgba(255,255,255,0.04) 25%,rgba(255,255,255,0.09) 50%,rgba(255,255,255,0.04) 75%)',
    backgroundSize: '400px 100%',
    animation: 'ecd-shimmer 1.5s infinite',
  });
  return (
    <>
      <style>{`@keyframes ecd-shimmer{0%{background-position:-400px 0}100%{background-position:400px 0}}`}</style>
      <div style={{ ...card, marginBottom: 22, display: 'flex', justifyContent: 'space-between', flexWrap: 'wrap', gap: 24 }}>
        <div>
          <div style={{ ...sh(100, 10), marginBottom: 10 }} />
          <div style={{ ...sh(400, 28), marginBottom: 12 }} />
          <div style={{ ...sh(320, 12) }} />
        </div>
        <div style={{ display: 'flex', gap: 12 }}>
          {[1,2,3,4].map(i => <div key={i} style={{ ...sh(80, 70), borderRadius: 10 }} />)}
        </div>
      </div>
      {[1,2,3].map(i => <div key={i} style={{ ...sh(700, 160), display: 'block', marginBottom: 18 }} />)}
    </>
  );
}

// ─────────────────────────────────────────────────────────────
// Hero banner
// ─────────────────────────────────────────────────────────────
function Hero({ c }: { c: CorrelationEvent }) {

  return (
    <div style={{
      background: 'linear-gradient(135deg,rgba(170,0,255,0.08),rgba(255,0,170,0.06))',
      border: '1px solid rgba(170,0,255,0.3)',
      borderRadius: 14, padding: '24px 30px', marginBottom: 22,
      display: 'flex', alignItems: 'flex-start', justifyContent: 'space-between',
      gap: 24, flexWrap: 'wrap',
    }}>
      {/* Left */}
      <div style={{ flex: 1 }}>
        <div style={{ fontSize: '0.78rem', color: '#aa00ff', fontWeight: 700, letterSpacing: 2, marginBottom: 6 }}>
          {c.correlation_id}
        </div>
        <div style={{
          fontFamily: "'Rajdhani',sans-serif", fontSize: '2.2rem', fontWeight: 700,
          background: 'linear-gradient(135deg,#aa00ff,#ff00aa)',
          WebkitBackgroundClip: 'text', WebkitTextFillColor: 'transparent',
          lineHeight: 1.1, marginBottom: 10,
        }}>
          {c.title}
        </div>

        {/* Badges */}
        <div style={{ marginBottom: 10, display: 'flex', flexWrap: 'wrap', gap: 4 }}>
          <span className={`ecd-badge ${getSeverityClass(c.severity)}`}
            style={{ textTransform: 'capitalize' }}>
            {c.severity}
          </span>
          <span className={`ecd-badge ${getStatusClass(c.status)}`}>
            {c.status_label}
          </span>
          <span style={{
            display: 'inline-block', padding: '3px 12px', borderRadius: 20,
            fontSize: '0.75rem', fontWeight: 700,
            background: `${getConfidenceColor(c.confidence_score)}20`,
            color: getConfidenceColor(c.confidence_score),
            border: `1px solid ${getConfidenceColor(c.confidence_score)}40`,
          }}>
            {c.confidence_label} Confidence · {c.confidence_score}%
          </span>
          {c.duration && (
            <span style={{
              display: 'inline-block', padding: '3px 12px', borderRadius: 20,
              fontSize: '0.75rem', fontWeight: 700,
              background: 'rgba(255,255,255,0.07)',
              color: '#8b96a5',
            }}>
              ⏱ {c.duration}
            </span>
          )}
        </div>

        <div style={{ fontSize: '0.81rem', color: '#8b96a5', lineHeight: 1.6, maxWidth: 640 }}>
          {c.description}
        </div>

        {/* Assignment */}
        {(c.assigned_to || c.assigned_team) && (
          <div style={{ marginTop: 10, fontSize: '0.75rem', color: '#8b96a5' }}>
            👤 {c.assigned_to && <span style={{ color: '#c8d6e5' }}>{c.assigned_to}</span>}
            {c.assigned_team && <span> · {c.assigned_team}</span>}
          </div>
        )}
      </div>

      {/* Stats */}
      <div style={{ display: 'flex', gap: 16, flexShrink: 0, flexWrap: 'wrap' }}>
        {[
          { val: c.total_events.toLocaleString(),   lbl: 'Total Events',  color: '#aa00ff' },
          { val: String(c.affected_hosts_count),    lbl: 'Hosts',         color: '#ff00aa' },
          { val: String(c.unique_ips_count),        lbl: 'Unique IPs',    color: '#00ffff' },
          { val: String(c.blocked_count),           lbl: 'Blocked',       color: '#ef4444' },
        ].map(({ val, lbl, color }) => (
          <div key={lbl} style={{
            background: 'rgba(0,0,0,0.35)',
            border: '1px solid rgba(255,255,255,0.08)',
            borderRadius: 10, padding: '14px 20px',
            textAlign: 'center', minWidth: 90,
          }}>
            <div style={{ fontSize: '1.8rem', fontWeight: 700, fontFamily: "'Rajdhani',sans-serif", color }}>
              {val}
            </div>
            <div style={{ fontSize: '0.68rem', color: '#8b96a5', textTransform: 'uppercase', letterSpacing: 1, marginTop: 3 }}>
              {lbl}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────
// Action buttons row
// ─────────────────────────────────────────────────────────────
function ActionButtons({ c, onNavigate }: { c: CorrelationEvent; onNavigate: (path: string) => void }) {
  return (
    <div style={{ display: 'flex', gap: 10, marginBottom: 22, flexWrap: 'wrap' }}>
      <button
        className="ecd-act-btn"
        onClick={() => onNavigate(`/detection/records?correlation_id=${c.correlation_id}`)}
      >
        🔗 View All Events
      </button>
      <button
        className="ecd-act-btn"
        onClick={() => onNavigate(`/detection/records?correlation_id=${c.correlation_id}&filter=high_sev`)}
      >
        🚨 High Severity Only
      </button>
      <button className="ecd-act-btn sec">
        📋 Create Incident
      </button>
      <button className="ecd-act-btn sec">
        ⬆ Export Report
      </button>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────
// Attack Chain
// ─────────────────────────────────────────────────────────────
function AttackChainSection({ steps }: { steps: AttackStep[] }) {
  if (!steps.length) return null;
  return (
    <div style={{ marginBottom: 22 }}>
      <div style={sectionTitle}>⛓️ Attack Chain</div>
      <div style={card}>
        <div style={{ display: 'flex', alignItems: 'center', overflowX: 'auto', padding: '20px 0', gap: 0 }}>
          {steps.map((step, i) => {
            const color = getStepColor(step.color_class);
            return (
              <div key={step.step} style={{ display: 'flex', alignItems: 'center', flexShrink: 0 }}>
                {/* Step card */}
                <div style={{
                  background: 'linear-gradient(135deg,rgba(0,240,255,0.1),rgba(157,78,221,0.1))',
                  border: `1.5px solid ${color}`,
                  borderRadius: 10, padding: '14px 16px',
                  minWidth: 130, textAlign: 'center', position: 'relative',
                }}>
                  <div style={{
                    width: 32, height: 32, borderRadius: '50%',
                    display: 'flex', alignItems: 'center', justifyContent: 'center',
                    fontWeight: 700, fontSize: '0.95rem', margin: '0 auto 8px',
                    background: `${color}30`, color,
                  }}>
                    {step.step}
                  </div>
                  <div style={{ fontSize: '0.68rem', color: '#8b96a5', textTransform: 'uppercase', letterSpacing: '0.5px', marginBottom: 4 }}>
                    {step.tactic}
                  </div>
                  <div style={{ fontSize: '0.8rem', fontWeight: 600, color: '#e2e8f0', marginBottom: 4 }}>
                    {step.name}
                  </div>
                  <div style={{ fontSize: '0.72rem', color: '#8b96a5' }}>
                    {step.description}
                  </div>
                  {step.timestamp && (
                    <div style={{ fontSize: '0.68rem', color: '#64748b', marginTop: 6, fontFamily: "'JetBrains Mono',monospace" }}>
                      {step.timestamp}
                    </div>
                  )}
                </div>

                {/* Arrow between steps */}
                {i < steps.length - 1 && (
                  <div style={{ fontSize: '1.4rem', color: 'rgba(0,255,255,0.4)', margin: '0 6px', flexShrink: 0 }}>
                    →
                  </div>
                )}
              </div>
            );
          })}
        </div>
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────
// Timeline + Affected Hosts — 2-column
// ─────────────────────────────────────────────────────────────
function TimelineSection({ events }: { events: TimelineEvent[] }) {
  const PAGE_SIZE = 15;
  const [page, setPage] = useState(0);
  const totalPages = Math.ceil(events.length / PAGE_SIZE);
  const paged = events.slice(page * PAGE_SIZE, (page + 1) * PAGE_SIZE);

  const fmtTs = (ts: string) => {
    try {
      const d = new Date(ts);
      if (isNaN(d.getTime())) return ts;
      return `${String(d.getMonth()+1).padStart(2,'0')}/${String(d.getDate()).padStart(2,'0')} `
           + `${String(d.getHours()).padStart(2,'0')}:${String(d.getMinutes()).padStart(2,'0')}:${String(d.getSeconds()).padStart(2,'0')}`;
    } catch { return ts; }
  };

  return (
    <div>
      <div style={sectionTitle}>
        ⏱️ Event Timeline
        {events.length > 0 && (
          <span style={{ fontSize:'0.7rem', color:'#8b96a5', fontWeight:400, marginLeft:'auto' }}>
            {events.length} events
          </span>
        )}
      </div>
      <div style={card}>
        {events.length === 0 ? (
          <div style={{ color: '#8b96a5', fontSize: '0.82rem' }}>No timeline events</div>
        ) : (
          <>
            {paged.map((ev, i) => (
              <div key={i} style={{ display: 'flex', gap: 12, marginBottom: 10, alignItems: 'flex-start' }}>
                <div style={{
                  width: 9, height: 9, borderRadius: '50%', marginTop: 4, flexShrink: 0,
                  background: DOT_COLOR_MAP[ev.dot_color] ?? '#8b96a5',
                  boxShadow: `0 0 5px ${DOT_COLOR_MAP[ev.dot_color] ?? '#8b96a5'}80`,
                }} />
                <div style={{ fontSize: '0.7rem', color: '#8b96a5', minWidth: 100, paddingTop: 2, flexShrink: 0, fontFamily:"'JetBrains Mono',monospace" }}>
                  {fmtTs(ev.timestamp)}
                </div>
                <div style={{ fontSize: '0.78rem', color: '#c8d6e5', lineHeight: 1.4, overflow:'hidden', textOverflow:'ellipsis', whiteSpace:'nowrap' }}
                  title={ev.text}>
                  {ev.text}
                </div>
              </div>
            ))}
            {totalPages > 1 && (
              <div style={{ display:'flex', alignItems:'center', justifyContent:'space-between', marginTop:12, paddingTop:10, borderTop:'1px solid rgba(255,255,255,0.06)' }}>
                <span style={{ fontSize:'0.72rem', color:'#8b96a5' }}>
                  Page {page+1} / {totalPages}
                </span>
                <div style={{ display:'flex', gap:6 }}>
                  <button onClick={() => setPage(p => Math.max(0,p-1))} disabled={page===0}
                    style={{ padding:'4px 10px', background:'rgba(255,255,255,0.07)', border:'1px solid rgba(255,255,255,0.12)',
                      borderRadius:5, color: page===0 ? '#4a5568':'#c8d6e5', cursor: page===0?'not-allowed':'pointer', fontSize:'0.72rem' }}>
                    ← Prev
                  </button>
                  <button onClick={() => setPage(p => Math.min(totalPages-1,p+1))} disabled={page===totalPages-1}
                    style={{ padding:'4px 10px', background:'rgba(255,255,255,0.07)', border:'1px solid rgba(255,255,255,0.12)',
                      borderRadius:5, color: page===totalPages-1 ? '#4a5568':'#c8d6e5', cursor: page===totalPages-1?'not-allowed':'pointer', fontSize:'0.72rem' }}>
                    Next →
                  </button>
                </div>
              </div>
            )}
          </>
        )}
      </div>
    </div>
  );
}

function AffectedHostsSection({ hosts }: { hosts: AffectedHost[] }) {
  const roleColors: Record<string, string> = {
    Attacker: '#ef4444', Target: '#f97316', Lateral: '#a855f7', C2: '#ec4899',
  };
  return (
    <div>
      <div style={sectionTitle}>🖥️ Affected Hosts</div>
      <div style={{ ...card, padding: 0, overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse' }}>
          <thead>
            <tr>
              {['Host / IP', 'Role', 'Events', 'Status'].map(h => (
                <th key={h} style={tableTh}>{h}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {hosts.length === 0 ? (
              <tr><td colSpan={4} style={{ ...tableTd, color: '#8b96a5' }}>No hosts</td></tr>
            ) : hosts.map((host, i) => (
              <tr key={i} style={{ cursor: 'pointer' }}>
                <td style={tableTd}>
                  <div className="ip">{host.ip || host.host}</div>
                  {host.ip && host.host !== host.ip && (
                    <div style={{ fontSize: '0.72rem', color: '#8b96a5' }}>{host.host}</div>
                  )}
                  {host.country_flag && (
                    <span style={{ marginRight: 4, fontSize: '0.75rem' }}>{host.country_flag}</span>
                  )}
                </td>
                <td style={tableTd}>
                  <span style={{
                    color: roleColors[host.role] ?? '#c8d6e5',
                    fontWeight: 600, fontSize: '0.78rem',
                  }}>
                    {host.role}
                  </span>
                </td>
                <td style={tableTd}>{host.event_count.toLocaleString()}</td>
                <td style={tableTd}>
                  <span className={`bx-${getHostStatusClass(host.status).replace('bx-','')}`}>
                    {host.status_label}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────
// Correlated Events table
// ─────────────────────────────────────────────────────────────
function CorrelatedEventsSection({ events }: { events: CorrelatedEvent[] }) {
  const PAGE_SIZE = 15;
  const [page, setPage] = useState(0);
  const totalPages = Math.ceil(events.length / PAGE_SIZE);
  const paged = events.slice(page * PAGE_SIZE, (page + 1) * PAGE_SIZE);

  const sourceColors: Record<string, string> = {
    Suricata: '#ef4444', Zeek: '#00b8d4',
  };
  return (
    <div style={{ marginBottom: 22 }}>
      <div style={{ ...sectionTitle, justifyContent:'space-between' }}>
        <span>🚨 Correlated Events</span>
        {events.length > 0 && (
          <span style={{ fontSize:'0.72rem', color:'#8b96a5', fontWeight:400 }}>
            {events.length} events · showing {page*PAGE_SIZE+1}–{Math.min((page+1)*PAGE_SIZE, events.length)}
          </span>
        )}
      </div>
      <div style={{ ...card, padding: 0, overflow: 'hidden' }}>
        <table style={{ width: '100%', borderCollapse: 'collapse', tableLayout:'fixed' }}>
          <colgroup>
            <col style={{ width:'9%' }} />
            <col style={{ width:'13%' }} />
            <col style={{ width:'13%' }} />
            <col style={{ width:'34%' }} />
            <col style={{ width:'9%' }} />
            <col style={{ width:'10%' }} />
            <col style={{ width:'12%' }} />
          </colgroup>
          <thead>
            <tr>
              {['Time','Source IP','Dest IP','Event / Signature','Source','Severity','Action'].map(h => (
                <th key={h} style={tableTh}>{h}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {events.length === 0 ? (
              <tr><td colSpan={7} style={{ ...tableTd, color: '#8b96a5' }}>No events</td></tr>
            ) : paged.map((ev, i) => (
              <tr key={i} style={{ cursor: 'pointer' }}>
                <td style={{ ...tableTd, whiteSpace: 'nowrap', color: '#8b96a5', fontSize: '0.77rem' }}>
                  {ev.timestamp}
                </td>
                <td style={{ ...tableTd, overflow:'hidden', textOverflow:'ellipsis', whiteSpace:'nowrap' }}
                  className="ip" title={ev.src_ip}>{ev.src_ip}</td>
                <td style={{ ...tableTd, overflow:'hidden', textOverflow:'ellipsis', whiteSpace:'nowrap' }}
                  className="ip" title={ev.dest_ip}>{ev.dest_ip}</td>
                <td style={{
                  ...tableTd,
                  overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap',
                }} title={ev.signature}>
                  {ev.signature}
                </td>
                <td style={tableTd}>
                  <span style={{
                    color: sourceColors[ev.source] ?? '#c8d6e5',
                    fontWeight: 600, fontSize: '0.77rem',
                  }}>
                    {ev.source}
                  </span>
                </td>
                <td style={tableTd}>
                  <span className={getSeverityClass(ev.severity)}>
                    {ev.severity}
                  </span>
                </td>
                <td style={tableTd}>
                  <span className={getActionClass(ev.action)}>
                    {ev.action_label || '—'}
                  </span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>

        {/* Pagination bar */}
        {totalPages > 1 && (
          <div style={{
            display:'flex', alignItems:'center', justifyContent:'space-between',
            padding:'10px 14px', borderTop:'1px solid rgba(255,255,255,0.06)',
            background:'rgba(0,0,0,0.2)',
          }}>
            <span style={{ fontSize:'0.72rem', color:'#8b96a5' }}>
              Page {page+1} of {totalPages}
            </span>
            <div style={{ display:'flex', gap:4 }}>
              <button onClick={() => setPage(0)} disabled={page===0}
                style={{ padding:'4px 8px', background:'rgba(255,255,255,0.05)', border:'1px solid rgba(255,255,255,0.1)',
                  borderRadius:4, color: page===0?'#4a5568':'#c8d6e5', cursor: page===0?'not-allowed':'pointer', fontSize:'0.7rem' }}>
                «
              </button>
              <button onClick={() => setPage(p => Math.max(0,p-1))} disabled={page===0}
                style={{ padding:'4px 10px', background:'rgba(255,255,255,0.05)', border:'1px solid rgba(255,255,255,0.1)',
                  borderRadius:4, color: page===0?'#4a5568':'#c8d6e5', cursor: page===0?'not-allowed':'pointer', fontSize:'0.72rem' }}>
                ← Prev
              </button>

              {/* Page number buttons — show up to 5 around current */}
              {Array.from({ length: totalPages }, (_, idx) => idx)
                .filter(idx => Math.abs(idx - page) <= 2)
                .map(idx => (
                  <button key={idx} onClick={() => setPage(idx)}
                    style={{
                      padding:'4px 9px',
                      background: idx===page ? 'rgba(170,0,255,0.25)' : 'rgba(255,255,255,0.05)',
                      border: idx===page ? '1px solid rgba(170,0,255,0.5)' : '1px solid rgba(255,255,255,0.1)',
                      borderRadius:4, color: idx===page ? '#d8b4fe' : '#8b96a5',
                      cursor:'pointer', fontSize:'0.72rem', fontWeight: idx===page ? 700 : 400,
                    }}>
                    {idx+1}
                  </button>
                ))}

              <button onClick={() => setPage(p => Math.min(totalPages-1,p+1))} disabled={page===totalPages-1}
                style={{ padding:'4px 10px', background:'rgba(255,255,255,0.05)', border:'1px solid rgba(255,255,255,0.1)',
                  borderRadius:4, color: page===totalPages-1?'#4a5568':'#c8d6e5', cursor: page===totalPages-1?'not-allowed':'pointer', fontSize:'0.72rem' }}>
                Next →
              </button>
              <button onClick={() => setPage(totalPages-1)} disabled={page===totalPages-1}
                style={{ padding:'4px 8px', background:'rgba(255,255,255,0.05)', border:'1px solid rgba(255,255,255,0.1)',
                  borderRadius:4, color: page===totalPages-1?'#4a5568':'#c8d6e5', cursor: page===totalPages-1?'not-allowed':'pointer', fontSize:'0.7rem' }}>
                »
              </button>
            </div>
          </div>
        )}
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────
// MITRE ATT&CK
// ─────────────────────────────────────────────────────────────
function MitreSection({ techniques }: { techniques: MitreTechnique[] }) {
  return (
    <div>
      <div style={sectionTitle}>🎯 MITRE ATT&CK TTPs</div>
      <div style={card}>
        {techniques.length === 0 ? (
          <div style={{ color: '#8b96a5', fontSize: '0.82rem' }}>No techniques mapped</div>
        ) : techniques.map((t, i) => (
          <div key={i} style={{ marginBottom: 10 }}>
            <a
              href={t.url}
              target="_blank"
              rel="noopener noreferrer"
              style={{
                display: 'inline-block',
                background: 'rgba(239,68,68,0.1)', border: '1px solid rgba(239,68,68,0.25)',
                color: '#fca5a5', padding: '3px 10px', borderRadius: 4,
                fontSize: '0.72rem', margin: 3, cursor: 'pointer', textDecoration: 'none',
                fontFamily: "'JetBrains Mono',monospace",
              }}
            >
              {t.technique_id}
            </a>
            <div style={{ fontSize: '0.78rem', color: '#c8d6e5', marginLeft: 4 }}>
              {t.technique_name}
            </div>
            <div style={{ fontSize: '0.7rem', color: '#8b96a5', marginLeft: 4 }}>
              {t.tactic_name}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────
// Confidence Score Breakdown
// ─────────────────────────────────────────────────────────────
function ScoreBreakdownSection({ components }: { components: ScoreComponent[] }) {
  return (
    <div>
      <div style={sectionTitle}>📊 Confidence Score Breakdown</div>
      <div style={card}>
        {components.length === 0 ? (
          <div style={{ color: '#8b96a5', fontSize: '0.82rem' }}>No score breakdown</div>
        ) : components.map((comp, i) => (
          <div key={i} style={{ display: 'flex', alignItems: 'center', gap: 10, marginBottom: 9 }}>
            <div style={{ fontSize: '0.78rem', color: '#c8d6e5', minWidth: 150 }}>
              {comp.label}
            </div>
            <div style={{
              flex: 1, height: 6,
              background: 'rgba(255,255,255,0.08)',
              borderRadius: 3, overflow: 'hidden',
            }}>
              <div style={{
                width: `${comp.percentage}%`, height: '100%',
                background: comp.color,
                borderRadius: 3,
                transition: 'width 0.6s ease',
              }} />
            </div>
            <div style={{ fontSize: '0.75rem', fontWeight: 700, color: comp.color, minWidth: 38, textAlign: 'right' }}>
              {comp.percentage}%
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────
// Network Context
// ─────────────────────────────────────────────────────────────
function NetworkContextSection({ net }: { net: NetworkContext }) {
  const rows: [string, React.ReactNode][] = [
    ['Source', net.src_country ? (
      <span>{net.src_country_flag} {net.src_country}</span>
    ) : '—'],
    ['ASN', net.src_asn || net.src_org ? `${net.src_asn} ${net.src_org}`.trim() : '—'],
    ['Dest Segment', net.dest_segment || '—'],
    ['Protocol', net.protocol || '—'],
    ['Ports', net.ports_involved?.join(', ') || '—'],
    ['Bytes In', net.bytes_in_label || '—'],
    ['Bytes Out', net.bytes_out_label || '—'],
    ['Flow Count', net.flow_count ? net.flow_count.toLocaleString() : '—'],
  ];

  return (
    <div>
      <div style={sectionTitle}>🌐 Network Context</div>
      <div style={card}>
        {/* Threat indicators */}
        <div style={{ display: 'flex', gap: 8, marginBottom: 12, flexWrap: 'wrap' }}>
          {net.is_tor_exit && (
            <span style={{
              background: 'rgba(168,85,247,0.15)', border: '1px solid rgba(168,85,247,0.3)',
              color: '#a855f7', padding: '2px 10px', borderRadius: 4, fontSize: '0.72rem', fontWeight: 700,
            }}>
              🧅 TOR Exit
            </span>
          )}
          {net.is_known_malicious && (
            <span style={{
              background: 'rgba(239,68,68,0.15)', border: '1px solid rgba(239,68,68,0.3)',
              color: '#ef4444', padding: '2px 10px', borderRadius: 4, fontSize: '0.72rem', fontWeight: 700,
            }}>
              ⚠ Known Malicious
            </span>
          )}
        </div>

        {rows.map(([label, value]) => (
          <div key={label as string} style={{ display: 'flex', justifyContent: 'space-between', marginBottom: 8, fontSize: '0.8rem' }}>
            <span style={{ color: '#8b96a5' }}>{label}</span>
            <span style={{ color: '#c8d6e5', textAlign: 'right', maxWidth: 180, wordBreak: 'break-all' }}>
              {value}
            </span>
          </div>
        ))}
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────
// Recommended Actions
// ─────────────────────────────────────────────────────────────
function RecommendedActionsSection({ actions }: { actions: RecommendedAction[] }) {
  const categoryColors: Record<string, string> = {
    block: '#ef4444', isolate: '#f97316', investigate: '#a855f7',
    monitor: '#8b96a5', patch: '#22c55e',
  };

  return (
    <div>
      <div style={sectionTitle}>🛡️ Recommended Response Actions</div>
      <div style={card}>
        {actions.length === 0 ? (
          <div style={{ color: '#8b96a5', fontSize: '0.82rem' }}>No recommendations</div>
        ) : (
          <div style={{ display: 'grid', gridTemplateColumns: 'repeat(auto-fill,minmax(320px,1fr))', gap: 12 }}>
            {actions.map((act, i) => {
              const color = categoryColors[act.category] ?? '#c8d6e5';
              return (
                <div key={i} style={{
                  background: `${color}0d`,
                  border: `1px solid ${color}30`,
                  borderRadius: 8, padding: '14px 16px',
                  display: 'flex', flexDirection: 'column', gap: 6,
                }}>
                  <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
                      <span style={{ fontSize: '1rem' }}>{getActionIcon(act.category)}</span>
                      <span style={{
                        fontSize: '0.68rem', fontWeight: 700, color,
                        textTransform: 'uppercase', letterSpacing: '0.5px',
                      }}>
                        {act.category}
                      </span>
                      <span style={{
                        background: `${color}20`, color,
                        padding: '1px 6px', borderRadius: 3, fontSize: '0.68rem',
                      }}>
                        P{act.priority}
                      </span>
                    </div>
                    {act.automated && (
                      <span style={{
                        background: 'rgba(34,197,94,0.15)', color: '#4ade80',
                        padding: '2px 8px', borderRadius: 4, fontSize: '0.68rem',
                      }}>
                        ⚡ Auto
                      </span>
                    )}
                  </div>
                  <div style={{ fontSize: '0.82rem', color: '#e2e8f0', fontWeight: 600 }}>
                    {act.action}
                  </div>
                  {act.description && (
                    <div style={{ fontSize: '0.75rem', color: '#8b96a5', lineHeight: 1.5 }}>
                      {act.description}
                    </div>
                  )}
                </div>
              );
            })}
          </div>
        )}
      </div>
    </div>
  );
}

// ─────────────────────────────────────────────────────────────
// Main Page
// ─────────────────────────────────────────────────────────────
export default function EventCorrelationDetailPage() {
  const navigate = useNavigate();
  const { id }   = useParams<{ id: string }>();

  const { data, isFetching, isError, error } = useEventCorrelationDetail(id ?? '');

  const c = data?.correlation;

  return (
    <>
      <style>{`
        @keyframes ecd-shimmer{0%{background-position:-400px 0}100%{background-position:400px 0}}
        .ecd-act-btn{
          background:linear-gradient(135deg,#aa00ff,#ff00aa);
          border:none;color:#fff;padding:7px 16px;border-radius:6px;
          cursor:pointer;font-family:'JetBrains Mono',monospace;
          font-size:0.78rem;font-weight:600;transition:all 0.2s;
        }
        .ecd-act-btn:hover{opacity:0.85;transform:translateY(-1px);}
        .ecd-act-btn.sec{
          background:rgba(255,255,255,0.07);
          border:1px solid rgba(255,255,255,0.15);color:#c8d6e5;
        }
        .ecd-badge{display:inline-block;padding:3px 12px;border-radius:20px;font-size:0.75rem;font-weight:700;margin-right:6px;}
        .ip{font-family:'JetBrains Mono',monospace;color:#94a3b8;font-size:0.77rem;}
        .bx-crit{background:rgba(239,68,68,0.2);color:#ef4444;border:1px solid rgba(239,68,68,0.3);padding:3px 9px;border-radius:4px;font-size:0.72rem;font-weight:700;}
        .bx-high{background:rgba(249,115,22,0.2);color:#f97316;border:1px solid rgba(249,115,22,0.3);padding:3px 9px;border-radius:4px;font-size:0.72rem;font-weight:700;}
        .bx-med{background:rgba(234,179,8,0.2);color:#eab308;border:1px solid rgba(234,179,8,0.3);padding:3px 9px;border-radius:4px;font-size:0.72rem;font-weight:700;}
        .bx-blk{background:rgba(239,68,68,0.12);color:#f87171;padding:3px 9px;border-radius:4px;font-size:0.72rem;}
        .bx-mit{background:rgba(34,197,94,0.12);color:#4ade80;padding:3px 9px;border-radius:4px;font-size:0.72rem;}
        .bx-inv{background:rgba(249,115,22,0.12);color:#fb923c;padding:3px 9px;border-radius:4px;font-size:0.72rem;}
        .bx-mon{background:rgba(100,116,139,0.18);color:#94a3b8;padding:3px 9px;border-radius:4px;font-size:0.72rem;}
        .bx-act{background:rgba(99,102,241,0.15);color:#a5b4fc;padding:3px 9px;border-radius:4px;font-size:0.72rem;}
      `}</style>

      <div style={{ fontFamily: "'JetBrains Mono',monospace", color: '#c8d6e5' }}>

        {/* Back */}
        <button
          style={{
            background: 'rgba(255,255,255,0.07)', border: '1px solid rgba(255,255,255,0.12)',
            color: '#c8d6e5', padding: '8px 16px', borderRadius: 7,
            cursor: 'pointer', fontFamily: "'JetBrains Mono',monospace",
            fontSize: '0.82rem', marginBottom: 20, display: 'inline-flex', alignItems: 'center', gap: 6,
          }}
          onClick={() => navigate('/security/event-correlation')}
        >
          ← Back to Event Correlation
        </button>

        {/* Loading */}
        {isFetching && !c && <Skeleton />}

        {/* Error */}
        {isError && (
          <div style={{
            padding: '20px 24px', borderRadius: 10,
            background: 'rgba(239,68,68,0.1)', border: '1px solid rgba(239,68,68,0.3)',
            color: '#ef4444', marginBottom: 20,
          }}>
            ⚠ {(error as Error)?.message?.includes('not found')
              ? `Correlation "${id}" not found`
              : 'Failed to load correlation — check backend connection'}
          </div>
        )}

        {/* Main content */}
        {c && (
          <>
            <Hero c={c} />
            <ActionButtons c={c} onNavigate={navigate} />
            <AttackChainSection steps={c.attack_chain} />

            {/* Timeline + Hosts — 2-col */}
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr', gap: 18, marginBottom: 20 }}>
              <TimelineSection events={c.timeline} />
              <AffectedHostsSection hosts={c.hosts} />
            </div>

            <CorrelatedEventsSection events={c.events} />

            {/* MITRE + Score + Network — 3-col */}
            <div style={{ display: 'grid', gridTemplateColumns: '1fr 1fr 1fr', gap: 18, marginBottom: 20 }}>
              <MitreSection techniques={c.mitre_techniques} />
              <ScoreBreakdownSection components={c.score_breakdown} />
              <NetworkContextSection net={c.network_context} />
            </div>

            <RecommendedActionsSection actions={c.recommended_actions} />
          </>
        )}
      </div>
    </>
  );
}