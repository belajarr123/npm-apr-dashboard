// components/UniqueIPsDetailPage.tsx
import { useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useUniqueIPsDetail } from '../hooks/useUniqueIPsDetail';
import type { UniqueIP, UniqueIPRequest, Classification } from '../types';
import {
  TIME_RANGE_OPTIONS,
  CLASSIFICATION_OPTIONS,
  DIRECTION_OPTIONS,
  SCOPE_OPTIONS,
  getClassificationClass,
  CLASSIFICATION_COLOR,
  fmtBytes,
  fmtConnections,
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
    animation: 'uip-shimmer 1.5s infinite',
    borderRadius: 4,
    height: 12,
    display: 'inline-block',
  };
  return (
    <>
      {Array.from({ length: count }).map((_, i) => (
        <tr key={i}>
          <td style={tdStyle}><span style={{ ...shimmer, width: 110 }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 120 }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 160 }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 70  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 65  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 85  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 65  }} /></td>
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

// ─── Summary pill ─────────────────────────────────────────────
function SummaryPill({
  label, count, classification,
}: { label: string; count: number; classification: Classification }) {
  const color = CLASSIFICATION_COLOR[classification] ?? '#94a3b8';
  return (
    <div style={{
      display: 'flex',
      flexDirection: 'column',
      alignItems: 'center',
      background: 'rgba(255,255,255,0.04)',
      border: `1px solid ${color}33`,
      borderRadius: 8,
      padding: '10px 18px',
      minWidth: 110,
    }}>
      <span style={{ color, fontSize: '1.4rem', fontWeight: 700, fontFamily: "'Rajdhani',sans-serif" }}>
        {count.toLocaleString()}
      </span>
      <span style={{ color: '#8b96a5', fontSize: '0.7rem', letterSpacing: '0.5px', marginTop: 2 }}>
        {label}
      </span>
    </div>
  );
}

// ─── Detail expand panel ──────────────────────────────────────
function DetailPanel({ ip }: { ip: UniqueIP }) {
  const fields: [string, string | number | boolean | undefined][] = [
    ['IP Address',      ip.ip_address],
    ['Hostname',        ip.hostname],
    ['ASN',             ip.asn],
    ['Organization',    ip.org_name],
    ['Country',         ip.country !== '—' ? `${ip.country_flag} ${ip.country}` : undefined],
    ['Country ISO',     ip.country_iso || undefined],
    ['Classification',  ip.classification_label],
    ['Threat Category', ip.threat_category || undefined],
    ['Threat Score',    ip.threat_score ? `${ip.threat_score}/100` : undefined],
    ['Is Tor Exit',     ip.is_tor ? 'Yes' : undefined],
    ['Is VPN',          ip.is_vpn ? 'Yes' : undefined],
    ['Total Bytes',     fmtBytes(ip.bytes_total)],
    ['Bytes Sent',      ip.bytes_sent ? fmtBytes(ip.bytes_sent) : undefined],
    ['Bytes Received',  ip.bytes_recv ? fmtBytes(ip.bytes_recv) : undefined],
    ['Connections',     ip.connections.toLocaleString()],
    ['Top Ports',       ip.top_ports || undefined],
    ['Top Protocols',   ip.top_protocols || undefined],
    ['First Seen',      ip.first_seen || undefined],
    ['Last Seen',       ip.last_seen || undefined],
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
          {fields
            .filter(([, v]) => v !== undefined && v !== '' && v !== false)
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

// ─── Main component ───────────────────────────────────────────
export default function UniqueIPsDetailPage() {
  const navigate = useNavigate();

  const [searchInput,    setSearchInput]    = useState('');
  const [timeRange,      setTimeRange]      = useState('24h');
  const [classification, setClassification] = useState('');
  const [direction,      setDirection]      = useState('');
  const [scope,          setScope]          = useState('');    // "internal" | "external" | ""
  const [page,           setPage]           = useState(1);
  const [pageSize]                          = useState(25);
  const [expandedId,     setExpandedId]     = useState<string | null>(null);

  const search = useDebounce(searchInput);

  const setFilter = <T,>(setter: (v: T) => void) => (v: T) => {
    setter(v);
    setPage(1);
  };

  const req: UniqueIPRequest = {
    time_range:      timeRange,
    search:          search         || undefined,
    classification:  classification || undefined,
    direction:       direction      || undefined,
    internal_only:   scope === 'internal'  || undefined,
    external_only:   scope === 'external'  || undefined,
    page,
    page_size: pageSize,
  };

  const { data, isFetching, isError } = useUniqueIPsDetail(req);

  const ips        = data?.ips        ?? [];
  const total      = data?.total      ?? 0;
  const totalPages = data?.total_pages ?? 1;
  const tookMs     = data?.took_ms    ?? 0;

  const handleViewInRecords = (ip: UniqueIP, e: React.MouseEvent) => {
    e.stopPropagation();
    const qs = new URLSearchParams({ src_ip: ip.ip_address });
    navigate(`/detection/records?${qs.toString()}`);
  };

  const toggleExpand = (id: string) =>
    setExpandedId(prev => prev === id ? null : id);

  const timeLabel = TIME_RANGE_OPTIONS.find(o => o.value === timeRange)?.label.toLowerCase() ?? '';

  return (
    <>
      <style>{`
        @keyframes uip-shimmer {
          0%   { background-position: -400px 0 }
          100% { background-position:  400px 0 }
        }
        .uip-hover-row:hover td { background: rgba(255,255,255,0.03); }
      `}</style>

      <div className="det-wrap">

        {/* ── Back ── */}
        <button className="det-back-btn" onClick={() => navigate('/overview')}>
          ← Back
        </button>

        {/* ── Header ── */}
        <div className="det-header">
          <div>
            <div className="det-title">Unique IPs</div>
            <div className="det-sub">
              {isFetching && ips.length === 0 ? (
                'Loading…'
              ) : isError ? (
                <span style={{ color: '#ef4444' }}>Failed to load — check connection</span>
              ) : (
                <>
                  Total:{' '}
                  <strong style={{ color: '#c8d6e5' }}>{total.toLocaleString()}</strong>{' '}
                  unique IPs active in the {timeLabel}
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

        {/* ── Summary Breakdown ── */}
        {!isError && data && (
          <div style={{ display: 'flex', gap: 10, marginBottom: 20, flexWrap: 'wrap' }}>
            <SummaryPill label="Malicious"  count={data.total_malicious}  classification="malicious"  />
            <SummaryPill label="Suspicious" count={data.total_suspicious} classification="suspicious" />
            <SummaryPill label="Tor Exit"   count={data.total_tor}        classification="tor"        />
            <SummaryPill label="Internal"   count={data.total_internal}   classification="internal"   />
            <SummaryPill label="Safe"       count={data.total_safe}       classification="safe"       />
          </div>
        )}

        {/* ── Toolbar ── */}
        <div className="det-toolbar">

          {/* Search */}
          <div className="det-search-wrap">
            <span style={{ color: '#8b96a5' }}>🔍</span>
            <input
              type="text"
              placeholder="Search IP address, country, ASN…"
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

          {/* Classification */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={classification}
            onChange={e => setFilter(setClassification)(e.target.value)}
          >
            {CLASSIFICATION_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>

          {/* Direction */}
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

          {/* Scope */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={scope}
            onChange={e => setFilter(setScope)(e.target.value)}
          >
            {SCOPE_OPTIONS.map(o => (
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
            ⚠ Failed to load unique IP data from OpenSearch. Check backend connection.
          </div>
        )}

        {/* ── Table ── */}
        <div className="det-table-wrap">
          <table className="det-table">
            <thead>
              <tr>
                <th>IP Address</th>
                <th>Country</th>
                <th>ASN / Org</th>
                <th>Connections</th>
                <th>Bytes</th>
                <th>Classification</th>
                <th>Last Seen</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {/* Loading */}
              {isFetching && ips.length === 0 ? (
                <SkeletonRows count={pageSize} />

              /* Empty */
              ) : ips.length === 0 ? (
                <tr>
                  <td colSpan={8} style={{
                    padding: '60px 20px', textAlign: 'center',
                    color: '#8b96a5', fontFamily: "'JetBrains Mono',monospace", fontSize: '0.85rem',
                  }}>
                    <div style={{ fontSize: '2.5rem', marginBottom: 12, opacity: 0.2 }}>🌐</div>
                    <div style={{ fontWeight: 600, marginBottom: 6 }}>No IP addresses found</div>
                    <div style={{ fontSize: '0.76rem', opacity: 0.6 }}>
                      {search
                        ? `No results for "${search}"`
                        : 'No IP addresses match current filters'}
                    </div>
                  </td>
                </tr>

              /* Data rows */
              ) : ips.map(ip => (
                <>
                  <tr
                    key={ip.id}
                    className="uip-hover-row"
                    style={{ cursor: 'pointer', opacity: isFetching ? 0.6 : 1 }}
                    onClick={() => toggleExpand(ip.id)}
                  >
                    {/* IP Address */}
                    <td style={tdStyle} className="ip">
                      {ip.ip_address}
                      {expandedId === ip.id && (
                        <span style={{ marginLeft: 6, color: '#a29bfe', fontSize: '0.72rem' }}>▾</span>
                      )}
                      {ip.hostname && (
                        <div style={{ color: '#8b96a5', fontSize: '0.72rem', marginTop: 2 }}>
                          {ip.hostname}
                        </div>
                      )}
                    </td>

                    {/* Country */}
                    <td style={tdStyle}>
                      <span style={{ marginRight: 6 }}>{ip.country_flag}</span>
                      {ip.country}
                    </td>

                    {/* ASN / Org */}
                    <td style={{ ...tdStyle, color: '#94a3b8', maxWidth: 180, overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}
                      title={ip.asn_org}>
                      {ip.asn_org}
                    </td>

                    {/* Connections */}
                    <td style={tdStyle}>
                      {fmtConnections(ip.connections)}
                    </td>

                    {/* Bytes */}
                    <td style={{ ...tdStyle, whiteSpace: 'nowrap' }}>
                      {ip.bytes_label || fmtBytes(ip.bytes_total)}
                    </td>

                    {/* Classification */}
                    <td style={tdStyle}>
                      <span className={`b-type ${getClassificationClass(ip.classification)}`}>
                        {ip.classification_label}
                      </span>
                      {ip.is_tor && (
                        <span style={{ marginLeft: 6, fontSize: '0.7rem', color: '#a855f7' }} title="Tor Exit Node">
                          TOR
                        </span>
                      )}
                      {ip.is_vpn && (
                        <span style={{ marginLeft: 4, fontSize: '0.7rem', color: '#8b96a5' }} title="VPN">
                          VPN
                        </span>
                      )}
                    </td>

                    {/* Last Seen */}
                    <td style={{ ...tdStyle, whiteSpace: 'nowrap' }}>
                      {ip.last_seen || '—'}
                    </td>

                    {/* Actions */}
                    <td style={tdStyle} onClick={e => e.stopPropagation()}>
                      <button
                        className="det-view-btn"
                        onClick={e => handleViewInRecords(ip, e)}
                      >
                        🔗 View in Records
                      </button>
                    </td>
                  </tr>

                  {/* Expanded detail */}
                  {expandedId === ip.id && (
                    <DetailPanel key={`${ip.id}-detail`} ip={ip} />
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
              ? `Showing ${((page - 1) * pageSize) + 1}–${Math.min(page * pageSize, total)} of ${total.toLocaleString()} unique IPs`
              : 'No IP addresses'}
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
