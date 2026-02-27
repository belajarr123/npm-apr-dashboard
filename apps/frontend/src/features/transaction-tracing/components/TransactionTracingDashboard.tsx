import React, { useState, useEffect } from 'react';
import { TimeRange, TraceSearchRequest } from '../transaction-tracing-types';
import { useTransactionTracing, useTraceDetails, useTraceSearch } from '../hooks/useTransactionTracing';
import { TracingStatsGrid } from './TracingStatsGrid';
import { TraceSearchForm } from './TraceSearchForm';
import { RecentTracesTable } from './RecentTracesTable';
import { TraceDetailsView } from './TraceDetailsView';
import { ServiceDependencyGraph } from './ServiceDependencyGraph';
import { DurationDistributionChart } from './DurationDistributionChart';
import '../styles/transaction-tracing.css';

interface TransactionTracingDashboardProps {
  timeRange: TimeRange;
}

export const TransactionTracingDashboard: React.FC<TransactionTracingDashboardProps> = ({
  timeRange,
}) => {
  // Ambil data utama berdasarkan interval waktu yang dipilih
  const { data, loading, error, refetch } = useTransactionTracing(true, 30000);
  
  // Hook untuk pencarian kustom
  const { search, loading: searchLoading, data: searchResults } = useTraceSearch();
  
  // State untuk melacak ID trace yang dipilih untuk modal detail
  const [selectedTraceId, setSelectedTraceId] = useState<string | null>(null);
  
  // Ambil detail trace saat ID dipilih
  const { data: traceDetails, loading: detailsLoading } = useTraceDetails(selectedTraceId);

  // PERBAIKAN TS6133: Gunakan timeRange untuk memicu refetch data saat filter waktu di Page berubah
  useEffect(() => {
    refetch();
  }, [timeRange, refetch]);

  const handleSearch = async (params: TraceSearchRequest) => {
    await search(params);
  };

  const handleCloseDetails = () => setSelectedTraceId(null);

  // Menentukan data mana yang ditampilkan di tabel (Hasil pencarian atau data terbaru)
  const displayTraces = searchResults?.recentTraces || data?.recentTraces || [];

  if (loading && !data) {
    return (
      <div style={{ textAlign: 'center', padding: '100px', color: '#00ffff' }}>
        <div className="scanner-line"></div>
        <div style={{ fontSize: '1.5rem', marginTop: '20px' }}>INITIALIZING NEURAL TRACE FOR {timeRange.toUpperCase()}...</div>
      </div>
    );
  }

  return (
    <div className="transaction-tracing-dashboard">
      {/* 1. Barisan Statistik Utama */}
      {data?.stats && <TracingStatsGrid stats={data.stats} />}
      
      {/* 2. Form Pencarian */}
      <TraceSearchForm onSearch={handleSearch} timeRange={timeRange} />
      
      <div className="dashboard-grid" style={{ 
        display: 'grid', 
        gridTemplateColumns: '1fr 350px', 
        gap: '20px', 
        marginTop: '20px' 
      }}>
        <div className="main-content">
          {/* 3. Tabel Trace */}
          <div className={`table-container ${searchLoading ? 'loading-opacity' : ''}`}>
            <RecentTracesTable 
              traces={displayTraces} 
              onTraceClick={(id) => setSelectedTraceId(id)} 
            />
          </div>
        </div>

        <div className="side-content" style={{ display: 'flex', flexDirection: 'column', gap: '20px' }}>
          {/* 4. Grafik Distribusi & Dependensi */}
          <DurationDistributionChart distribution={data?.durationDistribution || []} />
          <ServiceDependencyGraph dependencies={data?.serviceDependencies || []} />
        </div>
      </div>

      {/* 5. Modal Detail Trace (Overlay) */}
      {selectedTraceId && (
        <div className="modal-overlay" onClick={handleCloseDetails} style={{
          position: 'fixed', top: 0, left: 0, right: 0, bottom: 0,
          backgroundColor: 'rgba(0, 8, 20, 0.9)', display: 'flex',
          justifyContent: 'center', alignItems: 'center', zIndex: 1000,
          backdropFilter: 'blur(8px)'
        }}>
          <div className="modal-content" onClick={e => e.stopPropagation()} style={{
            width: '90%', maxWidth: '1100px', maxHeight: '85vh',
            background: '#0a192f', borderRadius: '12px', padding: '30px',
            border: '1px solid rgba(0, 255, 255, 0.3)', overflowY: 'auto'
          }}>
            <button onClick={handleCloseDetails} className="close-btn" style={{
              position: 'absolute', top: '20px', right: '20px',
              background: 'none', border: 'none', color: '#8891a3',
              fontSize: '2rem', cursor: 'pointer'
            }}>&times;</button>
            
            {detailsLoading ? (
              <div style={{ textAlign: 'center', padding: '50px', color: '#00ffff' }}>FETCHING SPAN DATA...</div>
            ) : (
              <TraceDetailsView details={traceDetails} />
            )}
          </div>
        </div>
      )}

      {error && (
        <div className="error-toast">
          ⚠️ Connection Error: {error.message}
        </div>
      )}
    </div>
  );
};