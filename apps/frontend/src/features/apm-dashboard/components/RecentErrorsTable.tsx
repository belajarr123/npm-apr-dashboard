import React, { useState } from 'react';
import { ErrorEntry } from '../apm-types';

interface RecentErrorsTableProps {
  errors: ErrorEntry[];
  onFilterChange: (category: string) => void;
}

export const RecentErrorsTable: React.FC<RecentErrorsTableProps> = ({ errors, onFilterChange }) => {
  const [activeFilter, setActiveFilter] = useState('all');

  const handleFilterClick = (category: string) => {
    setActiveFilter(category);
    onFilterChange(category);
  };

  const getErrorBadgeClass = (category: string): string => {
    switch (category) {
      case 'runtime':
        return 'error-badge server';
      case 'timeout':
        return 'error-badge timeout';
      case 'database':
        return 'error-badge exception';
      default:
        return 'error-badge client';
    }
  };

  const getImpactClass = (impact: string): string => {
    switch (impact.toLowerCase()) {
      case 'high':
        return 'impact-high';
      case 'medium':
        return 'impact-medium';
      case 'low':
        return 'impact-low';
      default:
        return 'impact-medium';
    }
  };

  const formatTimestamp = (timestamp: string): string => {
    const date = new Date(timestamp);
    return date.toLocaleTimeString('id-ID', {
      hour: '2-digit',
      minute: '2-digit',
      second: '2-digit'
    });
  };

  return (
    <div className="table-card">
      <h3>⚠️ Recent Application Errors</h3>
      <div style={{ marginBottom: '15px', display: 'flex', gap: '10px', flexWrap: 'wrap' }}>
        <button
          className={`filter-btn ${activeFilter === 'all' ? 'active' : ''}`}
          onClick={() => handleFilterClick('all')}
        >
          All Errors
        </button>
        <button
          className={`filter-btn ${activeFilter === 'runtime' ? 'active' : ''}`}
          onClick={() => handleFilterClick('runtime')}
        >
          Runtime
        </button>
        <button
          className={`filter-btn ${activeFilter === 'timeout' ? 'active' : ''}`}
          onClick={() => handleFilterClick('timeout')}
        >
          Timeout
        </button>
        <button
          className={`filter-btn ${activeFilter === 'database' ? 'active' : ''}`}
          onClick={() => handleFilterClick('database')}
        >
          Database
        </button>
      </div>

      <table id="errorsTable">
        <thead>
          <tr>
            <th>Timestamp</th>
            <th>Error Type</th>
            <th>Endpoint</th>
            <th>Message</th>
            <th>Count</th>
            <th>User Impact</th>
            <th>Action</th>
          </tr>
        </thead>
        <tbody>
          {errors.map((error, index) => (
            <tr key={index}>
              <td>{formatTimestamp(error.timestamp)}</td>
              <td>
                <span className={getErrorBadgeClass(error.category)}>
                  {error.error_type}
                </span>
              </td>
              <td><code>{error.endpoint}</code></td>
              <td>{error.message}</td>
              <td>{error.count} errors</td>
              <td>
                <span className={getImpactClass(error.user_impact)}>
                  {error.user_impact.charAt(0).toUpperCase() + error.user_impact.slice(1)}
                </span>
              </td>
              <td>
                <button className="action-btn">Investigate</button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
