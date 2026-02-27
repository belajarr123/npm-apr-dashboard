import { useCallback, useState } from 'react';
import { QueryManual }  from './Filters/QueryManual';
import { QueryFilters } from './Filters/QueryFilters';
import { ColumnPicker } from './Columns/ColumnPicker';
import { RecordsTable } from './Table/RecordsTable';
import { useRecords, useAvailableFields } from '../hooks/useRecords';
import type { ColumnDef, FilterCondition, RecordsRequest } from '../types';
import { DEFAULT_COLUMNS } from '../types';

export function RecordsDashboard() {
  const [filters,     setFilters]     = useState<FilterCondition[]>([]);
  const [manualQuery, setManualQuery] = useState('');
  const [timeRange,   setTimeRange]   = useState('24h');
  const [page,        setPage]        = useState(1);
  const [pageSize,    setPageSize]    = useState(25);
  const [sortField,   setSortField]   = useState('@timestamp');
  const [sortOrder,   setSortOrder]   = useState<'asc'|'desc'>('desc');
  const [columns,     setColumns]     = useState<ColumnDef[]>(DEFAULT_COLUMNS);
  const [enabled,     setEnabled]     = useState(false);
  const [req,         setReq]         = useState<RecordsRequest | null>(null);

  const { data: fieldsData, isLoading: fieldsLoading } = useAvailableFields();
  const availableFields = fieldsData ?? [];

  const currentReq = req ?? build(filters, manualQuery, timeRange, page, pageSize, sortField, sortOrder);
  const { data, isFetching, isError, error } = useRecords(currentReq, enabled);

  const execute = useCallback(() => {
    const r = build(filters, manualQuery, timeRange, page, pageSize, sortField, sortOrder);
    setReq(r); setEnabled(true);
  }, [filters, manualQuery, timeRange, page, pageSize, sortField, sortOrder]);

  const changePage = useCallback((p: number) => {
    setPage(p);
    if (req) setReq({ ...req, page: p });
  }, [req]);

  const changePageSize = useCallback((s: number) => {
    setPageSize(s); setPage(1);
    if (req) setReq({ ...req, page: 1, page_size: s });
  }, [req]);

  const changeSort = useCallback((f: string, o: 'asc'|'desc') => {
    setSortField(f); setSortOrder(o);
    if (req) setReq({ ...req, sort_field: f, sort_order: o, page: 1 });
  }, [req]);

  const refresh = () => {
    if (!req) return;
    setEnabled(false); setTimeout(() => setEnabled(true), 50);
  };

  return (
    <div className="rp-wrap">
      {/* ── Header ── */}
      <div className="rp-page-header">
        <div className="rp-header-left">
          <div className="rp-title-group">
            <div className="rp-breadcrumb">
              <span>DETECTION &amp; RESPONSE</span>
              <span className="rp-breadcrumb-sep">/</span>
              <span>THREAT HUNTING</span>
              <span className="rp-breadcrumb-sep">/</span>
              <span className="rp-breadcrumb-active">RECORDS</span>
            </div>
            <h1 className="rp-title">Records</h1>
            <div className="rp-subtitle">OpenSearch Analytics · Filtered View</div>
          </div>
        </div>
        <div className="rp-header-right">
          {enabled && (
            <div className="rp-live-badge">
              <div className="rp-live-dot"/>LIVE
            </div>
          )}
          <button className="rp-btn rp-btn-ghost" onClick={refresh} type="button">↻ Refresh</button>
          <button className="rp-btn rp-btn-export" onClick={() => alert('Export CSV')} type="button">⬆ Export</button>
        </div>
      </div>

      {/* ── Content ── */}
      <div className="rp-content">
        {isError && (
          <div className="rp-error-banner">
            ⚠ Gagal memuat records: {(error as Error)?.message ?? 'Unknown error'}
          </div>
        )}

        <QueryManual value={manualQuery} onChange={setManualQuery} onRun={execute} isLoading={isFetching}/>

        <QueryFilters
          filters={filters} onChange={setFilters}
          onExecute={execute} timeRange={timeRange} onTimeRangeChange={setTimeRange}
          availableFields={fieldsLoading ? [] : availableFields}
          isLoading={isFetching} filterCount={filters.length}
        />

        <ColumnPicker columns={columns} onChange={setColumns}/>

        <RecordsTable
          columns={columns} records={data?.records ?? []}
          total={data?.total ?? 0} page={page} pageSize={pageSize} took={data?.took}
          onPageChange={changePage} onPageSizeChange={changePageSize}
          onSortChange={changeSort} sortField={sortField} sortOrder={sortOrder}
        />
      </div>
    </div>
  );
}

function build(
  filters: FilterCondition[], manualQuery: string, timeRange: string,
  page: number, pageSize: number, sortField: string, sortOrder: 'asc'|'desc',
): RecordsRequest {
  return {
    filters, manual_query: manualQuery || undefined, time_range: timeRange,
    page, page_size: pageSize, sort_field: sortField, sort_order: sortOrder,
  };
}
