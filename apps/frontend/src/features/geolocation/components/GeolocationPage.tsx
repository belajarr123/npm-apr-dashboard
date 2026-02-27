// components/GeolocationPage.tsx

import React from 'react';
import { useGeolocation } from '../hooks/useGeolocation';
import { GeolocationDashboard } from './GeolocationDashboard';

export const GeolocationPage: React.FC = () => {
  // Auto-refresh every 60 seconds
  const { data, loading, error, refetch, invalidateCache } = useGeolocation(60000);

  if (loading && !data) {
    return (
      <div className="loading-container">
        <div className="loading-spinner">
          <div className="spinner"></div>
          <p>Loading geolocation data...</p>
        </div>
      </div>
    );
  }

  if (error && !data) {
    return (
      <div className="error-container">
        <div className="error-content">
          <div className="error-icon">⚠️</div>
          <h3>Error Loading Geolocation Data</h3>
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
          <p>Unable to load geolocation data</p>
          <button onClick={refetch} className="retry-button">
            Retry
          </button>
        </div>
      </div>
    );
  }

  return (
    <div className="geolocation-page">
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

      <GeolocationDashboard data={data} />
    </div>
  );
};
