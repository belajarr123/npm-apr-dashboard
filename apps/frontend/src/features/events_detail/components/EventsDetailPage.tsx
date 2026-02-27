// components/EventsDetailPage.tsx
import { useCallback, useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useEventsDetail } from '../hooks/useEventsDetail';
import type { EventDetail, EventsDetailRequest, SeverityLabel } from '../types';
import {
  TIME_RANGE_OPTIONS, SEVERITY_OPTIONS, SOURCE_OPTIONS,
  getEventTypeClass, getSevClass,
} from '../types';

// ─── Debounce hook ───────────────────────────────────────────
function useDebounce<T>(value: T, delay = 400): T {
  const [dv, setDv] = useState(value);
  const timer = useRef<ReturnType<typeof setTimeout>>();
  const prev = useRef(value);
  if (value !== prev.current) {
    clearTimeout(timer.current);
    timer.current = setTimeout(() => setDv(value), delay);
    prev.current = value;
  }
  return dv;
}

// ─── Severity dot component ──────────────────────────────────
function SevBadge({ label }: { label: SeverityLabel }) {
  return (
    <span className={`b-type ${getSevClass(label)}`}>
      {label.charAt(0).toUpperCase() + label.slice(1)}
    </span>
  );
}

// ─── Event type badge ────────────────────────────────────────
function TypeBadge({ evType }: { evType: string }) {
  const display = evType.length > 16 ? evType.slice(0, 14) + '…' : evType;
  return (
    <span className={`b-type ${getEventTypeClass(evType)}`} title={evType}>
      {display}
    </span>
  );
}

// ─── Source badge ────────────────────────────────────────────
function SourceBadge({ source }: { source: 'Suricata' | 'Zeek' }) {
  const style: React.CSSProperties =
    source === 'Suricata'
      ? { color: '#f97316', fontWeight: 600 }
      : { color: '#00b8d4', fontWeight: 600 };
  return <span style={style}>{source}</span>;
}


// ─── Skeleton row ────────────────────────────────────────────
function SkeletonRows({ count = 10 }: { count?: number }) {
  const shimmer: React.CSSProperties = {
    background: 'linear-gradient(90deg,rgba(255,255,255,0.04) 25%,rgba(255,255,255,0.09) 50%,rgba(255,255,255,0.04) 75%)',
    backgroundSize: '400px 100%',
    animation: 'ed-shimmer 1.5s infinite',
    borderRadius: 4,
    height: 12,
    display: 'inline-block',
  };
  return (
    <>
      {Array.from({ length: count }).map((_, i) => (
        <tr key={i}>
          <td className="det-table-td"><span style={{ ...shimmer, width: 120 }} /></td>
          <td className="det-table-td"><span style={{ ...shimmer, width: 60 }} /></td>
          <td className="det-table-td"><span style={{ ...shimmer, width: 80 }} /></td>
          <td className="det-table-td"><span style={{ ...shimmer, width: 60 }} /></td>
          <td className="det-table-td"><span style={{ ...shimmer, width: 100 }} /></td>
          <td className="det-table-td"><span style={{ ...shimmer, width: 100 }} /></td>
          <td className="det-table-td"><span style={{ ...shimmer, width: 70 }} /></td>
          <td className="det-table-td" />
        </tr>
      ))}
    </>
  );
}

// ─── Pagination helper ───────────────────────────────────────
function pageRange(cur: number, total: number): (number | '…')[] {
  if (total <= 7) return Array.from({ length: total }, (_, i) => i + 1);
  if (cur <= 4)       return [1, 2, 3, 4, 5, '…', total];
  if (cur >= total - 3) return [1, '…', total - 4, total - 3, total - 2, total - 1, total];
  return [1, '…', cur - 1, cur, cur + 1, '…', total];
}

