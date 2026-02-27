import { Fragment, useState } from 'react';
import type { ColumnDef, RecordItem } from '../../types';
import { SEVERITY_LABEL } from '../../types';

interface Props {
  columns: ColumnDef[];
  records: RecordItem[];
  total: number;
  page: number;
  pageSize: number;
  took?: number;
  onPageChange: (p: number) => void;
  onPageSizeChange: (s: number) => void;
  onSortChange: (field: string, order: 'asc' | 'desc') => void;
  sortField: string;
  sortOrder: 'asc' | 'desc';
}

const SEV_DOT: Record<string, string> = {
  critical: 'rp-dot-critical', high: 'rp-dot-high',
  medium: 'rp-dot-medium', low: 'rp-dot-low', info: 'rp-dot-info',
};
const PROTO_CLS: Record<string, string> = {
  TCP: 'rp-proto-tcp', UDP: 'rp-proto-udp', ICMP: 'rp-proto-icmp',
};

export function RecordsTable({
  columns, records, total, page, pageSize, took,
  onPageChange, onPageSizeChange, onSortChange, sortField, sortOrder,
}: Props) {
  const [expanded, setExpanded] = useState<Set<string>>(new Set());
  const [selected, setSelected] = useState<Set<string>>(new Set());

  const active  = columns.filter(c => c.active);
  const pages   = Math.max(1, Math.ceil(total / pageSize));
  const from    = total === 0 ? 0 : (page - 1) * pageSize + 1;
  const to      = Math.min(page * pageSize, total);

  const toggleExp = (id: string) =>
    setExpanded(prev => { const s = new Set(prev); s.has(id) ? s.delete(id) : s.add(id); return s; });
  const toggleSel = (id: string) =>
    setSelected(prev => { const s = new Set(prev); s.has(id) ? s.delete(id) : s.add(id); return s; });
  const toggleAll = (checked: boolean) =>
    setSelected(checked ? new Set(records.map(r => r.id)) : new Set());

  const handleSort = (col: ColumnDef) => {
    const f = col.key as string;
    onSortChange(f, f === sortField && sortOrder === 'desc' ? 'asc' : 'desc');
  };

  const renderCell = (col: ColumnDef, r: RecordItem) => {
    const val = r[col.key as keyof RecordItem];
    switch (col.key) {
      case 'timestamp':      return <span className="rp-ts">{(val as string) || '-'}</span>;
      case 'alert_signature': {
        const s = (val as string) || '-';
        return <span className="rp-sig" title={s}>{s.length > 45 ? s.slice(0,45)+'…' : s}</span>;
      }
      case 'src_ip': case 'dest_ip': return <span className="rp-ip">{(val as string) || '-'}</span>;
      case 'proto': {
        const p = (val as string) || '-';
        return <span className={`rp-proto ${PROTO_CLS[p] ?? ''}`}>{p}</span>;
      }
      case 'alert_severity': {
        const sev = SEVERITY_LABEL[val as number] ?? 'low';
        return <span className="rp-sev"><span className={`rp-dot ${SEV_DOT[sev] ?? ''}`}/>{sev.toUpperCase()}</span>;
      }
      case 'alert_action': {
        const a = (val as string) || '-';
        const cls = a === 'blocked' ? 'rp-act-blocked' : a === 'allowed' ? 'rp-act-allowed' : 'rp-act-detected';
        return <span className={cls}>{a}</span>;
      }
      default: return <span>{val !== undefined && val !== null ? String(val) : '-'}</span>;
    }
  };

  return (
    <div className="rp-panel">
      {/* Header */}
      <div className="rp-panel-header">
        <div className="rp-panel-title">
          <div className="rp-panel-icon rp-icon-blue">≡</div>
          Query Results
        </div>
        <div className="rp-results-meta">
          <span className="rp-results-count">
            Showing <strong>{from}–{to}</strong> of <strong>{total.toLocaleString()}</strong> records
          </span>
          {took !== undefined && <span style={{fontFamily:'var(--mono)',fontSize:11,color:'var(--text-m)'}}>({took}ms)</span>}
          <span className="rp-badge rp-badge-green">Filtered</span>
        </div>
      </div>

      {/* Table */}
      <div className="rp-table-wrap">
        <table className="rp-table">
          <thead>
            <tr>
              <th className="rp-th-cb">
                <input type="checkbox"
                  onChange={e => toggleAll(e.target.checked)}
                  checked={selected.size === records.length && records.length > 0}
                />
              </th>
              {active.map(col => (
                <th key={col.key}
                  className={`rp-th${sortField === col.key ? ' sorted' : ''}`}
                  onClick={() => handleSort(col)}
                >
                  {col.label}
                  <span className="rp-sort-ico">
                    {sortField === col.key ? (sortOrder === 'asc' ? '▲' : '▼') : '↕'}
                  </span>
                </th>
              ))}
              <th className="rp-th-exp"/>
            </tr>
          </thead>
          <tbody>
            {records.length === 0 ? (
              <tr>
                <td colSpan={active.length + 2} style={{padding:0,borderBottom:'none'}}>
                  <div className="rp-empty-state">
                    <div className="rp-empty-ico">📊</div>
                    <div className="rp-empty-title">No records found</div>
                    <div className="rp-empty-sub">Execute a query to view matching records from OpenSearch</div>
                  </div>
                </td>
              </tr>
            ) : records.map(r => (
              <Fragment key={r.id}>
                <tr className={`rp-tr${expanded.has(r.id) ? ' rp-tr-expanded' : ''}`}
                  onClick={() => toggleExp(r.id)}>
                  <td className="rp-td" onClick={e => e.stopPropagation()}>
                    <input type="checkbox"
                      checked={selected.has(r.id)}
                      onChange={() => toggleSel(r.id)}
                    />
                  </td>
                  {active.map(col => (
                    <td key={col.key} className="rp-td">{renderCell(col, r)}</td>
                  ))}
                  <td className="rp-td">
                    <button className="rp-expand-btn"
                      onClick={e => { e.stopPropagation(); toggleExp(r.id); }}
                      type="button"
                    >
                      {expanded.has(r.id) ? '⤡' : '⤢'}
                    </button>
                  </td>
                </tr>
                {expanded.has(r.id) && (
                  <tr className="rp-detail-row">
                    <td className="rp-td" colSpan={active.length + 2}>
                      <div className="rp-expanded-content">
                        {([
                          ['@timestamp', r.timestamp],
                          ['log_type', r.log_type],
                          ['alert.signature', r.alert_signature],
                          ['alert.category', r.alert_category],
                          ['alert.action', r.alert_action],
                          ['alert.severity', SEVERITY_LABEL[r.alert_severity] ?? 'low'],
                          ['src_ip', r.src_ip], ['src_port', r.src_port],
                          ['dest_ip', r.dest_ip], ['dest_port', r.dest_port],
                          ['proto', r.proto], ['community_id', r.community_id],
                          ['zeek.uid', r.zeek_uid], ['flow_bytes_sent', r.flow_bytes_sent],
                          ['flow_bytes_recv', r.flow_bytes_received],
                          ['src_country', r.src_country], ['src_city', r.src_city],
                          ['tactic', r.tactic_name], ['technique', r.technique_name],
                          ['sensor', r.sensor_name],
                        ] as [string, string | number | undefined][])
                          .filter(([, v]) => v !== undefined && v !== '' && v !== 0)
                          .map(([k, v]) => (
                            <div key={k} className="rp-exp-field">
                              <span className="rp-exp-key">{k}</span>
                              <span className="rp-exp-val">{String(v)}</span>
                            </div>
                          ))}
                      </div>
                    </td>
                  </tr>
                )}
              </Fragment>
            ))}
          </tbody>
        </table>
      </div>

      {/* Pagination */}
      <div className="rp-pagination">
        <div className="rp-pag-left">
          <span className="rp-pag-label">Rows per page:</span>
          <select className="rp-select-sm"
            value={pageSize} onChange={e => onPageSizeChange(Number(e.target.value))}>
            {[10,25,50,100].map(s => <option key={s} value={s}>{s}</option>)}
          </select>
        </div>
        <div className="rp-pag-ctrl">
          <button className="rp-page-btn" onClick={() => onPageChange(page-1)} disabled={page<=1} type="button">
            ‹ Prev
          </button>
          {getPageRange(page, pages).map((p, i) =>
            p === '...'
              ? <button key={`e${i}`} className="rp-page-btn ellipsis" disabled type="button">…</button>
              : <button key={p} className={`rp-page-btn${p === page ? ' active' : ''}`}
                  onClick={() => onPageChange(p as number)} type="button">{p}</button>
          )}
          <button className="rp-page-btn" onClick={() => onPageChange(page+1)} disabled={page>=pages} type="button">
            Next ›
          </button>
        </div>
        <div className="rp-pag-info">Page {page} of {pages}</div>
      </div>
    </div>
  );
}

function getPageRange(cur: number, total: number): (number|'...')[] {
  if (total <= 7) return Array.from({length: total}, (_, i) => i+1);
  if (cur <= 4)        return [1,2,3,4,5,'...',total];
  if (cur >= total-3)  return [1,'...',total-4,total-3,total-2,total-1,total];
  return [1,'...',cur-1,cur,cur+1,'...',total];
}

// rp-select-sm tidak didefiniskan di table, injeksi inline di pagination
