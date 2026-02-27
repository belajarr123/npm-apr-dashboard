// components/CriticalIncidentsDetailPage.tsx
import { useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useCriticalIncidentsDetail } from '../hooks/useCriticalIncidentsDetail';
import type {
  CriticalIncident,
  CriticalIncidentRequest,
  SeverityLabel,
  IncidentStatus,
} from '../types';
import {
  TIME_RANGE_OPTIONS,
  SEVERITY_OPTIONS,
  STATUS_OPTIONS,
  ASSIGNED_OPTIONS,
  getSevClass,
  getStatusClass,
} from '../types';

// ─── Debounce hook ───────────────────────────────────────────
function useDebounce<T>(value: T, delay = 500): T {
  const [dv, setDv]   = useState(value);
  const timer         = useRef<ReturnType<typeof setTimeout>>();
  const prev          = useRef(value);
  if (value !== prev.current) {
    clearTimeout(timer.current);
    timer.current = setTimeout(() => setDv(value), delay);
    prev.current  = value;
  }
  return dv;
}

// ─── Badge components ─────────────────────────────────────────
function SevBadge({ label, title }: { label: SeverityLabel; title: string }) {
  return <span className={`b-type ${getSevClass(label)}`}>{title}</span>;
}

function StatusBadge({ status, label }: { status: IncidentStatus; label: string }) {
  return <span className={`b-type ${getStatusClass(status)}`}>{label}</span>;
}

// ─── Skeleton loading rows ────────────────────────────────────
function SkeletonRows({ count = 10 }: { count?: number }) {
  const shimmer: React.CSSProperties = {
    background: 'linear-gradient(90deg,rgba(255,255,255,0.04) 25%,rgba(255,255,255,0.09) 50%,rgba(255,255,255,0.04) 75%)',
    backgroundSize: '400px 100%',
    animation: 'ci-shimmer 1.5s infinite',
    borderRadius: 4,
    height: 12,
    display: 'inline-block',
  };
  return (
    <>
      {Array.from({ length: count }).map((_, i) => (
        <tr key={i}>
          <td style={tdStyle}><span style={{ ...shimmer, width: 110 }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 220 }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 80  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 90  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 60  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 80  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 75  }} /></td>
          <td style={tdStyle} />
        </tr>
      ))}
    </>
  );
}

// ─── Shared td style ─────────────────────────────────────────
const tdStyle: React.CSSProperties = {
  padding: '14px 16px',
  fontSize: '0.82rem',
  borderBottom: '1px solid rgba(255,255,255,0.04)',
};

// ─── Pagination helper ────────────────────────────────────────
function pageRange(cur: number, total: number): (number | '…')[] {
  if (total <= 7) return Array.from({ length: total }, (_, i) => i + 1);
  if (cur <= 4)          return [1, 2, 3, 4, 5, '…', total];
  if (cur >= total - 3)  return [1, '…', total - 4, total - 3, total - 2, total - 1, total];
  return [1, '…', cur - 1, cur, cur + 1, '…', total];
}

