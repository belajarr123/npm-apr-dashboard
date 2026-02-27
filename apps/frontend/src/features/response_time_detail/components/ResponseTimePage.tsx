// components/ResponseTimePage.tsx
import { useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useResponseTime } from '../hooks/useResponseTime';
import type { ResponseTimeItem, ResponseTimeRequest } from '../types';
import {
  TIME_RANGE_OPTIONS, METHOD_OPTIONS, STATUS_OPTIONS, LATENCY_OPTIONS,
  getStatusClass, getLatencyColor, getMethodColor,
  formatLatency, formatBytes, formatTimeOnly, formatTimeFull,
} from '../types';

// ─── Debounce ─────────────────────────────────────────────────
function useDebounce<T>(value: T, delay = 500): T {
  const [dv, setDv] = useState(value);
  const timer       = useRef<ReturnType<typeof setTimeout>>();
  const prev        = useRef(value);
  if (value !== prev.current) {
    clearTimeout(timer.current);
    timer.current = setTimeout(() => setDv(value), delay);
    prev.current  = value;
  }
  return dv;
}

// ─── Shared td style ──────────────────────────────────────────
const td: React.CSSProperties = {
  padding: '14px 16px',
  fontSize: '0.82rem',
  borderBottom: '1px solid rgba(255,255,255,0.04)',
};

// ─── Stat pill (avg / p95 / p99) ──────────────────────────────
function StatPill({ label, value, color }: { label: string; value: number; color: string }) {
  return (
    <div style={{
      display: 'flex', flexDirection: 'column', alignItems: 'center',
      padding: '8px 20px',
      background: 'rgba(255,255,255,0.04)',
      border: '1px solid rgba(255,255,255,0.08)',
      borderRadius: 8,
      minWidth: 100,
    }}>
      <span style={{ color: '#8b96a5', fontSize: '0.7rem', letterSpacing: '1px', textTransform: 'uppercase', marginBottom: 4 }}>{label}</span>
      <span style={{ color, fontWeight: 700, fontSize: '1.1rem', fontFamily: "'JetBrains Mono',monospace" }}>
        {value > 0 ? formatLatency(value) : '—'}
      </span>
    </div>
  );
}

// ─── Method badge ─────────────────────────────────────────────
function MethodBadge({ method }: { method: string }) {
  return (
    <span style={{
      display: 'inline-block',
      padding: '2px 8px',
      borderRadius: 4,
      fontSize: '0.72rem',
      fontWeight: 700,
      fontFamily: "'JetBrains Mono',monospace",
      color: getMethodColor(method),
      background: `${getMethodColor(method)}18`,
      border: `1px solid ${getMethodColor(method)}30`,
      letterSpacing: '0.5px',
    }}>
      {method}
    </span>
  );
}

// ─── Status badge ─────────────────────────────────────────────
function StatusBadge({ code }: { code: number }) {
  if (!code) return <span style={{ color: '#8b96a5' }}>—</span>;
  return <span className={`b-type ${getStatusClass(code)}`}>{code}</span>;
}

// ─── Latency display (color-coded, matching widget exactly) ───
function LatencyDisplay({ ms }: { ms: number }) {
  const color  = getLatencyColor(ms);
  const isSlow = ms >= 500;
  return (
    <span style={{ color, fontWeight: isSlow ? 700 : 400, fontFamily: "'JetBrains Mono',monospace" }}>
      {formatLatency(ms)}
    </span>
  );
}

// ─── Skeleton rows ────────────────────────────────────────────
function SkeletonRows({ count = 10 }: { count?: number }) {
  const shimmer: React.CSSProperties = {
    background: 'linear-gradient(90deg,rgba(255,255,255,0.04) 25%,rgba(255,255,255,0.09) 50%,rgba(255,255,255,0.04) 75%)',
    backgroundSize: '400px 100%',
    animation: 'rt-shimmer 1.5s infinite',
    borderRadius: 4,
    height: 12,
    display: 'inline-block',
  };
  return (
    <>
      {Array.from({ length: count }).map((_, i) => (
        <tr key={i}>
          <td style={td}><span style={{ ...shimmer, width: 70  }} /></td>
          <td style={td}><span style={{ ...shimmer, width: 200 }} /></td>
          <td style={td}><span style={{ ...shimmer, width: 40  }} /></td>
          <td style={td}><span style={{ ...shimmer, width: 40  }} /></td>
          <td style={td}><span style={{ ...shimmer, width: 60  }} /></td>
          <td style={td}><span style={{ ...shimmer, width: 90  }} /></td>
          <td style={td}><span style={{ ...shimmer, width: 90  }} /></td>
          <td style={td} />
        </tr>
      ))}
    </>
  );
}

