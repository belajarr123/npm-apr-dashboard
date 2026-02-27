// components/ThroughputDetailPage.tsx
import { useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useThroughputDetail } from '../hooks/useThroughputDetail';
import type { ThroughputFlow, ThroughputDetailRequest } from '../types';
import {
  TIME_RANGE_OPTIONS,
  INTERFACE_OPTIONS,
  PROTOCOL_OPTIONS,
  DIRECTION_OPTIONS,
  THRESHOLD_OPTIONS,
  getMbpsColor,
  getMbpsWeight,
  fmtBytes,
  fmtMbps,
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

// ─── Skeleton loading rows ────────────────────────────────────
function SkeletonRows({ count = 10 }: { count?: number }) {
  const shimmer: React.CSSProperties = {
    background: 'linear-gradient(90deg,rgba(255,255,255,0.04) 25%,rgba(255,255,255,0.09) 50%,rgba(255,255,255,0.04) 75%)',
    backgroundSize: '400px 100%',
    animation: 'tp-shimmer 1.5s infinite',
    borderRadius: 4,
    height: 12,
    display: 'inline-block',
  };
  return (
    <>
      {Array.from({ length: count }).map((_, i) => (
        <tr key={i}>
          <td style={tdStyle}><span style={{ ...shimmer, width: 70  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 130 }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 100 }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 100 }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 75  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 60  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 60  }} /></td>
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

// ─── Expanded detail panel ────────────────────────────────────
function DetailPanel({ f }: { f: ThroughputFlow }) {
  const fields: [string, string | number | undefined][] = [
    ['Community ID',   f.community_id],
    ['Sensor',         f.sensor_name],
    ['Interface (raw)', f.interface_raw],
    ['Src Port',       f.src_port  || undefined],
    ['Dest Port',      f.dest_port || undefined],
    ['Transport',      f.transport],
    ['Flow State',     f.flow_state],
    ['Duration',       f.duration_ms ? `${f.duration_ms} ms` : undefined],
    ['Bytes In',       f.bytes_in  ? fmtBytes(f.bytes_in)  : undefined],
    ['Bytes Out',      f.bytes_out ? fmtBytes(f.bytes_out) : undefined],
    ['Packets In',     f.packets_in  || undefined],
    ['Packets Out',    f.packets_out || undefined],
    ['Missed Bytes',   f.missed_bytes ? fmtBytes(f.missed_bytes) : undefined],
    ['Src Country',    f.src_country ? `${f.src_country} (${f.src_country_iso ?? ''})` : undefined],
    ['Src ASN',        f.src_asn],
    ['Dest Country',   f.dest_country],
    ['Traffic Level',  f.traffic_level],
    ['Doc ID',         f.id],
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

// ─── Summary metrics bar ──────────────────────────────────────
function MetricCard({ label, value, sub }: { label: string; value: string; sub?: string }) {
  return (
    <div style={{
      background: 'rgba(255,255,255,0.04)',
      border: '1px solid rgba(255,255,255,0.08)',
      borderRadius: 8,
      padding: '12px 18px',
      minWidth: 140,
    }}>
      <div style={{ color: '#8b96a5', fontSize: '0.7rem', letterSpacing: '1px', textTransform: 'uppercase', marginBottom: 4 }}>
        {label}
      </div>
      <div style={{ color: '#c8d6e5', fontSize: '1.2rem', fontWeight: 700, fontFamily: "'Rajdhani',sans-serif" }}>
        {value}
      </div>
      {sub && (
        <div style={{ color: '#8b96a5', fontSize: '0.72rem', marginTop: 2 }}>{sub}</div>
      )}
    </div>
  );
}

// ─── Main component ───────────────────────────────────────────
export default function ThroughputDetailPage() {
  const navigate = useNavigate();

  // Filter state
  const [searchInput,    setSearchInput]    = useState('');
  const [timeRange,      setTimeRange]      = useState('24h');
  const [iface,          setIface]          = useState('');
  const [protocol,       setProtocol]       = useState('');
  const [direction,      setDirection]      = useState('');
  const [thresholdMbps,  setThresholdMbps]  = useState(0);
  const [page,           setPage]           = useState(1);
  const [pageSize]                          = useState(25);
  const [expandedId,     setExpandedId]     = useState<string | null>(null);

  const search = useDebounce(searchInput);

  const setFilter = <T,>(setter: (v: T) => void) => (v: T) => {
    setter(v);
    setPage(1);
  };

  const req: ThroughputDetailRequest = {
    time_range:     timeRange,
    search:         search          || undefined,
    interface:      iface           || undefined,
    protocol:       protocol        || undefined,
    direction:      direction       || undefined,
    threshold_mbps: thresholdMbps   || undefined,
    page,
    page_size: pageSize,
  };

  const { data, isFetching, isError } = useThroughputDetail(req);

  const flows      = data?.flows       ?? [];
  const total      = data?.total       ?? 0;
  const totalPages = data?.total_pages ?? 1;
  const tookMs     = data?.took_ms     ?? 0;
  const currentGbps = data?.current_gbps ?? 0;
  const peakGbps    = data?.peak_gbps    ?? 0;
  const totalBytesIn  = data?.total_bytes_in  ?? 0;
  const totalBytesOut = data?.total_bytes_out ?? 0;

  const handleViewInRecords = (f: ThroughputFlow, e: React.MouseEvent) => {
    e.stopPropagation();
    const qs = new URLSearchParams({
      src_ip:    f.src_ip,
      dest_ip:   f.dest_ip,
      timestamp: f.timestamp,
      ...(f.community_id ? { community_id: f.community_id } : {}),
    });
    navigate(`/detection/records?${qs.toString()}`);
  };

  const toggleExpand = (id: string) =>
    setExpandedId(prev => prev === id ? null : id);

  const timeLabel = TIME_RANGE_OPTIONS.find(o => o.value === timeRange)?.label.toLowerCase() ?? '';

  return (
    <>
      <style>{`
        @keyframes tp-shimmer {
          0%   { background-position: -400px 0 }
          100% { background-position:  400px 0 }
        }
        .tp-hover-row:hover td { background: rgba(255,255,255,0.03); }
      `}</style>

      <div className="det-wrap">

        {/* ── Back ── */}
        <button className="det-back-btn" onClick={() => navigate('/overview')}>
          ← Back
        </button>

        {/* ── Header ── */}
        <div className="det-header">
          <div>
            <div className="det-title">Network Throughput</div>
            <div className="det-sub">
              {isFetching && flows.length === 0 ? (
                'Loading…'
              ) : isError ? (
                <span style={{ color: '#ef4444' }}>Failed to load — check connection</span>
              ) : (
                <>
                  Current:{' '}
                  <strong style={{ color: '#c8d6e5' }}>{currentGbps} Gbps</strong>
                  {peakGbps > 0 && (
                    <> · Peak <strong style={{ color: '#c8d6e5' }}>{peakGbps} Gbps</strong></>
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

        {/* ── Summary Metrics ── */}
        {!isError && (
          <div style={{ display: 'flex', gap: 12, marginBottom: 20, flexWrap: 'wrap' }}>
            <MetricCard
              label="Current"
              value={`${currentGbps} Gbps`}
              sub={timeLabel}
            />
            <MetricCard
              label="Peak Flow"
              value={`${peakGbps} Gbps`}
            />
            <MetricCard
              label="Total Inbound"
              value={fmtBytes(totalBytesIn)}
            />
            <MetricCard
              label="Total Outbound"
              value={fmtBytes(totalBytesOut)}
            />
            <MetricCard
              label="Flow Records"
              value={total.toLocaleString()}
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
              placeholder="Search interface or IP…"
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

          {/* Interface filter */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={iface}
            onChange={e => setFilter(setIface)(e.target.value)}
          >
            {INTERFACE_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>

          {/* Protocol filter */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={protocol}
            onChange={e => setFilter(setProtocol)(e.target.value)}
          >
            {PROTOCOL_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>

          {/* Direction filter */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={direction}
            onChange={e => setFilter(setDirection)(e.target.value)}
          >
            {DIRECTION_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>

          {/* Threshold filter */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={thresholdMbps}
            onChange={e => setFilter(setThresholdMbps)(Number(e.target.value))}
          >
            {THRESHOLD_OPTIONS.map(o => (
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
            ⚠ Failed to load flow records from OpenSearch. Check backend connection.
          </div>
        )}

        {/* ── Table ── */}
        <div className="det-table-wrap">
          <table className="det-table">
            <thead>
              <tr>
                <th>Time</th>
                <th>Interface</th>
                <th>Source IP</th>
                <th>Dest IP</th>
                <th>Protocol</th>
                <th>In (Mbps)</th>
                <th>Out (Mbps)</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {/* Loading skeleton */}
              {isFetching && flows.length === 0 ? (
                <SkeletonRows count={pageSize} />

              /* Empty state */
              ) : flows.length === 0 ? (
                <tr>
                  <td colSpan={8} style={{
                    padding: '60px 20px', textAlign: 'center',
                    color: '#8b96a5', fontFamily: "'JetBrains Mono',monospace", fontSize: '0.85rem',
                  }}>
                    <div style={{ fontSize: '2.5rem', marginBottom: 12, opacity: 0.2 }}>📡</div>
                    <div style={{ fontWeight: 600, marginBottom: 6 }}>No flow records found</div>
                    <div style={{ fontSize: '0.76rem', opacity: 0.6 }}>
                      {search
                        ? `No results for "${search}"`
                        : 'No network flows match current filters'}
                    </div>
                  </td>
                </tr>

              /* Data rows */
              ) : flows.map(f => (
                <>
                  <tr
                    key={f.id}
                    className="tp-hover-row"
                    style={{ cursor: 'pointer', opacity: isFetching ? 0.6 : 1 }}
                    onClick={() => toggleExpand(f.id)}
                  >
                    {/* Time */}
                    <td style={{ ...tdStyle, whiteSpace: 'nowrap' }}>
                      {formatTs(f.timestamp)}
                      {expandedId === f.id && (
                        <span style={{ marginLeft: 6, color: '#a29bfe', fontSize: '0.72rem' }}>▾</span>
                      )}
                    </td>

                    {/* Interface */}
                    <td style={{ ...tdStyle, whiteSpace: 'nowrap' }}>
                      {f.interface || '—'}
                    </td>

                    {/* Source IP */}
                    <td style={tdStyle} className="ip">
                      {f.src_ip}
                      {f.src_country_iso && (
                        <span style={{ marginLeft: 6, color: '#8b96a5', fontSize: '0.72rem' }}>
                          [{f.src_country_iso}]
                        </span>
                      )}
                    </td>

                    {/* Dest IP */}
                    <td style={tdStyle} className="ip">{f.dest_ip}</td>

                    {/* Protocol */}
                    <td style={tdStyle}>{f.protocol || '—'}</td>

                    {/* In (Mbps) */}
                    <td style={tdStyle}>
                      <span style={{
                        color:      getMbpsColor(f.mbps_in),
                        fontWeight: getMbpsWeight(f.mbps_in),
                      }}>
                        {fmtMbps(f.mbps_in)}
                      </span>
                    </td>

                    {/* Out (Mbps) */}
                    <td style={tdStyle}>
                      <span style={{
                        color:      getMbpsColor(f.mbps_out),
                        fontWeight: getMbpsWeight(f.mbps_out),
                      }}>
                        {fmtMbps(f.mbps_out)}
                      </span>
                    </td>

                    {/* View in Records */}
                    <td style={tdStyle} onClick={e => e.stopPropagation()}>
                      <button
                        className="det-view-btn"
                        onClick={e => handleViewInRecords(f, e)}
                      >
                        🔗 View in Records
                      </button>
                    </td>
                  </tr>

                  {/* Expanded detail row */}
                  {expandedId === f.id && (
                    <DetailPanel key={`${f.id}-detail`} f={f} />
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
              ? `Showing ${((page - 1) * pageSize) + 1}–${Math.min(page * pageSize, total)} of ${total.toLocaleString()} flow records`
              : 'No flow records'}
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
    return `${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
  } catch {
    return ts;
  }
}
