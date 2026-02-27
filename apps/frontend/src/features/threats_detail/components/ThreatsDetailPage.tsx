// components/ThreatsDetailPage.tsx
import { useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useThreatsDetail } from '../hooks/useThreatsDetail';
import type {
  ThreatDetail, ThreatDetailRequest,
  SeverityLabel, ActionLabel, ThreatType,
} from '../types';
import {
  TIME_RANGE_OPTIONS, SEVERITY_OPTIONS, CATEGORY_OPTIONS, ACTION_OPTIONS,
  getThreatTypeClass, getSevClass, getActionClass,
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
function ThreatTypeBadge({ type }: { type: ThreatType | string }) {
  const label = type.length > 14 ? type.slice(0, 12) + '…' : type;
  return (
    <span className={`b-type ${getThreatTypeClass(type)}`} title={type}>
      {label}
    </span>
  );
}

function SevBadge({ label }: { label: SeverityLabel }) {
  const cap = label.charAt(0).toUpperCase() + label.slice(1);
  return <span className={`b-type ${getSevClass(label)}`}>{cap}</span>;
}

function ActionBadge({ action }: { action: ActionLabel }) {
  const cap = action.charAt(0).toUpperCase() + action.slice(1);
  return <span className={`b-type ${getActionClass(action)}`}>{cap}</span>;
}

// ─── Skeleton loading rows ────────────────────────────────────
function SkeletonRows({ count = 10 }: { count?: number }) {
  const shimmer: React.CSSProperties = {
    background: 'linear-gradient(90deg,rgba(255,255,255,0.04) 25%,rgba(255,255,255,0.09) 50%,rgba(255,255,255,0.04) 75%)',
    backgroundSize: '400px 100%',
    animation: 'td-shimmer 1.5s infinite',
    borderRadius: 4,
    height: 12,
    display: 'inline-block',
  };
  return (
    <>
      {Array.from({ length: count }).map((_, i) => (
        <tr key={i}>
          <td style={tdStyle}><span style={{ ...shimmer, width: 120 }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 80  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 65  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 100 }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 100 }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 80  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 160 }} /></td>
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
  if (cur <= 4)         return [1, 2, 3, 4, 5, '…', total];
  if (cur >= total - 3) return [1, '…', total - 4, total - 3, total - 2, total - 1, total];
  return [1, '…', cur - 1, cur, cur + 1, '…', total];
}

// ─── Expandable detail panel ──────────────────────────────────
function DetailPanel({ t }: { t: ThreatDetail }) {
  const fields: [string, string | number | undefined][] = [
    ['Alert Signature', t.alert_signature],
    ['Community ID',    t.community_id],
    ['Src Port',        t.src_port  || '-'],
    ['Dest Port',       t.dest_port || '-'],
    ['Country',         t.src_country],
    ['ASN',             t.src_asn],
    ['MITRE Tactic',   t.tactic_id ? `${t.tactic_id} · ${t.tactic_name}` : t.tactic_name],
    ['MITRE Technique', t.technique_id ? `${t.technique_id} · ${t.technique_name}` : t.technique_name],
    ['Flow Bytes →',    t.flow_bytes_sent     ? fmtBytes(t.flow_bytes_sent)     : undefined],
    ['Flow Bytes ←',    t.flow_bytes_received ? fmtBytes(t.flow_bytes_received) : undefined],
    ['Flow Packets',    t.flow_packets        ? String(t.flow_packets)           : undefined],
    ['Rule Category',   t.threat_category],
    ['ID',              t.id],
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
          {fields.filter(([, v]) => v !== undefined && v !== '' && v !== '-').map(([k, v]) => (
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
export default function ThreatsDetailPage() {
  const navigate = useNavigate();

  // Filter state
  const [searchInput, setSearchInput] = useState('');
  const [timeRange,   setTimeRange]   = useState('24h');
  const [severity,    setSeverity]    = useState('');
  const [category,    setCategory]    = useState('');
  const [action,      setAction]      = useState('');
  const [page,        setPage]        = useState(1);
  const [pageSize]                    = useState(25);
  const [expandedId,  setExpandedId]  = useState<string | null>(null);

  const search = useDebounce(searchInput);

  // Reset page kalau filter berubah
  const setFilter = <T,>(setter: (v: T) => void) => (v: T) => {
    setter(v);
    setPage(1);
  };

  const req: ThreatDetailRequest = {
    time_range: timeRange,
    search:     search    || undefined,
    severity:   severity  || undefined,
    category:   category  || undefined,
    action:     action    || undefined,
    page,
    page_size:  pageSize,
  };

  const { data, isFetching, isError } = useThreatsDetail(req);

  const threats    = data?.threats     ?? [];
  const total      = data?.total       ?? 0;
  const totalPages = data?.total_pages ?? 1;
  const tookMs     = data?.took_ms     ?? 0;

  const handleViewInRecords = (t: ThreatDetail, e: React.MouseEvent) => {
    e.stopPropagation();
    const qs = new URLSearchParams({
      src_ip:     t.src_ip,
      dest_ip:    t.dest_ip,
      timestamp:  t.timestamp,
      ...(t.community_id ? { community_id: t.community_id } : {}),
    });
    navigate(`/detection/records?${qs.toString()}`);
  };

  const toggleExpand = (id: string) =>
    setExpandedId(prev => prev === id ? null : id);

  const timeLabel = TIME_RANGE_OPTIONS.find(o => o.value === timeRange)?.label.toLowerCase() ?? '';

  return (
    <>
      <style>{`
        @keyframes td-shimmer {
          0%   { background-position: -400px 0 }
          100% { background-position:  400px 0 }
        }
        .td-hover-row:hover td { background: rgba(255,255,255,0.03); }
      `}</style>

      <div className="det-wrap">

        {/* ── Back ── */}
        <button className="det-back-btn" onClick={() => navigate('/overview')}>
          ← Back
        </button>

        {/* ── Header ── */}
        <div className="det-header">
          <div>
            <div className="det-title">All Detections</div>
            <div className="det-sub">
              {isFetching && threats.length === 0 ? (
                'Loading…'
              ) : isError ? (
                <span style={{ color: '#ef4444' }}>Failed to load — check connection</span>
              ) : (
                <>
                  Total:{' '}
                  <strong style={{ color: '#c8d6e5' }}>{total.toLocaleString()}</strong>{' '}
                  detections in the {timeLabel}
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
              placeholder="Search detections…"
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

          {/* Category */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={category}
            onChange={e => setFilter(setCategory)(e.target.value)}
          >
            {CATEGORY_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>

          {/* Severity */}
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

          {/* Action */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={action}
            onChange={e => setFilter(setAction)(e.target.value)}
          >
            {ACTION_OPTIONS.map(o => (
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
            ⚠ Failed to load threat detections from OpenSearch. Check backend connection.
          </div>
        )}

        {/* ── Table ── */}
        <div className="det-table-wrap">
          <table className="det-table">
            <thead>
              <tr>
                <th>Time</th>
                <th>Type</th>
                <th>Severity</th>
                <th>Source IP</th>
                <th>Destination IP</th>
                <th>Action</th>
                <th>Description</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {/* Loading skeleton */}
              {isFetching && threats.length === 0 ? (
                <SkeletonRows count={pageSize} />

              /* Empty state */
              ) : threats.length === 0 ? (
                <tr>
                  <td colSpan={8} style={{
                    padding: '60px 20px', textAlign: 'center',
                    color: '#8b96a5', fontFamily: "'JetBrains Mono',monospace", fontSize: '0.85rem',
                  }}>
                    <div style={{ fontSize: '2.5rem', marginBottom: 12, opacity: 0.2 }}>🛡️</div>
                    <div style={{ fontWeight: 600, marginBottom: 6 }}>No detections found</div>
                    <div style={{ fontSize: '0.76rem', opacity: 0.6 }}>
                      {search
                        ? `No results for "${search}"`
                        : 'No threat detections match current filters'}
                    </div>
                  </td>
                </tr>

              /* Data rows */
              ) : threats.map(t => (
                <>
                  <tr
                    key={t.id}
                    className="td-hover-row"
                    style={{ cursor: 'pointer', opacity: isFetching ? 0.6 : 1 }}
                    onClick={() => toggleExpand(t.id)}
                  >
                    {/* Time */}
                    <td style={tdStyle}>
                      <span style={{ whiteSpace: 'nowrap' }}>
                        {formatTs(t.timestamp)}
                      </span>
                      {expandedId === t.id && (
                        <span style={{ marginLeft: 6, color: '#a29bfe', fontSize: '0.72rem' }}>▾</span>
                      )}
                    </td>

                    {/* Type */}
                    <td style={tdStyle}>
                      <ThreatTypeBadge type={t.threat_type} />
                    </td>

                    {/* Severity */}
                    <td style={tdStyle}>
                      <SevBadge label={t.severity_label} />
                    </td>

                    {/* Source IP */}
                    <td style={tdStyle} className="ip">{t.src_ip || '—'}</td>

                    {/* Destination IP */}
                    <td style={tdStyle} className="ip">{t.dest_ip || '—'}</td>

                    {/* Action */}
                    <td style={tdStyle}>
                      <ActionBadge action={t.action} />
                    </td>

                    {/* Description */}
                    <td style={{ ...tdStyle, maxWidth: 260, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
                      title={t.alert_signature}>
                      {t.description || '—'}
                    </td>

                    {/* View in Records */}
                    <td style={tdStyle} onClick={e => e.stopPropagation()}>
                      <button
                        className="det-view-btn"
                        onClick={e => handleViewInRecords(t, e)}
                      >
                        🔗 View in Records
                      </button>
                    </td>
                  </tr>

                  {/* Expanded detail row */}
                  {expandedId === t.id && (
                    <DetailPanel key={`${t.id}-detail`} t={t} />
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
              ? `Showing ${((page - 1) * pageSize) + 1}–${Math.min(page * pageSize, total)} of ${total.toLocaleString()} detections`
              : 'No detections'}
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

function fmtBytes(b: number): string {
  if (b < 1024)        return `${b} B`;
  if (b < 1024 * 1024) return `${(b / 1024).toFixed(1)} KB`;
  return `${(b / 1024 / 1024).toFixed(2)} MB`;
}
