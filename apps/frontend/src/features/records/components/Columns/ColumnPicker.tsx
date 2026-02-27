import { useState } from 'react';
import type { ColumnDef } from '../../types';

interface Props {
  columns: ColumnDef[];
  onChange: (cols: ColumnDef[]) => void;
}

export function ColumnPicker({ columns, onChange }: Props) {
  const [collapsed, setCollapsed] = useState(true);
  const [search, setSearch]       = useState('');

  const activeCount = columns.filter(c => c.active).length;
  const filtered    = columns.filter(c => c.label.toLowerCase().includes(search.toLowerCase()));

  const toggle = (key: string) =>
    onChange(columns.map(c => c.key === key ? { ...c, active: !c.active } : c));

  return (
    <div className="rp-panel">
      <div className="rp-panel-header">
        <div className="rp-panel-title">
          <div className="rp-panel-icon rp-icon-purple">⊞</div>
          Column Visibility
          <span className="rp-badge rp-badge-purple">{activeCount} / {columns.length} selected</span>
        </div>
        <div className="rp-header-actions">
          <button className="rp-btn rp-btn-ghost rp-btn-sm"
            onClick={() => onChange(columns.map(c => ({ ...c, active: true })))} type="button">
            Select All
          </button>
          <button className="rp-btn rp-btn-ghost rp-btn-sm"
            onClick={() => onChange(columns.map((c, i) => ({ ...c, active: i < 7 })))} type="button">
            Reset
          </button>
          <button className="rp-collapse-btn" onClick={() => setCollapsed(p => !p)} type="button">
            {collapsed ? '▼' : '▲'}
          </button>
        </div>
      </div>

      {!collapsed && (
        <div className="rp-columns-body">
          <div className="rp-col-search">
            <span className="rp-col-search-ico">🔍</span>
            <input
              type="text"
              placeholder="Filter columns..."
              value={search}
              onChange={e => setSearch(e.target.value)}
            />
          </div>
          <div className="rp-col-grid">
            {filtered.map(col => (
              <div
                key={col.key}
                className={`rp-col-toggle${col.active ? ' active' : ''}`}
                onClick={() => toggle(col.key)}
                role="checkbox" aria-checked={col.active} tabIndex={0}
                onKeyDown={e => e.key === 'Enter' && toggle(col.key)}
              >
                <div className="rp-col-cb">{col.active ? '✓' : ''}</div>
                <span className="rp-col-label">{col.label}</span>
              </div>
            ))}
            {filtered.length === 0 && (
              <div className="rp-col-empty">No columns match &ldquo;{search}&rdquo;</div>
            )}
          </div>
        </div>
      )}
    </div>
  );
}
