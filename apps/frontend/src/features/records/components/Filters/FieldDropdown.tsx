import { useEffect, useRef, useState } from 'react';
import type { AvailableField } from '../../types';

interface Props {
  value: string;
  fields: AvailableField[];
  onChange: (f: AvailableField) => void;
}

const CAT_CLASS: Record<string, string> = {
  suricata: 'rp-cat-suricata',
  zeek:     'rp-cat-zeek',
  network:  'rp-cat-network',
  system:   'rp-cat-system',
};

export function FieldDropdown({ value, fields, onChange }: Props) {
  const [open, setOpen]     = useState(false);
  const [search, setSearch] = useState('');
  const ref = useRef<HTMLDivElement>(null);

  const selected     = fields.find(f => f.key === value);
  const displayLabel = (selected?.label ?? value) || 'Select Field';

  const filtered = fields.filter(f =>
    f.key.toLowerCase().includes(search.toLowerCase()) ||
    f.label.toLowerCase().includes(search.toLowerCase())
  );

  const grouped = filtered.reduce<Record<string, AvailableField[]>>((acc, f) => {
    if (!acc[f.category]) acc[f.category] = [];
    acc[f.category].push(f);
    return acc;
  }, {});

  useEffect(() => {
    const handler = (e: MouseEvent) => {
      if (ref.current && !ref.current.contains(e.target as Node)) {
        setOpen(false); setSearch('');
      }
    };
    document.addEventListener('mousedown', handler);
    return () => document.removeEventListener('mousedown', handler);
  }, []);

  return (
    <div className="rp-field-wrap" ref={ref}>
      <div
        className={`rp-field-display${open ? ' open' : ''}`}
        onClick={() => setOpen(p => !p)}
        role="button" tabIndex={0}
        onKeyDown={e => e.key === 'Enter' && setOpen(p => !p)}
      >
        <span>{displayLabel}</span>
        <span className="rp-field-arrow">▼</span>
      </div>

      {open && (
        <div className="rp-field-menu">
          <div className="rp-field-search">
            <input
              autoFocus
              type="text"
              placeholder="Search field..."
              value={search}
              onChange={e => setSearch(e.target.value)}
              onClick={e => e.stopPropagation()}
            />
          </div>
          {Object.entries(grouped).map(([cat, items]) => (
            <div key={cat}>
              <div className="rp-field-group">{cat.toUpperCase()}</div>
              {items.map(f => (
                <div
                  key={f.key}
                  className={`rp-field-option${f.key === value ? ' selected' : ''}`}
                  onClick={() => { onChange(f); setOpen(false); setSearch(''); }}
                >
                  <span>{f.key}</span>
                  <span className={`rp-field-cat ${CAT_CLASS[f.category] ?? ''}`}>
                    {f.category}
                  </span>
                </div>
              ))}
            </div>
          ))}
          {filtered.length === 0 && (
            <div className="rp-field-empty">No fields found</div>
          )}
        </div>
      )}
    </div>
  );
}
