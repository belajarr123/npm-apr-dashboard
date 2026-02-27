import React from 'react';
import { ChainOfCustodyRecord } from '../forensics-types';

interface ChainOfCustodyTableProps {
  records: ChainOfCustodyRecord[];
  evidenceId: string;
}

export const ChainOfCustodyTable: React.FC<ChainOfCustodyTableProps> = ({ records, evidenceId }) => {
  return (
    <div className="table-card">
      <h3>🔗 Chain of Custody - {evidenceId}</h3>
      <table>
        <thead>
          <tr>
            <th>Action</th>
            <th>Performed By</th>
            <th>Timestamp</th>
            <th>Location</th>
            <th>Verified</th>
          </tr>
        </thead>
        <tbody>
          {records.map((record, index) => (
            <tr key={index}>
              <td>{record.action}</td>
              <td>{record.performedBy}</td>
              <td>{record.timestamp}</td>
              <td>{record.location}</td>
              <td>
                {record.verified ? (
                  <span className="verified">✅ Verified</span>
                ) : (
                  <span className="unverified">❌ Unverified</span>
                )}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
