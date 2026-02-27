import React from 'react';
import { Evidence } from '../forensics-types';

interface EvidenceRepositoryTableProps {
  evidence: Evidence[];
  onEvidenceSelect?: (evidenceId: string) => void;
}

export const EvidenceRepositoryTable: React.FC<EvidenceRepositoryTableProps> = ({ 
  evidence,
  onEvidenceSelect 
}) => {
  return (
    <div className="table-card">
      <h3>📦 Evidence Repository</h3>
      <table>
        <thead>
          <tr>
            <th>Evidence ID</th>
            <th>Type</th>
            <th>Size</th>
            <th>Hash (SHA256)</th>
            <th>Collected</th>
          </tr>
        </thead>
        <tbody>
          {evidence.map((ev) => (
            <tr 
              key={ev.evidenceId}
              onClick={() => onEvidenceSelect?.(ev.evidenceId)}
              style={{ cursor: onEvidenceSelect ? 'pointer' : 'default' }}
            >
              <td><code>{ev.evidenceId}</code></td>
              <td>{ev.type}</td>
              <td>{ev.sizeGb}</td>
              <td><code style={{ fontSize: '0.75rem' }}>{ev.hash.substring(0, 12)}...</code></td>
              <td>{ev.collected}</td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
