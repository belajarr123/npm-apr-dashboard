// components/EventsHourDetailPage.tsx
import { useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useEventsHourDetail } from '../hooks/useEventsHourDetail';
import type { EventsHourRecord, EventsHourRequest } from '../types';
import {
  TIME_RANGE_OPTIONS,
  PIPELINE_OPTIONS,
  STATUS_OPTIONS,
  getStatusClass,
  getPipelineIcon,
  getHighSevColor,
  getDroppedColor,
  getRateColor,
  fmtNumber,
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

// ─── Skeleton rows ────────────────────────────────────────────
function SkeletonRows({ count = 10 }: { count?: number }) {
  const shimmer: React.CSSProperties = {
    background: 'linear-gradient(90deg,rgba(255,255,255,0.04) 25%,rgba(255,255,255,0.09) 50%,rgba(255,255,255,0.04) 75%)',
    backgroundSize: '400px 100%',
    animation: 'evh-shimmer 1.5s infinite',
    borderRadius: 4,
    height: 12,
    display: 'inline-block',
  };
  return (
    <>
      {Array.from({ length: count }).map((_, i) => (
        <tr key={i}>
          <td style={tdStyle}><span style={{ ...shimmer, width: 100 }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 110 }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 70  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 60  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 50  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 40  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 75  }} /></td>
          <td style={tdStyle} />
        </tr>
      ))}
    </>
  );
}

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

// ─── Summary metric card ──────────────────────────────────────
function MetricCard({ label, value, color, sub }: {
  label: string; value: string | number; color?: string; sub?: string
}) {
  return (
    <div style={{
      display: 'flex', flexDirection: 'column', alignItems: 'center',
      background: 'rgba(255,255,255,0.04)',
      border: `1px solid ${color ? color + '33' : 'rgba(255,255,255,0.08)'}`,
      borderRadius: 8,
      padding: '10px 18px',
      minWidth: 130,
    }}>
      <span style={{
        color: color ?? '#c8d6e5',
        fontSize: '1.35rem', fontWeight: 700,
        fontFamily: "'Rajdhani',sans-serif",
      }}>
        {typeof value === 'number' ? fmtNumber(value) : value}
      </span>
      <span style={{ color: '#8b96a5', fontSize: '0.7rem', letterSpacing: '0.5px', marginTop: 2 }}>
        {label}
      </span>
      {sub && <span style={{ color: '#8b96a5', fontSize: '0.65rem', marginTop: 1 }}>{sub}</span>}
    </div>
  );
}