// ─── Expandable detail panel ──────────────────────────────────
function DetailPanel({ r }: { r: ResponseTimeItem }) {
  const fields: [string, string | number | undefined][] = [
    ['Full Timestamp',  formatTimeFull(r.timestamp)],
    ['Server IP',       r.server_ip  ? `${r.server_ip}:${r.server_port || ''}` : undefined],
    ['Client Port',     r.client_port || undefined],
    ['Protocol',        r.protocol],
    ['Request Size',    r.request_size  ? formatBytes(r.request_size)  : undefined],
    ['Response Size',   r.response_size ? formatBytes(r.response_size) : undefined],
    ['User Agent',      r.user_agent],
    ['Referrer',        r.referrer],
    ['Community ID',    r.community_id],
    ['Zeek UID',        r.zeek_uid],
    ['ID',              r.id],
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
          {fields.filter(([, v]) => v !== undefined && v !== '' && v !== 0).map(([k, v]) => (
            <div key={k}>
              <div style={{ color: '#8b96a5', fontSize: '0.7rem', marginBottom: 3, letterSpacing: '0.5px' }}>{k}</div>
              <div style={{ color: '#c8d6e5', wordBreak: 'break-all' }}>{String(v)}</div>
            </div>
          ))}
        </div>
      </td>
    </tr>
  );
}

// ─── Pagination helper ────────────────────────────────────────
function pageRange(cur: number, total: number): (number | '…')[] {
  if (total <= 7) return Array.from({ length: total }, (_, i) => i + 1);
  if (cur <= 4)          return [1, 2, 3, 4, 5, '…', total];
  if (cur >= total - 3)  return [1, '…', total-4, total-3, total-2, total-1, total];
  return [1, '…', cur-1, cur, cur+1, '…', total];
}

