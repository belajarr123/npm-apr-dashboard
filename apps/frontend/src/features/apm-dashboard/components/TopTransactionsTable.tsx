import React from 'react';
import { TopTransaction } from '../apm-types';

interface TopTransactionsTableProps {
  transactions: TopTransaction[];
}

export const TopTransactionsTable: React.FC<TopTransactionsTableProps> = ({ transactions }) => {
  const getApdexClass = (score: number): string => {
    if (score >= 0.94) return 'apdex-excellent';
    if (score >= 0.85) return 'apdex-good';
    return 'apdex-fair';
  };

  const getStatusClass = (status: string): string => {
    if (status === 'healthy') return 'status-online';
    if (status === 'slow') return 'status-investigating';
    return 'status-critical';
  };

  return (
    <div className="table-card">
      <h3>🔄 Top Transactions by Volume</h3>
      <table>
        <thead>
          <tr>
            <th>Transaction</th>
            <th>Requests/min</th>
            <th>Avg Response</th>
            <th>P95 Latency</th>
            <th>Error Rate</th>
            <th>Apdex Score</th>
            <th>Status</th>
          </tr>
        </thead>
        <tbody>
          {transactions.map((txn, index) => (
            <tr key={index}>
              <td><strong>{txn.name}</strong></td>
              <td>{txn.requests_per_min.toLocaleString()}</td>
              <td>{txn.avg_response}ms</td>
              <td>{txn.p95_latency}ms</td>
              <td>{txn.error_rate.toFixed(2)}%</td>
              <td>
                <span className={getApdexClass(txn.apdex_score)}>
                  {txn.apdex_score.toFixed(2)}
                </span>
              </td>
              <td>
                <span className={getStatusClass(txn.status)}>
                  {txn.status.charAt(0).toUpperCase() + txn.status.slice(1)}
                </span>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
