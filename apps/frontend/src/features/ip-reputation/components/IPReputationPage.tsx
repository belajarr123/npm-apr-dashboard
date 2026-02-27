import React, { useState } from 'react';
import { useIPReputation } from '../hooks/useIPReputation';
import { IPReputationDashboard } from './IPReputationDashboard';

export const IPReputationPage: React.FC = () => {
  const [filters, setFilters] = useState({ reputationScore: 'all', threatCategory: 'all' });
  const { data, loading, error, refetch } = useIPReputation(filters);

  if (loading && !data) {
    return (
      <div className="page-container">
        <div style={{ textAlign: 'center', padding: '50px' }}>
          <div className="loading-spinner" />
          <p style={{ color: 'var(--text-secondary)', marginTop: '20px' }}>Loading IP reputation data...</p>
        </div>
      </div>
    );
  }

  if (error && !data) {
    return (
      <div className="error-container">
        <h2>❌ Error Loading IP Reputation Data</h2>
        <p>{error}</p>
        <button className="filter-btn primary" onClick={refetch} style={{ marginTop: '20px' }}>
          🔄 Retry
        </button>
      </div>
    );
  }

  if (!data) return null;

  return (
    <IPReputationDashboard
      data={data}
      filters={filters}
      onFilterChange={setFilters}
      onRefresh={refetch}
    />
  );
};