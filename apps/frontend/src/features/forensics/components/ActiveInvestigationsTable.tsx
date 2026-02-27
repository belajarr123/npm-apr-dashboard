import React from 'react';
import { Investigation } from '../forensics-types';

interface ActiveInvestigationsTableProps {
  investigations: Investigation[];
  onCaseSelect?: (caseId: string) => void;
}

export const ActiveInvestigationsTable: React.FC<ActiveInvestigationsTableProps> = ({ 
  investigations,
  onCaseSelect 
}) => {
  const getStatusClass = (status: string) => {
    const statusMap: Record<string, string> = {
      'analyzing': 'status-investigating',
      'complete': 'status-online',
      'pending': 'status-offline',
      'reviewing': 'status-investigating',
    };
    return statusMap[status.toLowerCase()] || 'status-investigating';
  };

  return (
    <div className="table-card">
      <h3>🔬 Active Forensic Investigations</h3>
      <table>
        <thead>
          <tr>
            <th>Case ID</th>
            <th>Related Incident</th>
            <th>Type</th>
            <th>Investigator</th>
            <th>Evidence Items</th>
            <th>Status</th>
            <th>Started</th>
            <th>Action</th>
          </tr>
        </thead>
        <tbody>
          {investigations.map((investigation) => (
            <tr key={investigation.caseId}>
              <td><code>{investigation.caseId}</code></td>
              <td>{investigation.relatedIncident}</td>
              <td>{investigation.type}</td>
              <td>{investigation.investigator}</td>
              <td>{investigation.evidenceItems}</td>
              <td>
                <span className={getStatusClass(investigation.status)}>
                  {investigation.status}
                </span>
              </td>
              <td>{investigation.started}</td>
              <td>
                <button 
                  className="action-btn"
                  onClick={() => onCaseSelect?.(investigation.caseId)}
                >
                  {investigation.status.toLowerCase() === 'complete' ? 'Report' : 'View'}
                </button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  );
};
