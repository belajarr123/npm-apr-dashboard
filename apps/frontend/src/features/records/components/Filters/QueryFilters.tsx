import { useCallback, useState } from 'react';
import { FieldDropdown } from './FieldDropdown';
import type { AvailableField, FilterCondition, FilterOperator } from '../../types';
import { OPERATOR_LABELS, TIME_RANGES } from '../../types';

interface Props {
  filters: FilterCondition[];
  onChange: (f: FilterCondition[]) => void;
  onExecute: () => void;
  timeRange: string;
  onTimeRangeChange: (v: string) => void;
  availableFields: AvailableField[];
  isLoading?: boolean;
  filterCount: number;
}

export function QueryFilters({
  filters, onChange, onExecute, timeRange, onTimeRangeChange,
  availableFields, isLoading, filterCount,
}: Props) {
  const [collapsed, setCollapsed] = useState(false);

  const add = () => onChange([...filters, { logic: 'AND', field: '', operator: 'equals', value: '' }]);
  const remove = (i: number) => onChange(filters.filter((_, idx) => idx !== i));
  const update = useCallback((i: number, patch: Partial<FilterCondition>) =>
    onChange(filters.map((f, idx) => idx === i ? { ...f, ...patch } : f)),
    [filters, onChange]
  );

  return (
    /* rp-panel-filter: overflow visible + z-index 20 agar dropdown tidak terpotong */
    <div className="rp-panel rp-panel-filter">
      <div className="rp-panel-header">
        <div className="rp-panel-title">
          <div className="rp-panel-icon rp-icon-blue">▽</div>
          Query Filters
          <span className="rp-badge rp-badge-blue">{filterCount} filters applied</span>
        </div>
        <div className="rp-header-actions">
          <button className="rp-btn rp-btn-ghost rp-btn-sm" onClick={() => onChange([])} type="button">
            Clear All
          </button>
          <button className="rp-btn rp-btn-primary" onClick={onExecute} disabled={isLoading} type="button">
            ▶ Execute Query
          </button>
          <button className="rp-collapse-btn" onClick={() => setCollapsed(p => !p)} type="button">
            {collapsed ? '▼' : '▲'}
          </button>
        </div>
      </div>

      {!collapsed && (
        <>
          <div className="rp-filters-body">
            {filters.length === 0 && (
              <div className="rp-filters-empty">
                Belum ada filter — klik &quot;+ Add Filter&quot; untuk menambahkan
              </div>
            )}
            {filters.map((f, i) => (
              <FilterRow
                key={i}
                filter={f}
                index={i}
                fields={availableFields}
                onUpdate={patch => update(i, patch)}
                onRemove={() => remove(i)}
              />
            ))}
          </div>

          <div className="rp-filters-footer">
            <button className="rp-add-filter-btn" onClick={add} type="button">
              + Add Filter
            </button>
            <div className="rp-filter-controls">
              <span className="rp-filter-label">Time range:</span>
              <select
                className="rp-select-sm"
                value={timeRange}
                onChange={e => onTimeRangeChange(e.target.value)}
              >
                {TIME_RANGES.map(tr => (
                  <option key={tr.value} value={tr.value}>{tr.label}</option>
                ))}
              </select>
            </div>
          </div>
        </>
      )}
    </div>
  );
}

/* ─── FilterRow ─────────────────────────────────────────── */
interface RowProps {
  filter: FilterCondition;
  index: number;
  fields: AvailableField[];
  onUpdate: (p: Partial<FilterCondition>) => void;
  onRemove: () => void;
}

function FilterRow({ filter, index, fields, onUpdate, onRemove }: RowProps) {
  return (
    <div className="rp-filter-row">
      <button
        className={`rp-logic-btn ${filter.logic === 'AND' ? 'rp-logic-and' : 'rp-logic-or'}`}
        onClick={() => onUpdate({ logic: filter.logic === 'AND' ? 'OR' : 'AND' })}
        disabled={index === 0}
        type="button"
        title={index === 0 ? 'First filter is always AND' : undefined}
      >
        {filter.logic}
      </button>

      <FieldDropdown
        value={filter.field}
        fields={fields}
        onChange={f => onUpdate({ field: f.key })}
      />

      <select
        className="rp-select"
        value={filter.operator}
        onChange={e => onUpdate({ operator: e.target.value as FilterOperator })}
      >
        {Object.entries(OPERATOR_LABELS).map(([op, label]) => (
          <option key={op} value={op}>{label}</option>
        ))}
      </select>

      {filter.operator !== 'exists' ? (
        <input
          className="rp-filter-input"
          type="text"
          value={filter.value}
          onChange={e => onUpdate({ value: e.target.value })}
          placeholder="Value..."
          spellCheck={false}
        />
      ) : (
        <div className="rp-filter-exists-ph">— field must exist —</div>
      )}

      <button className="rp-remove-btn" onClick={onRemove} type="button">×</button>
    </div>
  );
}
