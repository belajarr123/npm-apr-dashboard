import React from 'react';
import { DatabasePerf } from '../apm-types';

interface DatabasePerformanceTableProps {
  databases: DatabasePerf[];
}

export const DatabasePerformanceTable: React.FC<DatabasePerformanceTableProps> = ({ databases }) => {
  const getStatusClass = (status: string): string => {
    switch (status.toLowerCase()) {
      case 'healthy':  return 'status-online';
      case 'warning':  return 'status-investigating';
      case 'critical': return 'status-critical';
      default:         return 'status-online';
    }
  };

  // FIX: format QPS dengan 2 desimal, bukan toLocaleString yang bisa munculkan angka besar
  const formatQPS = (qps: number): string => {
    if (qps === 0) return '—';
    if (qps < 1) return `${(qps * 60).toFixed(1)}/min`;
    return `${qps.toFixed(2)}/s`;
  };

  // FIX: format query time dalam ms
  const formatQueryTime = (ms: number): string => {
    if (ms === 0) return '—';
    if (ms >= 1000) return `${(ms / 1000).toFixed(2)}s`;
    return `${ms.toFixed(1)}ms`;
  };

  if (databases.length === 0) {
    return (
      <div className="table-card">
        <h3>💾 Database Performance</h3>
        <div style={{
          padding: '32px',
          textAlign: 'center',
          color: '#8891a3',
          fontSize: '14px',
        }}>
          <div style={{ fontSize: '32px', marginBottom: '8px' }}>💾</div>
          <div>No database activity detected</div>
          <div style={{ fontSize: '12px', marginTop: '4px' }}>
            Database metrics are sourced from Zeek <code>db.*</code> logs
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="table-card">
      <h3>💾 Database Performance</h3>
      <table>
        <thead>
          <tr>
            <th>Operation</th>
            <th>Queries/sec</th>
            <th>Avg Query Time</th>
            <th>Slow Queries</th>
            <th>Status</th>
          </tr>
        </thead>
        <tbody>
          {databases.map((db, index) => (
            <tr key={index}>
              <td><strong>{db.database}</strong></td>
              {/* FIX: format angka yang tidak overflow */}
              <td>{formatQPS(db.queries_per_sec)}</td>
              <td>{formatQueryTime(db.avg_query_time)}</td>
              <td>
                <span style={{ color: db.slow_queries > 10 ? '#ffaa00' : '#e8edf4' }}>
                  {db.slow_queries}
                </span>
              </td>
              <td>
                <span className={getStatusClass(db.status)}>
                  {db.status.charAt(0).toUpperCase() + db.status.slice(1)}
                </span>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};