// ─── Expandable detail row ───────────────────────────────────
function DetailRow({ ev }: { ev: EventDetail }) {
  const fields: [string, string | number | undefined][] = [
    ['ID',              ev.id],
    ['Log Type',        ev.log_type],
    ['Src Port',        ev.src_port || '-'],
    ['Dest Port',       ev.dest_port || '-'],
    ['Alert Signature', ev.alert_signature],
    ['Community ID',    ev.community_id],
    ['Zeek UID',        ev.zeek_uid],
    ['Country',         ev.src_country],
    ['MITRE Tactic',   ev.tactic_name],
    ['MITRE Technique', ev.technique_name],
  ];
  return (
    <tr>
      <td colSpan={8} style={{ padding: 0, borderBottom: '1px solid rgba(255,255,255,0.06)' }}>
        <div style={{
          background: 'rgba(0,0,0,0.3)',
          padding: '14px 20px',
          display: 'grid',
          gridTemplateColumns: 'repeat(auto-fill,minmax(220px,1fr))',
          gap: '10px 20px',
          fontFamily: "'JetBrains Mono',monospace",
          fontSize: '0.78rem',
        }}>
          {fields.filter(([, v]) => v !== undefined && v !== '' && v !== 0).map(([k, v]) => (
            <div key={k}>
              <div style={{ color: '#8b96a5', fontSize: '0.72rem', marginBottom: 3, letterSpacing: '0.5px' }}>{k}</div>
              <div style={{ color: '#c8d6e5', wordBreak: 'break-all' }}>{String(v)}</div>
            </div>
          ))}
        </div>
      </td>
    </tr>
  );
}

