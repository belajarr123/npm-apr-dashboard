import React from 'react';
import { useAnomaly } from '../hooks/useAnomaly';
import { AnomalyDashboard } from './AnomalyDashboard';

export const AnomalyPage: React.FC = () => {
  const { data, loading, error, refetch, invalidateCache } = useAnomaly(60000);

  if (loading && !data) {
    return (
      <div className="loading-container">
        <div className="loading-spinner">
          <div className="spinner"></div>
          <p>Loading anomaly detection data...</p>
        </div>
      </div>
    );
  }

  if (error && !data) {
    return (
      <div className="error-container">
        <div className="error-content">
          <div className="error-icon">⚠️</div>
          <h3>Error Loading Anomaly Data</h3>
          <p>{error}</p>
          <button onClick={refetch} className="retry-button">Retry</button>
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
          <p>Unable to load anomaly detection data</p>
          <button onClick={refetch} className="retry-button">Retry</button>
        </div>
      </div>
    );
  }

  return (
    <div className="anomaly-page">
      <div className="page-actions">
        <button onClick={refetch} className="action-button" disabled={loading}>
          {loading ? '🔄 Refreshing...' : '🔄 Refresh'}
        </button>
        <button onClick={invalidateCache} className="action-button" disabled={loading}>
          🗑️ Clear Cache
        </button>
      </div>

      {error && (
        <div className="warning-banner">
          <span>⚠️ {error}</span>
        </div>
      )}

      <AnomalyDashboard data={data} />
    </div>
  );
};