// ─── Main component ───────────────────────────────────────────
export default function ResponseTimePage() {
  const navigate = useNavigate();

  // Filters
  const [searchInput, setSearchInput] = useState('');
  const [timeRange,   setTimeRange]   = useState('24h');
  const [method,      setMethod]      = useState('');
  const [statusCode,  setStatusCode]  = useState('');
  const [latency,     setLatency]     = useState('');
  const [page,        setPage]        = useState(1);
  const [pageSize]                    = useState(25);
  const [expandedId,  setExpandedId]  = useState<string | null>(null);

  const search = useDebounce(searchInput);

  const setFilter = <T,>(setter: (v: T) => void) => (v: T) => {
    setter(v);
    setPage(1);
  };

  const req: ResponseTimeRequest = {
    time_range:  timeRange,
    search:      search      || undefined,
    method:      method      || undefined,
    status_code: statusCode  || undefined,
    latency:     latency     || undefined,
    page,
    page_size:   pageSize,
  };

  const { data, isFetching, isError } = useResponseTime(req);

  const requests   = data?.requests    ?? [];
  const total      = data?.total       ?? 0;
  const totalPages = data?.total_pages ?? 1;
  const tookMs     = data?.took_ms     ?? 0;
  const avgLatency = data?.avg_latency_ms ?? 0;
  const p95        = data?.p95_latency_ms ?? 0;
  const p99        = data?.p99_latency_ms ?? 0;

  const handleViewInRecords = (r: ResponseTimeItem, e: React.MouseEvent) => {
    e.stopPropagation();
    const qs = new URLSearchParams({
      src_ip:    r.client_ip,
      dest_ip:   r.server_ip,
      timestamp: r.timestamp,
    });
    navigate(`/detection/records?${qs.toString()}`);
  };

  const timeLabel = TIME_RANGE_OPTIONS.find(o => o.value === timeRange)?.label.toLowerCase() ?? '';

  return (
    <>
      <style>{`
        @keyframes rt-shimmer {
          0%   { background-position: -400px 0 }
          100% { background-position:  400px 0 }
        }
        .rt-row:hover td { background: rgba(255,255,255,0.03); }
      `}</style>

      <div className="det-wrap">

        {/* ── Back ── */}
        <button className="det-back-btn" onClick={() => navigate('/overview')}>
          ← Back
        </button>

        {/* ── Header ── */}
        <div className="det-header">
          <div>
            <div className="det-title">Response Time</div>
            <div className="det-sub">
              {isFetching && requests.length === 0 ? 'Loading…' : isError ? (
                <span style={{ color: '#ef4444' }}>Failed to load — check connection</span>
              ) : (
                <>
                  Total:{' '}
                  <strong style={{ color: '#c8d6e5' }}>{total.toLocaleString()}</strong>{' '}
                  requests in the {timeLabel}
                  {avgLatency > 0 && (
                    <> · Avg <strong style={{ color: getLatencyColor(avgLatency) }}>{formatLatency(avgLatency)}</strong></>
                  )}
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

        {/* ── Latency stat pills ── */}
        {(avgLatency > 0 || p95 > 0) && (
          <div style={{ display: 'flex', gap: 12, marginBottom: 20 }}>
            <StatPill label="AVG"   value={avgLatency} color={getLatencyColor(avgLatency)} />
            <StatPill label="P95"   value={p95}        color={getLatencyColor(p95)}        />
            <StatPill label="P99"   value={p99}        color={getLatencyColor(p99)}        />
          </div>
        )}

        {/* ── Toolbar ── */}
        <div className="det-toolbar">

          {/* Search */}
          <div className="det-search-wrap">
            <span style={{ color: '#8b96a5' }}>🔍</span>
            <input
              type="text"
              placeholder="Search endpoint or service…"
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

          {/* Method filter */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={method}
            onChange={e => setFilter(setMethod)(e.target.value)}
          >
            {METHOD_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>

          {/* Status code filter */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={statusCode}
            onChange={e => setFilter(setStatusCode)(e.target.value)}
          >
            {STATUS_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>

          {/* Latency filter */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={latency}
            onChange={e => setFilter(setLatency)(e.target.value)}
          >
            {LATENCY_OPTIONS.map(o => (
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
            ⚠ Failed to load HTTP request logs from OpenSearch. Check backend connection.
          </div>
        )}

        {/* ── Table ── */}
        <div className="det-table-wrap">
          <table className="det-table">
            <thead>
              <tr>
                <th>Time</th>
                <th>Endpoint</th>
                <th>Method</th>
                <th>Status</th>
                <th>Latency</th>
                <th>Service</th>
                <th>Client IP</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>

              {/* Loading */}
              {isFetching && requests.length === 0 ? (
                <SkeletonRows count={pageSize} />

              /* Empty */
              ) : requests.length === 0 ? (
                <tr>
                  <td colSpan={8} style={{
                    padding: '60px 20px', textAlign: 'center',
                    color: '#8b96a5', fontFamily: "'JetBrains Mono',monospace", fontSize: '0.85rem',
                  }}>
                    <div style={{ fontSize: '2.5rem', marginBottom: 12, opacity: 0.2 }}>📡</div>
                    <div style={{ fontWeight: 600, marginBottom: 6 }}>No requests found</div>
                    <div style={{ fontSize: '0.76rem', opacity: 0.6 }}>
                      {search ? `No results for "${search}"` : 'No HTTP logs match current filters'}
                    </div>
                  </td>
                </tr>

              /* Rows */
              ) : requests.map(r => (
                <>
                  <tr
                    key={r.id}
                    className="rt-row"
                    style={{ cursor: 'pointer', opacity: isFetching ? 0.6 : 1 }}
                    onClick={() => setExpandedId(prev => prev === r.id ? null : r.id)}
                  >
                    {/* Time — hanya HH:MM:SS sesuai widget */}
                    <td style={td}>
                      <span style={{ whiteSpace: 'nowrap', color: '#8b96a5' }}>
                        {formatTimeOnly(r.timestamp)}
                      </span>
                      {expandedId === r.id && (
                        <span style={{ marginLeft: 6, color: '#a29bfe', fontSize: '0.72rem' }}>▾</span>
                      )}
                    </td>

                    {/* Endpoint — monospace, truncated */}
                    <td style={td}>
                      <span
                        className="ip"
                        style={{
                          display: 'inline-block', maxWidth: 280,
                          overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap',
                        }}
                        title={r.endpoint}
                      >
                        {r.endpoint}
                      </span>
                    </td>

                    {/* Method */}
                    <td style={td}><MethodBadge method={r.method} /></td>

                    {/* Status */}
                    <td style={td}><StatusBadge code={r.status_code} /></td>

                    {/* Latency — color-coded sesuai widget */}
                    <td style={td}><LatencyDisplay ms={r.latency_ms} /></td>

                    {/* Service */}
                    <td style={td}>{r.service || '—'}</td>

                    {/* Client IP */}
                    <td style={td} className="ip">{r.client_ip || '—'}</td>

                    {/* Actions */}
                    <td style={td} onClick={e => e.stopPropagation()}>
                      <button
                        className="det-view-btn"
                        onClick={e => handleViewInRecords(r, e)}
                      >
                        🔗 View in Records
                      </button>
                    </td>
                  </tr>

                  {/* Expanded detail */}
                  {expandedId === r.id && (
                    <DetailPanel key={`${r.id}-detail`} r={r} />
                  )}
                </>
              ))}
            </tbody>
          </table>
        </div>

        {/* ── Footer pagination ── */}
        <div className="det-footer">
          <span>
            {total > 0
              ? `Showing ${((page-1)*pageSize)+1}–${Math.min(page*pageSize, total)} of ${total.toLocaleString()} requests`
              : 'No requests'}
          </span>

          <div style={{ display: 'flex', gap: 6, alignItems: 'center' }}>
            <button
              className="det-page-btn"
              onClick={() => setPage(p => Math.max(1, p - 1))}
              disabled={page <= 1}
              style={{ opacity: page <= 1 ? 0.35 : 1 }}
            >Previous</button>

            {pageRange(page, totalPages).map((p, i) =>
              p === '…' ? (
                <span key={`e${i}`} style={{ color: '#8b96a5', padding: '0 4px' }}>…</span>
              ) : (
                <button
                  key={p}
                  className={`det-page-btn${p === page ? ' active' : ''}`}
                  onClick={() => setPage(p as number)}
                >{p}</button>
              )
            )}

            <button
              className="det-page-btn"
              onClick={() => setPage(p => Math.min(totalPages, p + 1))}
              disabled={page >= totalPages}
              style={{ opacity: page >= totalPages ? 0.35 : 1 }}
            >Next</button>
          </div>
        </div>

      </div>
    </>
  );
}