// ─── Main EventsDetailPage ───────────────────────────────────
export default function EventsDetailPage() {
  const navigate = useNavigate();

  // Filter state
  const [searchInput, setSearchInput] = useState('');
  const [timeRange, setTimeRange]     = useState('24h');
  const [severity, setSeverity]       = useState('');
  const [source, setSource]           = useState('');
  const [page, setPage]               = useState(1);
  const [pageSize]                    = useState(25);
  const [expandedId, setExpandedId]   = useState<string | null>(null);

  const search = useDebounce(searchInput, 500);

  const req: EventsDetailRequest = {
    time_range: timeRange,
    search:     search || undefined,
    severity:   severity || undefined,
    source:     source   || undefined,
    page,
    page_size:  pageSize,
  };

  const { data, isFetching, isError } = useEventsDetail(req);

  const events     = data?.events ?? [];
  const total      = data?.total  ?? 0;
  const totalPages = data?.total_pages ?? 1;
  const tookMs     = data?.took_ms ?? 0;

  const handleFilterChange = useCallback(<T,>(setter: (v: T) => void) => (v: T) => {
    setter(v);
    setPage(1);
  }, []);

  const handleViewInRecords = (ev: EventDetail) => {
    // Navigate ke Records page dengan pre-filled filter
    const qs = new URLSearchParams({
      src_ip: ev.src_ip,
      dest_ip: ev.dest_ip,
      timestamp: ev.timestamp,
    });
    navigate(`/detection/records?${qs.toString()}`);
  };

  const toggleExpand = (id: string) =>
    setExpandedId(prev => prev === id ? null : id);

  return (
    <>
      {/* Inject keyframe animation */}
      <style>{`
        @keyframes ed-shimmer {
          0%   { background-position: -400px 0 }
          100% { background-position:  400px 0 }
        }
        .det-table-td { padding: 14px 16px; font-size: 0.82rem; border-bottom: 1px solid rgba(255,255,255,0.04); }
        .det-table tr:hover .det-table-td { background: rgba(255,255,255,0.03); }
      `}</style>

      <div className="det-wrap">

        {/* ── Back button ── */}
        <button className="det-back-btn" onClick={() => navigate('/overview')}>
          ← Back
        </button>

        {/* ── Header ── */}
        <div className="det-header">
          <div>
            <div className="det-title">All Events</div>
            <div className="det-sub">
              {isFetching ? (
                'Loading…'
              ) : isError ? (
                <span style={{ color: '#ef4444' }}>Failed to load — check connection</span>
              ) : (
                <>
                  Total:{' '}
                  <strong style={{ color: '#c8d6e5' }}>
                    {total.toLocaleString()}
                  </strong>{' '}
                  events in the {TIME_RANGE_OPTIONS.find(t => t.value === timeRange)?.label.toLowerCase()}
                  {tookMs > 0 && (
                    <span style={{ color: '#8b96a5', marginLeft: 8 }}>· {tookMs}ms</span>
                  )}
                  {' '}— Click any row to expand detail
                </>
              )}
            </div>
          </div>
          <button
            className="det-export"
            onClick={() => alert('Export CSV — coming soon')}
          >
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
              placeholder="Search by IP, signature, protocol…"
              value={searchInput}
              onChange={e => { setSearchInput(e.target.value); setPage(1); }}
            />
            {searchInput && (
              <button
                onClick={() => { setSearchInput(''); setPage(1); }}
                style={{ background: 'none', border: 'none', color: '#8b96a5', cursor: 'pointer', fontSize: '1rem', lineHeight: 1 }}
              >
                ×
              </button>
            )}
          </div>

          {/* Severity filter */}
          <select
            className="det-filter-btn"
            style={{ cursor: 'pointer' }}
            value={severity}
            onChange={e => handleFilterChange(setSeverity)(e.target.value)}
          >
            {SEVERITY_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>

          {/* Source filter */}
          <select
            className="det-filter-btn"
            style={{ cursor: 'pointer' }}
            value={source}
            onChange={e => handleFilterChange(setSource)(e.target.value)}
          >
            {SOURCE_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>

          {/* Time range */}
          <select
            className="det-time-sel"
            value={timeRange}
            onChange={e => handleFilterChange(setTimeRange)(e.target.value)}
          >
            {TIME_RANGE_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>
        </div>

        {/* ── Error state ── */}
        {isError && (
          <div style={{
            padding: '20px',
            background: 'rgba(239,68,68,0.1)',
            border: '1px solid rgba(239,68,68,0.3)',
            borderRadius: 8,
            color: '#ef4444',
            fontFamily: "'JetBrains Mono',monospace",
            fontSize: '0.85rem',
            marginBottom: 16,
          }}>
            ⚠ Failed to load events from OpenSearch. Check backend connection.
          </div>
        )}

        {/* ── Table ── */}
        <div className="det-table-wrap">
          <table className="det-table">
            <thead>
              <tr>
                <th>Time</th>
                <th>Source</th>
                <th>Event Type</th>
                <th>Severity</th>
                <th>Source IP</th>
                <th>Dest IP</th>
                <th>Protocol</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {isFetching && events.length === 0 ? (
                <SkeletonRows count={pageSize} />
              ) : events.length === 0 ? (
                <tr>
                  <td
                    colSpan={8}
                    style={{
                      padding: '60px 20px',
                      textAlign: 'center',
                      color: '#8b96a5',
                      fontFamily: "'JetBrains Mono',monospace",
                      fontSize: '0.85rem',
                    }}
                  >
                    <div style={{ fontSize: '2rem', marginBottom: 12, opacity: 0.3 }}>📭</div>
                    <div>No events found</div>
                    <div style={{ fontSize: '0.75rem', marginTop: 6, opacity: 0.6 }}>
                      {search ? `No results for "${search}"` : 'Execute a query or adjust filters'}
                    </div>
                  </td>
                </tr>
              ) : (
                events.map(ev => (
                  <>
                    <tr
                      key={ev.id}
                      style={{ opacity: isFetching ? 0.6 : 1 }}
                      onClick={() => toggleExpand(ev.id)}
                    >
                      <td className="det-table-td" style={{ whiteSpace: 'nowrap' }}>
                        {formatTimestamp(ev.timestamp)}
                        {expandedId === ev.id && (
                          <span style={{ marginLeft: 6, color: '#a29bfe', fontSize: '0.75rem' }}>▾</span>
                        )}
                      </td>
                      <td className="det-table-td">
                        <SourceBadge source={ev.source} />
                      </td>
                      <td className="det-table-td">
                        <TypeBadge evType={ev.event_type} />
                      </td>
                      <td className="det-table-td">
                        <SevBadge label={ev.severity_label} />
                      </td>
                      <td className="det-table-td ip">{ev.src_ip || '—'}</td>
                      <td className="det-table-td ip">{ev.dest_ip || '—'}</td>
                      <td className="det-table-td">{ev.protocol || '—'}</td>
                      <td className="det-table-td" onClick={e => e.stopPropagation()}>
                        <button
                          className="det-view-btn"
                          onClick={() => handleViewInRecords(ev)}
                        >
                          🔗 View in Records
                        </button>
                      </td>
                    </tr>
                    {expandedId === ev.id && (
                      <DetailRow key={`${ev.id}-detail`} ev={ev} />
                    )}
                  </>
                ))
              )}
            </tbody>
          </table>
        </div>

        {/* ── Footer pagination ── */}
        <div className="det-footer">
          <span>
            {total > 0
              ? `Showing ${((page - 1) * pageSize) + 1}–${Math.min(page * pageSize, total)} of ${total.toLocaleString()} events`
              : 'No events'}
          </span>
          <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
            <button
              className="det-page-btn"
              onClick={() => setPage(p => Math.max(1, p - 1))}
              disabled={page <= 1}
              style={{ opacity: page <= 1 ? 0.4 : 1 }}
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
              style={{ opacity: page >= totalPages ? 0.4 : 1 }}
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
function formatTimestamp(ts: string): string {
  if (!ts) return '—';
  try {
    const d = new Date(ts);
    const pad = (n: number) => String(n).padStart(2, '0');
    return (
      `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ` +
      `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
    );
  } catch {
    return ts;
  }
}
