import React from 'react';
import { useNetworkOverview } from '../hooks/useNetworkOverview';
import { NetworkOverviewDashboard } from './NetworkOverviewDashboard';
import { SkeletonLoader } from '@/shared/ui/SkeletonLoader';

export const NetworkOverviewPage: React.FC = () => {
  const { data, isLoading, isError, error, refetch } = useNetworkOverview();

  if (isLoading) {
    return <SkeletonLoader type="dashboard" />;
  }

  if (isError) {
    const errorMessage = error instanceof Error ? error.message : 'An unknown error occurred';
    return (
      <div className="error-container" style={{ textAlign: 'center', padding: '60px 20px' }}>
        <div style={{ fontSize: '3rem', marginBottom: '16px' }}>❌</div>
        <h2 style={{ color: '#ff4444', marginBottom: '12px' }}>
          Error Loading Network Overview
        </h2>
        <p style={{ color: '#8891a3', marginBottom: '24px', maxWidth: '500px', margin: '0 auto 24px' }}>
          {errorMessage}
        </p>
        <button
          className="action-btn"
          onClick={() => refetch?.()}
          style={{ padding: '10px 24px', fontSize: '1rem' }}
        >
          🔄 Retry
        </button>
        <details style={{ marginTop: '20px', textAlign: 'left', maxWidth: '600px', margin: '20px auto 0' }}>
          <summary style={{ color: '#8891a3', cursor: 'pointer', fontSize: '0.85rem' }}>
            Troubleshooting
          </summary>
          <div style={{ padding: '12px', background: 'rgba(0,0,0,0.3)', borderRadius: '8px', marginTop: '8px', fontSize: '0.8rem', color: '#8891a3' }}>
            <p>• Verify OpenSearch indices <code>ndr-zeek-*</code> and <code>ndr-suricata-*</code> exist and contain data</p>
            <p>• Check that the backend API is accessible at the configured endpoint</p>
            <p>• Confirm Zeek and Suricata log pipelines are running and ingesting data</p>
          </div>
        </details>
      </div>
    );
  }

  if (!data) {
    return (
      <div className="error-container" style={{ textAlign: 'center', padding: '60px 20px' }}>
        <div style={{ fontSize: '3rem', marginBottom: '16px' }}>🔭</div>
        <h2 style={{ color: '#ffaa00', marginBottom: '12px' }}>
          No Data Available
        </h2>
        <p style={{ color: '#8891a3', marginBottom: '24px' }}>
          Network overview data is currently unavailable. The backend returned an empty response.
        </p>
        <button
          className="action-btn"
          onClick={() => refetch?.()}
          style={{ padding: '10px 24px', fontSize: '1rem' }}
        >
          🔄 Retry
        </button>
      </div>
    );
  }

  return <NetworkOverviewDashboard data={data} />;
};
