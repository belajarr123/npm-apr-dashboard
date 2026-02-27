import React from 'react';
import { FlowStatsSummary } from '../flow-types';

interface FlowStatsSummaryTableProps {
  summary: FlowStatsSummary[];
}

export const FlowStatsSummaryTable: React.FC<FlowStatsSummaryTableProps> = ({ summary }) => {
  return (
    <div className="table-card">
      <h3>📊 Flow Statistics Summary</h3>
      <table>
        <thead>
          <tr>
            <th>Metric</th>
            <th>Current</th>
            <th>1h Avg</th>
            <th>24h Avg</th>
          </tr>
        </thead>
        <tbody>
          {summary.map((stat, idx) => (
            <tr key={idx}>
              <td><strong>{stat.metric}</strong></td>
              <td>{stat.currentValue}</td>
              <td>{stat.oneHourAvg}</td>
              <td>{stat.twentyFourAvg}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
