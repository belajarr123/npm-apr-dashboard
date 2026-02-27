import { useRef, useState } from 'react';

interface Props {
  value: string;
  onChange: (v: string) => void;
  onRun: () => void;
  isLoading?: boolean;
}

const HINTS = [
  { label: 'alert.signature', insert: 'alert.signature: ""' },
  { label: 'src_ip',          insert: 'source.ip: ""' },
  { label: 'dest_ip',         insert: 'destination.ip: ""' },
  { label: 'severity',        insert: 'alert.severity: >= 2' },
  { label: 'proto',           insert: 'network.transport: "TCP"' },
  { label: 'time range',      insert: '@timestamp: [now-1h TO now]' },
];

export function QueryManual({ value, onChange, onRun, isLoading }: Props) {
  const [collapsed, setCollapsed] = useState(false);
  const ref = useRef<HTMLTextAreaElement>(null);

  const insertHint = (text: string) => {
    onChange(value ? `${value} AND ${text}` : text);
    ref.current?.focus();
  };

  return (
    <div className="rp-panel">
      <div className="rp-panel-header">
        <div className="rp-panel-title">
          <div className="rp-panel-icon rp-icon-blue">⌨</div>
          Manual Query
          <span className="rp-badge rp-badge-blue">KQL / Lucene</span>
        </div>
        <div className="rp-header-actions">
          <button className="rp-collapse-btn" onClick={() => setCollapsed(p => !p)} type="button">
            {collapsed ? '▼' : '▲'}
          </button>
        </div>
      </div>

      {!collapsed && (
        <div className="rp-query-body">
          <div className="rp-query-label">// Masukkan query KQL/Lucene — Ctrl+Enter untuk run</div>
          <textarea
            ref={ref}
            className="rp-query-textarea"
            value={value}
            onChange={e => onChange(e.target.value)}
            onKeyDown={e => { if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') { e.preventDefault(); onRun(); } }}
            placeholder='alert.signature: "Trojan*" AND src_ip: "192.168.1.*" AND severity: >= 2'
            rows={3}
            spellCheck={false}
          />
          <div className="rp-query-actions">
            <div className="rp-hint-chips">
              {HINTS.map(h => (
                <button key={h.label} className="rp-hint-chip" onClick={() => insertHint(h.insert)} type="button">
                  {h.label}
                </button>
              ))}
            </div>
            <button className="rp-btn rp-btn-primary" onClick={onRun} disabled={isLoading} type="button">
              ▶ Run Query
            </button>
          </div>
        </div>
      )}
    </div>
  );
}
