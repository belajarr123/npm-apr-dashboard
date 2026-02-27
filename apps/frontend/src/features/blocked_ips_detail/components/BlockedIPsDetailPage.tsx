// components/BlockedIPsDetailPage.tsx
import { useRef, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useBlockedIPsDetail } from '../hooks/useBlockedIPsDetail';
import type { BlockedIP, BlockedIPRequest, ScoreLevel } from '../types';
import {
  TIME_RANGE_OPTIONS,
  SOURCE_OPTIONS,
  EXPIRES_OPTIONS,
  SCORE_OPTIONS,
  getScoreClass,
  getExpiryClass,
  getSourceClass,
  getScoreColor,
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
    animation: 'bip-shimmer 1.5s infinite',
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
          <td style={tdStyle}><span style={{ ...shimmer, width: 90  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 65  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 70  }} /></td>
          <td style={tdStyle}><span style={{ ...shimmer, width: 60  }} /></td>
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
  label, count, color, sub,
}: { label: string; count: number; color: string; sub?: string }) {
  return (
    <div style={{
      display: 'flex', flexDirection: 'column', alignItems: 'center',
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
      {sub && <span style={{ color, fontSize: '0.65rem', marginTop: 1 }}>{sub}</span>}
    </div>
  );
}

// ─── Detail expand panel ──────────────────────────────────────
function DetailPanel({ ip }: { ip: BlockedIP }) {
  const fields: [string, string | number | boolean | undefined][] = [
    ['IP Address',      ip.ip_address],
    ['Country',         ip.country !== '—' ? `${ip.country_flag} ${ip.country} (${ip.country_iso})` : undefined],
    ['ASN',             ip.asn      || undefined],
    ['Organization',    ip.org_name || undefined],
    ['Block Source',    ip.source_label],
    ['Block Reason',    ip.reason],
    ['Rule ID',         ip.rule_id  || undefined],
    ['Rule Name',       ip.rule_name && ip.rule_name !== ip.reason ? ip.rule_name : undefined],
    ['Threat Category', ip.threat_category || undefined],
    ['MITRE Technique', ip.mitre_technique || undefined],
    ['Threat Score',    ip.threat_score_label],
    ['Protocol',        ip.protocol     || undefined],
    ['Blocked Port',    ip.blocked_port || undefined],
    ['Blocked At',      ip.blocked_at_full ? formatFull(ip.blocked_at_full) : ip.blocked_at],
    ['Expires',         ip.expires_label],
    ['Expires At',      !ip.is_permanent && ip.expires_at ? formatFull(ip.expires_at) : undefined],
    ['Last Attempt',    ip.last_attempt ? formatFull(ip.last_attempt) : undefined],
    ['Analyst Note',    ip.analyst_note || undefined],
    ['Doc ID',          ip.id],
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
          {fields.filter(([, v]) => v !== undefined && v !== '' && v !== false).map(([k, v]) => (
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
export default function BlockedIPsDetailPage() {
  const navigate = useNavigate();

  const [searchInput, setSearchInput] = useState('');
  const [timeRange,   setTimeRange]   = useState('24h');
  const [source,      setSource]      = useState('');
  const [expires,     setExpires]     = useState('');
  const [scoreMin,    setScoreMin]    = useState(0);
  const [page,        setPage]        = useState(1);
  const [pageSize]                    = useState(25);
  const [expandedId,  setExpandedId]  = useState<string | null>(null);

  const search = useDebounce(searchInput);

  const setFilter = <T,>(setter: (v: T) => void) => (v: T) => {
    setter(v);
    setPage(1);
  };

  const req: BlockedIPRequest = {
    time_range: timeRange,
    search:     search    || undefined,
    source:     source    || undefined,
    expires:    expires   || undefined,
    score_min:  scoreMin  || undefined,
    page,
    page_size: pageSize,
  };

  const { data, isFetching, isError } = useBlockedIPsDetail(req);

  const blockedIPs = data?.blocked_ips ?? [];
  const total      = data?.total       ?? 0;
  const totalPages = data?.total_pages ?? 1;
  const tookMs     = data?.took_ms     ?? 0;

  const handleViewInRecords = (ip: BlockedIP, e: React.MouseEvent) => {
    e.stopPropagation();
    const qs = new URLSearchParams({ src_ip: ip.ip_address });
    if (ip.blocked_at_full) qs.set('timestamp', ip.blocked_at_full);
    navigate(`/detection/records?${qs.toString()}`);
  };

  const toggleExpand = (id: string) =>
    setExpandedId(prev => prev === id ? null : id);

  const timeLabel = TIME_RANGE_OPTIONS.find(o => o.value === timeRange)?.label.toLowerCase() ?? '';

  return (
    <>
      <style>{`
        @keyframes bip-shimmer {
          0%   { background-position: -400px 0 }
          100% { background-position:  400px 0 }
        }
        .bip-hover-row:hover td { background: rgba(255,255,255,0.03); }
      `}</style>

      <div className="det-wrap">

        {/* ── Back ── */}
        <button className="det-back-btn" onClick={() => navigate('/overview')}>
          ← Back
        </button>

        {/* ── Header ── */}
        <div className="det-header">
          <div>
            <div className="det-title">Blocked IPs</div>
            <div className="det-sub">
              {isFetching && blockedIPs.length === 0 ? (
                'Loading…'
              ) : isError ? (
                <span style={{ color: '#ef4444' }}>Failed to load — check connection</span>
              ) : (
                <>
                  Total:{' '}
                  <strong style={{ color: '#c8d6e5' }}>{total.toLocaleString()}</strong>{' '}
                  IPs blocked in the {timeLabel}
                  {data?.added_today !== undefined && data.added_today > 0 && (
                    <span style={{ color: '#ef4444', marginLeft: 8 }}>
                      · +{data.added_today} added today
                    </span>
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

        {/* ── Summary Pills ── */}
        {!isError && data && (
          <div style={{ display: 'flex', gap: 10, marginBottom: 20, flexWrap: 'wrap' }}>
            <SummaryPill
              label="Permanent"
              count={data.total_permanent}
              color="#ef4444"
            />
            <SummaryPill
              label="Temporary"
              count={data.total_temporary}
              color="#f97316"
            />
            <SummaryPill
              label="Expired"
              count={data.total_expired}
              color="#94a3b8"
            />
            <SummaryPill
              label="Added Today"
              count={data.added_today}
              color="#ef4444"
              sub="new blocks"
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
              placeholder="Search blocked IP, reason, country…"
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

          {/* Source */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={source}
            onChange={e => setFilter(setSource)(e.target.value)}
          >
            {SOURCE_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>

          {/* Expires */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={expires}
            onChange={e => setFilter(setExpires)(e.target.value)}
          >
            {EXPIRES_OPTIONS.map(o => (
              <option key={o.value} value={o.value}>{o.label}</option>
            ))}
          </select>

          {/* Min score */}
          <select
            className="det-filter-btn"
            style={{ appearance: 'none', cursor: 'pointer' }}
            value={scoreMin}
            onChange={e => setFilter(setScoreMin)(Number(e.target.value))}
          >
            {SCORE_OPTIONS.map(o => (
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
            ⚠ Failed to load blocked IP data from OpenSearch. Check backend connection.
          </div>
        )}

        {/* ── Table ── */}
        <div className="det-table-wrap">
          <table className="det-table">
            <thead>
              <tr>
                <th>IP Address</th>
                <th>Country</th>
                <th>Reason</th>
                <th>Source</th>
                <th>Blocked At</th>
                <th>Expires</th>
                <th>Threat Score</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              {/* Loading */}
              {isFetching && blockedIPs.length === 0 ? (
                <SkeletonRows count={pageSize} />

              /* Empty */
              ) : blockedIPs.length === 0 ? (
                <tr>
                  <td colSpan={8} style={{
                    padding: '60px 20px', textAlign: 'center',
                    color: '#8b96a5', fontFamily: "'JetBrains Mono',monospace", fontSize: '0.85rem',
                  }}>
                    <div style={{ fontSize: '2.5rem', marginBottom: 12, opacity: 0.2 }}>🚫</div>
                    <div style={{ fontWeight: 600, marginBottom: 6 }}>No blocked IPs found</div>
                    <div style={{ fontSize: '0.76rem', opacity: 0.6 }}>
                      {search
                        ? `No results for "${search}"`
                        : 'No blocked IPs match current filters'}
                    </div>
                  </td>
                </tr>

              /* Data rows */
              ) : blockedIPs.map(ip => (
                <>
                  <tr
                    key={ip.id}
                    className="bip-hover-row"
                    style={{
                      cursor: 'pointer',
                      opacity: isFetching ? 0.6 : 1,
                      // Subtle red row tint untuk critical score
                      background: ip.threat_score >= 90
                        ? 'rgba(239,68,68,0.03)'
                        : undefined,
                    }}
                    onClick={() => toggleExpand(ip.id)}
                  >
                    {/* IP Address */}
                    <td style={tdStyle} className="ip">
                      {ip.ip_address}
                      {expandedId === ip.id && (
                        <span style={{ marginLeft: 6, color: '#a29bfe', fontSize: '0.72rem' }}>▾</span>
                      )}
                      {ip.is_expired && (
                        <span style={{ marginLeft: 6, fontSize: '0.7rem', color: '#94a3b8' }}>
                          [expired]
                        </span>
                      )}
                    </td>

                    {/* Country */}
                    <td style={tdStyle}>
                      <span style={{ marginRight: 6 }}>{ip.country_flag}</span>
                      {ip.country}
                    </td>

                    {/* Reason */}
                    <td style={{
                      ...tdStyle,
                      maxWidth: 220,
                      overflow: 'hidden',
                      textOverflow: 'ellipsis',
                      whiteSpace: 'nowrap',
                    }} title={ip.rule_name || ip.reason}>
                      {ip.reason || '—'}
                    </td>

                    {/* Source */}
                    <td style={tdStyle}>
                      <span className={`b-type ${getSourceClass(ip.source_label)}`}
                        style={{ fontSize: '0.72rem' }}>
                        {ip.source_label}
                      </span>
                    </td>

                    {/* Blocked At */}
                    <td style={{ ...tdStyle, whiteSpace: 'nowrap' }}>
                      {ip.blocked_at}
                    </td>

                    {/* Expires */}
                    <td style={tdStyle}>
                      <span className={`b-type ${getExpiryClass(ip)}`}
                        style={{ fontSize: '0.72rem' }}>
                        {ip.expires_label}
                      </span>
                    </td>

                    {/* Threat Score */}
                    <td style={tdStyle}>
                      <span
                        className={`b-type ${getScoreClass(ip.threat_score_level as ScoreLevel)}`}
                        style={{ color: getScoreColor(ip.threat_score) }}
                      >
                        {ip.threat_score_label}
                      </span>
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
              ? `Showing ${((page - 1) * pageSize) + 1}–${Math.min(page * pageSize, total)} of ${total.toLocaleString()} blocked IPs`
              : 'No blocked IPs'}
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
function formatFull(ts: string): string {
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
