// components/DPIPage.tsx

import React from 'react';
import { useDPI } from '../hooks/useDPI';
import { DPIDashboard } from './DPIDashboard';

export const DPIPage: React.FC = () => {
  // Auto-refresh every 60 seconds
  const { data, loading, error, refetch, invalidateCache } = useDPI(60000);

  if (loading && !data) {
    return (
      <div className="loading-container">
        <div className="loading-spinner">
          <div className="spinner"></div>
          <p>Loading DPI data...</p>
        </div>
      </div>
    );
  }

  if (error && !data) {
    return (
      <div className="error-container">
        <div className="error-content">
          <div className="error-icon">⚠️</div>
          <h3>Error Loading DPI Data</h3>
          <p>{error}</p>
          <button onClick={refetch} className="retry-button">
            Retry
          </button>
        </div>
      </div>
    );
  }

  if (!data) {
    return (
      <div className="error-container">
        <div className="error-content">
          <div className="error-icon">📭</div>
          <h3>No Data Available</h3>
          <p>Unable to load DPI data</p>
          <button onClick={refetch} className="retry-button">
            Retry
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="dpi-page">
      <div className="page-actions">
        <button 
          onClick={refetch} 
          className="action-button"
          disabled={loading}
        >
          {loading ? '🔄 Refreshing...' : '🔄 Refresh'}
        </button>
        <button 
          onClick={invalidateCache} 
          className="action-button"
          disabled={loading}
        >
          🗑️ Clear Cache
        </button>
      </div>

      {error && (
        <div className="warning-banner">
          <span>⚠️ {error}</span>
        </div>
      )}

      <DPIDashboard data={data} />
    </div>
  );
};