// ─── Detail expand panel ──────────────────────────────────────
function DetailPanel({ r }: { r: EventsHourRecord }) {
  const fields: [string, string | number | undefined][] = [
    ['Hour Slot',       r.hour_slot],
    ['Hour Slot (ISO)', r.hour_slot_iso || undefined],
    ['Pipeline',        r.pipeline],
    ['Event Count',     r.event_count.toLocaleString()],
    ['Rate / sec',      `${r.rate_per_sec}/s`],
    ['High Sev',        r.high_sev_count.toLocaleString()],
    ['Med Sev',         r.med_sev_count?.toLocaleString() ?? '0'],
    ['Low Sev',         r.low_sev_count?.toLocaleString() ?? '0'],
    ['Dropped',         r.dropped_count.toLocaleString()],
    ['Drop Rate',       r.drop_rate ? `${r.drop_rate}%` : undefined],
    ['Top Category',    r.top_category || undefined],
    ['Status',          r.status_label],
    ['Record ID',       r.id],
  ];

  return (
    <tr>
      <td colSpan={8} style={{ padding: 0, borderBottom: '1px solid rgba(255,255,255,0.06)' }}>
        <div style={{
          background: 'rgba(0,0,0,0.3)',
          padding: '14px 20px',
          display: 'grid',
          gridTemplateColumns: 'repeat(auto-fill,minmax(200px,1fr))',
          gap: '10px 20px',
          fontFamily: "'JetBrains Mono',monospace",
          fontSize: '0.78rem',
        }}>
          {fields
            .filter(([, v]) => v !== undefined && v !== '' && v !== '0')
            .map(([k, v]) => (
              <div key={k as string}>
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

// ─── Mini bar — relative volume indicator ─────────────────────
function MiniBar({ value, max, color }: { value: number; max: number; color: string }) {
  const pct = max > 0 ? Math.min((value / max) * 100, 100) : 0;
  return (
    <div style={{ display: 'flex', alignItems: 'center', gap: 8 }}>
      <span>{fmtNumber(value)}</span>
      <div style={{
        height: 4, width: 60, background: 'rgba(255,255,255,0.08)',
        borderRadius: 2, overflow: 'hidden', flexShrink: 0,
      }}>
        <div style={{
          height: '100%',
          width: `${pct}%`,
          background: color,
          borderRadius: 2,
          transition: 'width 0.3s ease',
        }} />
      </div>
    </div>
  );
}

// ─── Main component ───────────────────────────────────────────
export default function EventsHourDetailPage() {
  const navigate = useNavigate();

  const [searchInput, setSearchInput] = useState('');
  const [timeRange,   setTimeRange]   = useState('24h');
  const [pipeline,    setPipeline]    = useState('');
  const [status,      setStatus]      = useState('');
  const [page,        setPage]        = useState(1);
  const [pageSize]                    = useState(25);
  const [expandedId,  setExpandedId]  = useState<string | null>(null);

  const search = useDebounce(searchInput);

  const setFilter = <T,>(setter: (v: T) => void) => (v: T) => {
    setter(v);
    setPage(1);
  };

  const req: EventsHourRequest = {
    time_range: timeRange,
    search:     search   || undefined,
    pipeline:   pipeline || undefined,
    status:     status   || undefined,
    page,
    page_size: pageSize,
  };

  const { data, isFetching, isError } = useEventsHourDetail(req);

  const records    = data?.records    ?? [];
  const total      = data?.total      ?? 0;
  const totalPages = data?.total_pages ?? 1;
  const tookMs     = data?.took_ms    ?? 0;

  // Max event count for mini bar scaling
  const maxEventCount = Math.max(...records.map(r => r.event_count), 1);

  const handleViewInRecords = (r: EventsHourRecord, e: React.MouseEvent) => {
    e.stopPropagation();
    const qs = new URLSearchParams({
      pipeline:  r.pipeline,
      hour_slot: r.hour_slot_iso || r.hour_slot,
    });
    navigate(`/detection/records?${qs.toString()}`);
  };

  const toggleExpand = (id: string) =>
    setExpandedId(prev => prev === id ? null : id);

  return (
    <>
      <style>{`
        @keyframes evh-shimmer {
          0%   { background-position: -400px 0 }
          100% { background-position:  400px 0 }
        }
        .evh-hover-row:hover td { background: rgba(255,255,255,0.03); }
      `}</style>

      <div className="det-wrap">

        {/* ── Back ── */}
        <button className="det-back-btn" onClick={() => navigate('/overview')}>
          ← Back
        </button>

        {/* ── Header ── */}
        <div className="det-header">
          <div>
            <div className="det-title">Events / Hour</div>
            <div className="det-sub">
              {isFetching && records.length === 0 ? (
                'Loading…'
              ) : isError ? (
                <span style={{ color: '#ef4444' }}>Failed to load — check connection</span>
              ) : (
                <>
                  Total:{' '}
                  <strong style={{ color: '#c8d6e5' }}>
                    {fmtNumber(data?.total_events_this_hour ?? 0)}
                  </strong>{' '}
                  events this hour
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

        {/* ── Summary cards ── */}
        {!isError && data && (
          <div style={{ display: 'flex', gap: 10, marginBottom: 20, flexWrap: 'wrap' }}>
            <MetricCard
              label="Events This Hour"
              value={data.total_events_this_hour}
              color="#6c5ce7"
            />
            <MetricCard
              label="High Severity"
              value={data.total_high_sev}
              color={data.total_high_sev > 0 ? '#ef4444' : undefined}
            />
            <MetricCard
              label="Dropped"
              value={data.total_dropped}
              color={data.total_dropped > 0 ? '#eab308' : undefined}
              sub={data.total_dropped > 0 ? 'check pipeline' : undefined}
            />
            <MetricCard
              label="Peak Rate"
              value={`${data.peak_rate_per_sec}/s`}
              color="#a29bfe"
            />
            <MetricCard
              label="Pipeline-Hour Records"
              value={total}
            />
          </div>
        )}

        {/* ── Toolbar ── */}
        <div className="det-toolbar">

          {/* Search */}
          <div className="det-search-wrap">
            <span style={{ color: '#8b96a5' }}>🔍</span>
            <input
              type="text"
              placeholder="Search pipeline or source…"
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

          {/* Pipeline */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={pipeline}
            onChange={e => setFilter(setPipeline)(e.target.value)}
          >
            {PIPELINE_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>

          {/* Status */}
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
            ⚠ Failed to load events-per-hour data from OpenSearch. Check backend connection.
          </div>
        )}

        {/* ── Table ── */}
        <div className="det-table-wrap">
          <table className="det-table">
            <thead>
              <tr>
                <th>Hour</th>
                <th>Pipeline</th>
                <th>Events</th>
                <th>Rate/sec</th>
                <th>High Sev</th>
                <th>Dropped</th>
                <th>Status</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {/* Loading */}
              {isFetching && records.length === 0 ? (
                <SkeletonRows count={pageSize} />

              /* Empty */
              ) : records.length === 0 ? (
                <tr>
                  <td colSpan={8} style={{
                    padding: '60px 20px', textAlign: 'center',
                    color: '#8b96a5', fontFamily: "'JetBrains Mono',monospace", fontSize: '0.85rem',
                  }}>
                    <div style={{ fontSize: '2.5rem', marginBottom: 12, opacity: 0.2 }}>📊</div>
                    <div style={{ fontWeight: 600, marginBottom: 6 }}>No pipeline records found</div>
                    <div style={{ fontSize: '0.76rem', opacity: 0.6 }}>
                      {search
                        ? `No results for "${search}"`
                        : 'No pipeline-hour records match current filters'}
                    </div>
                  </td>
                </tr>

              /* Data rows */
              ) : records.map(r => (
                <>
                  <tr
                    key={r.id}
                    className="evh-hover-row"
                    style={{
                      cursor: 'pointer',
                      opacity: isFetching ? 0.6 : 1,
                      // Subtle background tint untuk peak status
                      background: r.status === 'peak'
                        ? 'rgba(239,68,68,0.03)'
                        : r.status === 'elevated'
                        ? 'rgba(249,115,22,0.02)'
                        : undefined,
                    }}
                    onClick={() => toggleExpand(r.id)}
                  >
                    {/* Hour */}
                    <td style={{ ...tdStyle, whiteSpace: 'nowrap' }}>
                      {r.hour_slot}
                      {expandedId === r.id && (
                        <span style={{ marginLeft: 6, color: '#a29bfe', fontSize: '0.72rem' }}>▾</span>
                      )}
                    </td>

                    {/* Pipeline */}
                    <td style={tdStyle}>
                      <span style={{ marginRight: 6, fontSize: '0.85rem' }}>
                        {getPipelineIcon(r.pipeline)}
                      </span>
                      <span style={{ fontFamily: "'JetBrains Mono',monospace" }}>
                        {r.pipeline}
                      </span>
                    </td>

                    {/* Events — dengan mini bar */}
                    <td style={tdStyle}>
                      <MiniBar
                        value={r.event_count}
                        max={maxEventCount}
                        color={r.status === 'peak' ? '#ef4444' : '#6c5ce7'}
                      />
                    </td>

                    {/* Rate/sec */}
                    <td style={tdStyle}>
                      <span style={{
                        color: getRateColor(r.rate_per_sec, r.pipeline),
                        fontWeight: r.rate_per_sec >= 30 ? '600' : '400',
                      }}>
                        {r.rate_per_sec}/s
                      </span>
                    </td>

                    {/* High Sev */}
                    <td style={tdStyle}>
                      <span style={{
                        color: getHighSevColor(r.high_sev_count),
                        fontWeight: r.high_sev_count > 100 ? '600' : '400',
                      }}>
                        {fmtNumber(r.high_sev_count)}
                      </span>
                    </td>

                    {/* Dropped */}
                    <td style={tdStyle}>
                      <span style={{
                        color: getDroppedColor(r.dropped_count),
                        fontWeight: r.dropped_count > 0 ? '600' : '400',
                      }}>
                        {fmtNumber(r.dropped_count)}
                      </span>
                    </td>

                    {/* Status */}
                    <td style={tdStyle}>
                      <span className={`b-type ${getStatusClass(r.status)}`}>
                        {r.status_label}
                      </span>
                    </td>

                    {/* Actions */}
                    <td style={tdStyle} onClick={e => e.stopPropagation()}>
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

        {/* ── Footer / Pagination ── */}
        <div className="det-footer">
          <span>
            {total > 0
              ? `Showing ${((page - 1) * pageSize) + 1}–${Math.min(page * pageSize, total)} of ${total.toLocaleString()} pipeline-hour records`
              : 'No records'}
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