// ─── Expandable detail panel ──────────────────────────────────
function DetailPanel({ inc }: { inc: CriticalIncident }) {
  const fields: [string, string | number | undefined][] = [
    ['Incident ID',       inc.incident_id],
    ['Created At',        inc.created_at ? formatTs(inc.created_at) : undefined],
    ['Updated At',        inc.updated_at ? formatTs(inc.updated_at) : undefined],
    ['Description',       inc.description],
    ['Source',            inc.source],
    ['Affected Hosts',    inc.affected_ips],
    ['Tags',              inc.tags],
    ['MITRE Technique',   inc.mitre_technique_id
      ? `${inc.mitre_technique_id}${inc.mitre_technique_name ? ' · ' + inc.mitre_technique_name : ''}`
      : undefined],
    ['MITRE Tactic',      inc.mitre_tactic_id
      ? `${inc.mitre_tactic_id}${inc.mitre_tactic_name ? ' · ' + inc.mitre_tactic_name : ''}`
      : undefined],
    ['Doc ID',            inc.id],
  ];

  return (
    <tr>
      <td colSpan={8} style={{ padding: 0, borderBottom: '1px solid rgba(255,255,255,0.06)' }}>
        <div style={{
          background: 'rgba(0,0,0,0.3)',
          padding: '14px 20px',
          display: 'grid',
          gridTemplateColumns: 'repeat(auto-fill,minmax(240px,1fr))',
          gap: '10px 20px',
          fontFamily: "'JetBrains Mono',monospace",
          fontSize: '0.78rem',
        }}>
          {fields.filter(([, v]) => v !== undefined && v !== '').map(([k, v]) => (
            <div key={k}>
              <div style={{ color: '#8b96a5', fontSize: '0.7rem', marginBottom: 3, letterSpacing: '0.5px' }}>
                {k}
              </div>
              <div style={{ color: '#c8d6e5', wordBreak: 'break-all' }}>{String(v)}</div>
            </div>
          ))}
        </div>
      </td>
    </tr>
  );
}

// ─── Main component ───────────────────────────────────────────
export default function CriticalIncidentsDetailPage() {
  const navigate = useNavigate();

  // Filter state
  const [searchInput, setSearchInput] = useState('');
  const [timeRange,   setTimeRange]   = useState('24h');
  const [severity,    setSeverity]    = useState('');
  const [status,      setStatus]      = useState('');
  const [assigned,    setAssigned]    = useState('');
  const [page,        setPage]        = useState(1);
  const [pageSize]                    = useState(25);
  const [expandedId,  setExpandedId]  = useState<string | null>(null);

  const search = useDebounce(searchInput);

  // Reset page kalau filter berubah
  const setFilter = <T,>(setter: (v: T) => void) => (v: T) => {
    setter(v);
    setPage(1);
  };

  const req: CriticalIncidentRequest = {
    time_range: timeRange,
    search:     search    || undefined,
    severity:   severity  || undefined,
    status:     status    || undefined,
    assigned:   assigned  || undefined,
    page,
    page_size:  pageSize,
  };

  const { data, isFetching, isError } = useCriticalIncidentsDetail(req);

  const incidents  = data?.incidents   ?? [];
  const total      = data?.total       ?? 0;
  const totalPages = data?.total_pages ?? 1;
  const tookMs     = data?.took_ms     ?? 0;

  const handleViewInRecords = (inc: CriticalIncident, e: React.MouseEvent) => {
    e.stopPropagation();
    const qs = new URLSearchParams({
      incident_id: inc.incident_id || inc.id,
      created_at:  inc.created_at  || '',
    });
    navigate(`/detection/records?${qs.toString()}`);
  };

  const toggleExpand = (id: string) =>
    setExpandedId(prev => prev === id ? null : id);

  const timeLabel = TIME_RANGE_OPTIONS.find(o => o.value === timeRange)?.label.toLowerCase() ?? '';

  return (
    <>
      <style>{`
        @keyframes ci-shimmer {
          0%   { background-position: -400px 0 }
          100% { background-position:  400px 0 }
        }
        .ci-hover-row:hover td { background: rgba(255,255,255,0.03); }
      `}</style>

      <div className="det-wrap">

        {/* ── Back ── */}
        <button className="det-back-btn" onClick={() => navigate('/overview')}>
          ← Back
        </button>

        {/* ── Header ── */}
        <div className="det-header">
          <div>
            <div className="det-title">Critical Incidents</div>
            <div className="det-sub">
              {isFetching && incidents.length === 0 ? (
                'Loading…'
              ) : isError ? (
                <span style={{ color: '#ef4444' }}>Failed to load — check connection</span>
              ) : (
                <>
                  Total:{' '}
                  <strong style={{ color: '#c8d6e5' }}>{total.toLocaleString()}</strong>{' '}
                  active incidents in the {timeLabel}
                  {tookMs > 0 && (
                    <span style={{ color: '#8b96a5', marginLeft: 8 }}>· {tookMs}ms</span>
                  )}
                  {' '}— Click any row to expand detail
                </>
              )}
            </div>
          </div>
          <button className="det-export" onClick={() => alert('Export CSV — coming soon')}>
            ⬆ Export
          </button>
        </div>

        {/* ── Toolbar ── */}
        <div className="det-toolbar">

          {/* Search */}
          <div className="det-search-wrap">
            <span style={{ color: '#8b96a5' }}>🔍</span>
            <input
              type="text"
              placeholder="Search incidents…"
              value={searchInput}
              onChange={e => { setSearchInput(e.target.value); setPage(1); }}
            />
            {searchInput && (
              <button
                onClick={() => { setSearchInput(''); setPage(1); }}
                style={{ background: 'none', border: 'none', color: '#8b96a5', cursor: 'pointer', fontSize: '1rem', lineHeight: 1, padding: 0 }}
              >×</button>
            )}
          </div>

          {/* Severity filter */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={severity}
            onChange={e => setFilter(setSeverity)(e.target.value)}
          >
            {SEVERITY_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>

          {/* Status filter */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={status}
            onChange={e => setFilter(setStatus)(e.target.value)}
          >
            {STATUS_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>

          {/* Assigned filter */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={assigned}
            onChange={e => setFilter(setAssigned)(e.target.value)}
          >
            {ASSIGNED_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>

          {/* Time range */}
          <select
            className="det-time-sel"
            value={timeRange}
            onChange={e => setFilter(setTimeRange)(e.target.value)}
          >
            {TIME_RANGE_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>
        </div>

        {/* ── Error banner ── */}
        {isError && (
          <div style={{
            padding: '16px 20px', marginBottom: 16, borderRadius: 8,
            background: 'rgba(239,68,68,0.1)', border: '1px solid rgba(239,68,68,0.3)',
            color: '#ef4444', fontFamily: "'JetBrains Mono',monospace", fontSize: '0.85rem',
          }}>
            ⚠ Failed to load incidents from OpenSearch. Check backend connection.
          </div>
        )}

        {/* ── Table ── */}
        <div className="det-table-wrap">
          <table className="det-table">
            <thead>
              <tr>
                <th>ID</th>
                <th>Incident</th>
                <th>Severity</th>
                <th>Assigned</th>
                <th>Open Since</th>
                <th>MITRE TTP</th>
                <th>Status</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {/* Loading skeleton */}
              {isFetching && incidents.length === 0 ? (
                <SkeletonRows count={pageSize} />

              /* Empty state */
              ) : incidents.length === 0 ? (
                <tr>
                  <td colSpan={8} style={{
                    padding: '60px 20px', textAlign: 'center',
                    color: '#8b96a5', fontFamily: "'JetBrains Mono',monospace", fontSize: '0.85rem',
                  }}>
                    <div style={{ fontSize: '2.5rem', marginBottom: 12, opacity: 0.2 }}>🔒</div>
                    <div style={{ fontWeight: 600, marginBottom: 6 }}>No incidents found</div>
                    <div style={{ fontSize: '0.76rem', opacity: 0.6 }}>
                      {search
                        ? `No results for "${search}"`
                        : 'No active incidents match current filters'}
                    </div>
                  </td>
                </tr>

              /* Data rows */
              ) : incidents.map(inc => (
                <>
                  <tr
                    key={inc.id}
                    className="ci-hover-row"
                    style={{ cursor: 'pointer', opacity: isFetching ? 0.6 : 1 }}
                    onClick={() => toggleExpand(inc.id)}
                  >
                    {/* ID */}
                    <td style={tdStyle} className="ip">
                      {inc.incident_id || inc.id}
                      {expandedId === inc.id && (
                        <span style={{ marginLeft: 6, color: '#a29bfe', fontSize: '0.72rem' }}>▾</span>
                      )}
                    </td>

                    {/* Incident title */}
                    <td style={{ ...tdStyle, maxWidth: 280, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
                      title={inc.title}>
                      {inc.title || '—'}
                    </td>

                    {/* Severity */}
                    <td style={tdStyle}>
                      <SevBadge label={inc.severity_label} title={inc.severity_title} />
                    </td>

                    {/* Assigned */}
                    <td style={{ ...tdStyle, color: inc.assignee_name === '— Unassigned —' ? '#8b96a5' : '#c8d6e5' }}>
                      {inc.assignee_name}
                    </td>

                    {/* Open Since */}
                    <td style={{ ...tdStyle, whiteSpace: 'nowrap' }}>
                      {inc.open_since || '—'}
                    </td>

                    {/* MITRE TTP */}
                    <td style={tdStyle}>
                      {inc.mitre_technique_id ? (
                        <a
                          href={`https://attack.mitre.org/techniques/${inc.mitre_technique_id.replace('.', '/')}`}
                          target="_blank"
                          rel="noreferrer"
                          onClick={e => e.stopPropagation()}
                          style={{ color: '#a29bfe', textDecoration: 'none', fontSize: '0.8rem' }}
                          title={inc.mitre_technique_name}
                        >
                          {inc.mitre_technique_id}
                        </a>
                      ) : (
                        <span style={{ color: '#8b96a5' }}>—</span>
                      )}
                    </td>

                    {/* Status */}
                    <td style={tdStyle}>
                      <StatusBadge status={inc.status} label={inc.status_label} />
                    </td>

                    {/* View in Records */}
                    <td style={tdStyle} onClick={e => e.stopPropagation()}>
                      <button
                        className="det-view-btn"
                        onClick={e => handleViewInRecords(inc, e)}
                      >
                        🔗 View in Records
                      </button>
                    </td>
                  </tr>

                  {/* Expanded detail row */}
                  {expandedId === inc.id && (
                    <DetailPanel key={`${inc.id}-detail`} inc={inc} />
                  )}
                </>
              ))}
            </tbody>
          </table>
        </div>

        {/* ── Footer / Pagination ── */}
        <div className="det-footer">
          <span>
            {total > 0
              ? `Showing ${((page - 1) * pageSize) + 1}–${Math.min(page * pageSize, total)} of ${total.toLocaleString()} active incidents`
              : 'No incidents'}
          </span>

          <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
            <button
              className="det-page-btn"
              onClick={() => setPage(p => Math.max(1, p - 1))}
              disabled={page <= 1}
              style={{ opacity: page <= 1 ? 0.35 : 1 }}
            >
              Previous
            </button>

            {pageRange(page, totalPages).map((p, i) =>
              p === '…' ? (
                <span key={`e${i}`} style={{ color: '#8b96a5', padding: '0 4px' }}>…</span>
              ) : (
                <button
                  key={p}
                  className={`det-page-btn${p === page ? ' active' : ''}`}
                  onClick={() => setPage(p as number)}
                >
                  {p}
                </button>
              )
            )}

            <button
              className="det-page-btn"
              onClick={() => setPage(p => Math.min(totalPages, p + 1))}
              disabled={page >= totalPages}
              style={{ opacity: page >= totalPages ? 0.35 : 1 }}
            >
              Next
            </button>
          </div>
        </div>

      </div>
    </>
  );
}

// ─── Helpers ─────────────────────────────────────────────────
function formatTs(ts: string): string {
  if (!ts) return '—';
  try {
    const d   = new Date(ts);
    const pad = (n: number) => String(n).padStart(2, '0');
    return (
      `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ` +
      `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
    );
  } catch {
    return ts;
  }
}
